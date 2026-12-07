package service

import (
	"context"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/importer"
	"github.com/swayam/guest-manager/internal/phone"
)

const importTTL = 30 * time.Minute

// ImportPreview is returned after upload and held in memory until commit.
type ImportPreview struct {
	ImportID uuid.UUID            `json:"import_id"`
	Filename string               `json:"filename"`
	Source   string               `json:"source"`
	Region   string               `json:"region"`
	Rows     []ImportPreviewRow   `json:"rows"`
	Summary  ImportPreviewSummary `json:"summary"`
}

type ImportPreviewRow struct {
	Index int `json:"index"`
	importer.PreviewRow
	Existing bool `json:"existing"`
}

type ImportPreviewSummary struct {
	Total      int `json:"total"`
	Valid      int `json:"valid"`
	Invalid    int `json:"invalid"`
	Duplicates int `json:"duplicates"`
	Existing   int `json:"existing"`
}

type ImportOverride struct {
	Index    int     `json:"index"`
	FullName *string `json:"full_name"`
	Region   *string `json:"region"`
	Skip     bool    `json:"skip"`
}

type importSession struct {
	owner   uuid.UUID
	preview ImportPreview
	expires time.Time
}

type ContactService struct {
	contacts domain.ContactRepository
	tags     domain.TagRepository
	settings *SettingsService
	audit    domain.AuditLogger

	mu       sync.Mutex
	sessions map[uuid.UUID]importSession
}

func NewContactService(c domain.ContactRepository, t domain.TagRepository, s *SettingsService, a domain.AuditLogger) *ContactService {
	return &ContactService{contacts: c, tags: t, settings: s, audit: a, sessions: map[uuid.UUID]importSession{}}
}

func (s *ContactService) regionOrDefault(ctx context.Context, region string) (string, error) {
	region = strings.ToUpper(strings.TrimSpace(region))
	if region != "" {
		return region, nil
	}
	st, err := s.settings.Get(ctx)
	if err != nil {
		return "", err
	}
	return st.DefaultRegion, nil
}

// PreviewImport parses an uploaded file and stores the preview for commit.
func (s *ContactService) PreviewImport(ctx context.Context, actor domain.Actor, filename string, r io.Reader, region string) (ImportPreview, error) {
	parser, err := importer.ParserFor(filename)
	if err != nil {
		return ImportPreview{}, domain.Invalid(err.Error())
	}
	region, err = s.regionOrDefault(ctx, region)
	if err != nil {
		return ImportPreview{}, err
	}
	raws, err := parser.Parse(r)
	if err != nil {
		return ImportPreview{}, domain.Invalid(err.Error())
	}
	rows := importer.Normalise(raws, region)
	if len(rows) == 0 {
		return ImportPreview{}, domain.Invalid("no phone numbers found in the file")
	}
	var phones []string
	for _, row := range rows {
		if row.Valid {
			phones = append(phones, row.PhoneE164)
		}
	}
	existing, err := s.contacts.ExistingPhones(ctx, actor.UserID, phones)
	if err != nil {
		return ImportPreview{}, err
	}
	p := ImportPreview{ImportID: uuid.New(), Filename: filename, Source: parser.Source(), Region: region}
	for i, row := range rows {
		_, ex := existing[row.PhoneE164]
		pr := ImportPreviewRow{Index: i, PreviewRow: row, Existing: ex && row.Valid}
		p.Rows = append(p.Rows, pr)
		p.Summary.Total++
		switch {
		case !row.Valid:
			p.Summary.Invalid++
		case row.Duplicate:
			p.Summary.Duplicates++
		case pr.Existing:
			p.Summary.Existing++
			p.Summary.Valid++
		default:
			p.Summary.Valid++
		}
	}
	s.mu.Lock()
	s.gcLocked()
	s.sessions[p.ImportID] = importSession{owner: actor.UserID, preview: p, expires: time.Now().Add(importTTL)}
	s.mu.Unlock()
	return p, nil
}

func (s *ContactService) gcLocked() {
	now := time.Now()
	for id, sess := range s.sessions {
		if now.After(sess.expires) {
			delete(s.sessions, id)
		}
	}
}

// CommitImport saves a previewed import, applying per-row overrides.
func (s *ContactService) CommitImport(ctx context.Context, actor domain.Actor, id uuid.UUID, overrides []ImportOverride, tagNames []string) (domain.ImportResult, error) {
	s.mu.Lock()
	sess, ok := s.sessions[id]
	if ok && (sess.owner != actor.UserID || time.Now().After(sess.expires)) {
		ok = false
	}
	s.mu.Unlock()
	if !ok {
		return domain.ImportResult{}, domain.ErrNotFound
	}
	byIndex := make(map[int]ImportOverride, len(overrides))
	for _, o := range overrides {
		byIndex[o.Index] = o
	}
	var res domain.ImportResult
	seen := map[string]bool{}
	var batch []domain.NewContact
	for _, row := range sess.preview.Rows {
		o := byIndex[row.Index]
		if o.Skip {
			res.Skipped++
			continue
		}
		name := row.FullName
		if o.FullName != nil && strings.TrimSpace(*o.FullName) != "" {
			name = strings.TrimSpace(*o.FullName)
		}
		e164, reg, valid := row.PhoneE164, row.PhoneRegion, row.Valid
		if o.Region != nil && *o.Region != "" {
			p := phone.Parse(row.RawPhone, *o.Region)
			e164, reg, valid = p.E164, p.Region, p.Valid
		}
		if !valid {
			res.Invalid++
			continue
		}
		if seen[e164] {
			res.Skipped++ // duplicate within the file, merged into the first
			continue
		}
		seen[e164] = true
		var email *string
		if row.Email != "" {
			e := row.Email
			email = &e
		}
		batch = append(batch, domain.NewContact{FullName: name, PhoneE164: e164, PhoneRegion: reg, Email: email, Source: sess.preview.Source})
	}
	tags := cleanTagNames(tagNames)
	if len(batch) > 0 {
		created, err := s.contacts.ImportContacts(ctx, actor.UserID, batch, tags)
		if err != nil {
			return res, err
		}
		res.Created, res.Updated = created, len(batch)-created
	}
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
	s.audit.Record(ctx, actor, "contacts.imported", "contacts", id.String(), map[string]any{
		"file": sess.preview.Filename, "created": res.Created, "updated": res.Updated, "skipped": res.Skipped, "invalid": res.Invalid,
	})
	return res, nil
}

