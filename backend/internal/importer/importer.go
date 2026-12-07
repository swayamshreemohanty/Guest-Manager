// Package importer parses contact files. Each format only parses (Strategy);
// Normalise handles phone normalisation and dedupe for every format
// (Template Method). Saving is the ContactService's job.
package importer

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/swayam/guest-manager/internal/phone"
)

// RawContact is one parsed row before normalisation.
type RawContact struct {
	Row      int
	FullName string
	Phones   []string
	Email    string
}

// PreviewRow is a normalised row shown to the user before commit.
type PreviewRow struct {
	Row           int    `json:"row"`
	FullName      string `json:"full_name"`
	Email         string `json:"email,omitempty"`
	RawPhone      string `json:"raw_phone"`
	PhoneE164     string `json:"phone_e164"`
	PhoneRegion   string `json:"phone_region"`
	International string `json:"international"`
	Valid         bool   `json:"valid"`
	Error         string `json:"error,omitempty"`
	Duplicate     bool   `json:"duplicate"` // same number earlier in this file
}

// Parser is implemented by each file format.
type Parser interface {
	Parse(r io.Reader) ([]RawContact, error)
	Source() string // vcf | csv | xlsx
}

func ParserFor(filename string) (Parser, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".vcf", ".vcard":
		return VCardParser{}, nil
	case ".csv":
		return CSVParser{}, nil
	case ".xlsx":
		return XLSXParser{}, nil
	}
	return nil, fmt.Errorf("unsupported file type %q (use .vcf, .csv or .xlsx)", filepath.Ext(filename))
}

// Normalise expands each contact's numbers into rows, parses them with the
// default region and flags duplicates within the file.
func Normalise(raws []RawContact, defaultRegion string) []PreviewRow {
	seen := map[string]bool{}
	var out []PreviewRow
	for _, rc := range raws {
		name := strings.TrimSpace(rc.FullName)
		for _, raw := range rc.Phones {
			if strings.TrimSpace(raw) == "" {
				continue
			}
			p := phone.Parse(raw, defaultRegion)
			row := PreviewRow{
				Row: rc.Row, FullName: name, Email: strings.TrimSpace(rc.Email), RawPhone: raw,
				PhoneE164: p.E164, PhoneRegion: p.Region, International: p.International,
				Valid: p.Valid, Error: p.Error,
			}
			if row.FullName == "" {
				row.FullName = p.International
			}
			if p.Valid {
				row.Duplicate = seen[p.E164]
				seen[p.E164] = true
			}
			out = append(out, row)
		}
	}
	return out
}
