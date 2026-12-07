// Package media manages each user's media folder on disk. File bytes never
// go into the database; only path, size and SHA-256 are recorded.
package media

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

const (
	MaxImageBytes = 16 << 20 // WhatsApp media limit; the original file is sent untouched so photos keep full resolution
	MaxVideoBytes = 16 << 20 // keep videos safely under WhatsApp's limit
)

var kinds = map[string]struct{ kind, mime string }{
	".jpg":  {"image", "image/jpeg"},
	".jpeg": {"image", "image/jpeg"},
	".png":  {"image", "image/png"},
	".mp4":  {"video", "video/mp4"},
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

type Asset struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	MimeType   string    `json:"mime_type"`
	SizeBytes  int64     `json:"size_bytes"`
	SHA256     string    `json:"sha256"`
	ModifiedAt time.Time `json:"modified_at"`
}

// Store records assets in the database.
type Store interface {
	UpsertAsset(ctx context.Context, owner uuid.UUID, kind, relPath, mime, sha string, size int64) (uuid.UUID, error)
	GetAsset(ctx context.Context, owner, id uuid.UUID) (relPath, sha, kind, mime string, err error)
	PruneMissing(ctx context.Context, owner uuid.UUID, present []string) error
}

type Library struct {
	root  string
	store Store
}

func NewLibrary(root string, store Store) *Library { return &Library{root: root, store: store} }

func (l *Library) userDir(owner uuid.UUID) string { return filepath.Join(l.root, owner.String()) }

// List scans the user's folder, records each file and returns them newest first.
func (l *Library) List(ctx context.Context, owner uuid.UUID) ([]Asset, error) {
	dir := l.userDir(owner)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Asset{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Asset{}
	var present []string
	for _, e := range entries {
		k, ok := kinds[strings.ToLower(filepath.Ext(e.Name()))]
		if e.IsDir() || !ok || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		sum, err := hashFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		rel := filepath.Join(owner.String(), e.Name())
		id, err := l.store.UpsertAsset(ctx, owner, k.kind, rel, k.mime, sum, info.Size())
		if err != nil {
			return nil, err
		}
		present = append(present, rel)
		out = append(out, Asset{ID: id, Name: e.Name(), Kind: k.kind, MimeType: k.mime, SizeBytes: info.Size(), SHA256: sum, ModifiedAt: info.ModTime()})
	}
	if err := l.store.PruneMissing(ctx, owner, present); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModifiedAt.After(out[j].ModifiedAt) })
	return out, nil
}

// Save writes an uploaded file into the user's folder atomically.
func (l *Library) Save(ctx context.Context, owner uuid.UUID, filename string, size int64, r io.Reader) (Asset, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	k, ok := kinds[ext]
	if !ok {
		return Asset{}, domain.Invalid("only .jpg, .png and .mp4 files are supported")
	}
	limit := int64(MaxImageBytes)
	if k.kind == "video" {
		limit = MaxVideoBytes
	}
	if size > limit {
		return Asset{}, domain.Invalid(fmt.Sprintf("%s files must be %d MB or smaller", k.kind, limit>>20))
	}
	base := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	base = strings.Trim(unsafeName.ReplaceAllString(base, "-"), "-.")
	if base == "" {
		base = "media"
	}
	dir := l.userDir(owner)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return Asset{}, err
	}
	name := base + ext
	for i := 2; fileExists(filepath.Join(dir, name)); i++ {
		name = fmt.Sprintf("%s-%d%s", base, i, ext)
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return Asset{}, err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r, limit+1))
	cerr := tmp.Close()
	if err == nil {
		err = cerr
	}
	if err == nil && n > limit {
		err = domain.Invalid(fmt.Sprintf("%s files must be %d MB or smaller", k.kind, limit>>20))
	}
	if err != nil {
		os.Remove(tmp.Name())
		return Asset{}, err
	}
	final := filepath.Join(dir, name)
	if err := os.Rename(tmp.Name(), final); err != nil {
		os.Remove(tmp.Name())
		return Asset{}, err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	id, err := l.store.UpsertAsset(ctx, owner, k.kind, filepath.Join(owner.String(), name), k.mime, sum, n)
	if err != nil {
		return Asset{}, err
	}
	return Asset{ID: id, Name: name, Kind: k.kind, MimeType: k.mime, SizeBytes: n, SHA256: sum, ModifiedAt: time.Now()}, nil
}

// Open returns the absolute path of an asset after checking its hash, so a
// scheduled send stops with a clear error if the file was moved or changed.
func (l *Library) Open(ctx context.Context, owner, id uuid.UUID, verify bool) (path, mime, kind string, err error) {
	rel, sha, kind, mime, err := l.store.GetAsset(ctx, owner, id)
	if err != nil {
		return "", "", "", err
	}
	path = filepath.Join(l.root, rel)
	if !fileExists(path) {
		return "", "", "", domain.Invalid("media file " + filepath.Base(rel) + " is missing from the media folder")
	}
	if verify {
		got, err := hashFile(path)
		if err != nil {
			return "", "", "", err
		}
		if got != sha {
			return "", "", "", domain.Invalid("media file " + filepath.Base(rel) + " changed since it was chosen")
		}
	}
	return path, mime, kind, nil
}

func hashFile(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