func cleanTagNames(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t != "" && !seen[strings.ToLower(t)] {
			seen[strings.ToLower(t)] = true
			out = append(out, t)
		}
	}
	return out
}

func (s *ContactService) List(ctx context.Context, actor domain.Actor, f domain.ContactFilter) ([]domain.Contact, int64, error) {
	f.OwnerID = actor.UserID
	if f.Limit <= 0 || f.Limit > 1000 {
		f.Limit = 100
	}
	if f.Invited != nil && f.EventID == nil {
		return nil, 0, domain.Invalid("invited filter needs event_id")
	}
	return s.contacts.ListContacts(ctx, f)
}

type ContactInput struct {
	FullName           *string
	Phone              *string
	Region             *string
	Email              *string
	DefaultDisplayName *string
	Notes              *string
}

func (s *ContactService) Create(ctx context.Context, actor domain.Actor, in ContactInput) (domain.Contact, error) {
	if in.FullName == nil || strings.TrimSpace(*in.FullName) == "" || in.Phone == nil {
		return domain.Contact{}, domain.Invalid("full_name and phone are required")
	}
	region, err := s.regionOrDefault(ctx, deref(in.Region))
	if err != nil {
		return domain.Contact{}, err
	}
	p := phone.Parse(*in.Phone, region)
	if !p.Valid {
		return domain.Contact{}, domain.Invalid("phone number is not valid: " + p.Error)
	}
	fullName := strings.TrimSpace(*in.FullName)
	display := blankToNil(in.DefaultDisplayName)
	if display == nil {
		display = defaultDisplayName(fullName)
	}
	c, err := s.contacts.CreateContact(ctx, actor.UserID, domain.NewContact{
		FullName: fullName, PhoneE164: p.E164, PhoneRegion: p.Region,
		Email: blankToNil(in.Email), DefaultDisplayName: display, Source: "manual",
	})
	if err != nil {
		return c, err
	}
	s.audit.Record(ctx, actor, "contact.created", "contact", c.ID.String(), nil)
	return c, nil
}

func (s *ContactService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, in ContactInput) (domain.Contact, error) {
	p := domain.ContactPatch{FullName: in.FullName, DefaultDisplayName: in.DefaultDisplayName, Email: in.Email, Notes: in.Notes}
	if p.FullName != nil && strings.TrimSpace(*p.FullName) == "" {
		return domain.Contact{}, domain.Invalid("full_name cannot be empty")
	}
	if in.Phone != nil || in.Region != nil {
		cur, err := s.contacts.GetContact(ctx, actor.UserID, id)
		if err != nil {
			return domain.Contact{}, err
		}
		raw, region := cur.PhoneE164, cur.PhoneRegion
		if in.Phone != nil {
			raw = *in.Phone
		}
		if in.Region != nil {
			region = strings.ToUpper(*in.Region)
		}
		parsed := phone.Parse(raw, region)
		if !parsed.Valid {
			return domain.Contact{}, domain.Invalid("phone number is not valid: " + parsed.Error)
		}
		p.PhoneE164, p.PhoneRegion = &parsed.E164, &parsed.Region
	}
	return s.contacts.UpdateContact(ctx, actor.UserID, id, p)
}

func (s *ContactService) Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := s.contacts.DeleteContact(ctx, actor.UserID, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "contact.deleted", "contact", id.String(), nil)
	return nil
}

func (s *ContactService) ListTags(ctx context.Context, actor domain.Actor) ([]domain.Tag, error) {
	return s.tags.ListTags(ctx, actor.UserID)
}

func (s *ContactService) CreateTag(ctx context.Context, actor domain.Actor, name, colour string) (domain.Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 60 {
		return domain.Tag{}, domain.Invalid("tag name must be 1–60 characters")
	}
	if colour == "" {
		colour = "#C9A227"
	}
	return s.tags.CreateTag(ctx, actor.UserID, name, colour)
}

func (s *ContactService) DeleteTag(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	return s.tags.DeleteTag(ctx, actor.UserID, id)
}

func (s *ContactService) TagContacts(ctx context.Context, actor domain.Actor, tagID uuid.UUID, ids []uuid.UUID, add bool) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	return s.tags.TagContacts(ctx, actor.UserID, tagID, ids, add)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func blankToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

// defaultDisplayName is what a new contact is greeted as until the user changes it: their name,
// unless that name is empty or just a phone number.
func defaultDisplayName(fullName string) *string {
	n := strings.TrimSpace(fullName)
	if n == "" || strings.HasPrefix(n, "+") {
		return nil
	}
	return &n
}
