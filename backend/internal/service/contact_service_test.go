package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type fakeContacts struct {
	existing map[string]uuid.UUID
	imported []domain.NewContact
	tags     []string
}

func (f *fakeContacts) ListContacts(context.Context, domain.ContactFilter) ([]domain.Contact, int64, error) {
	return nil, 0, nil
}
func (f *fakeContacts) GetContact(context.Context, uuid.UUID, uuid.UUID) (domain.Contact, error) {
	return domain.Contact{}, domain.ErrNotFound
}
func (f *fakeContacts) CreateContact(context.Context, uuid.UUID, domain.NewContact) (domain.Contact, error) {
	return domain.Contact{}, nil
}
func (f *fakeContacts) UpdateContact(context.Context, uuid.UUID, uuid.UUID, domain.ContactPatch) (domain.Contact, error) {
	return domain.Contact{}, nil
}
func (f *fakeContacts) DeleteContact(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *fakeContacts) ExistingPhones(_ context.Context, _ uuid.UUID, phones []string) (map[string]uuid.UUID, error) {
	out := map[string]uuid.UUID{}
	for _, p := range phones {
		if id, ok := f.existing[p]; ok {
			out[p] = id
		}
	}
	return out, nil
}
func (f *fakeContacts) ImportContacts(_ context.Context, _ uuid.UUID, cs []domain.NewContact, tags []string) (int, error) {
	f.imported, f.tags = cs, tags
	created := 0
	for _, c := range cs {
		if _, ok := f.existing[c.PhoneE164]; !ok {
			created++
		}
	}
	return created, nil
}

type fakeSettings struct{}

func (fakeSettings) LoadSettings(context.Context) (map[string][]byte, error) { return nil, nil }
func (fakeSettings) SaveSetting(context.Context, string, []byte, uuid.UUID) error {
	return nil
}
func (fakeSettings) SeedSetting(context.Context, string, []byte) error { return nil }

func TestImportPreviewAndCommit(t *testing.T) {
	ctx := context.Background()
	repo := &fakeContacts{existing: map[string]uuid.UUID{"+919437011111": uuid.New()}}
	settings := NewSettingsService(fakeSettings{}, nopAudit{}, domain.Settings{DefaultRegion: "IN"})
	svc := NewContactService(repo, nil, settings, nopAudit{})
	me := domain.Actor{UserID: uuid.New(), Role: domain.RoleUser}

	csv := "Name,Mobile\nRina Mausi,9437011111\nSahil,98765 43210\nSahil again,+91 98765 43210\nPieter,06 1234 5678\nSkip me,9437022222\n"
	p, err := svc.PreviewImport(ctx, me, "family.csv", strings.NewReader(csv), "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Region != "IN" || p.Summary.Total != 5 || p.Summary.Existing != 1 || p.Summary.Duplicates != 1 || p.Summary.Invalid != 1 {
		t.Fatalf("summary = %+v region %s", p.Summary, p.Region)
	}

	other := domain.Actor{UserID: uuid.New()}
	if _, err := svc.CommitImport(ctx, other, p.ImportID, nil, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("another user committed my import: %v", err)
	}

	nl, rename := "NL", "Sahil Bhai"
	res, err := svc.CommitImport(ctx, me, p.ImportID, []ImportOverride{
		{Index: 1, FullName: &rename}, {Index: 3, Region: &nl}, {Index: 4, Skip: true},
	}, []string{" Family ", "family", ""})
	if err != nil {
		t.Fatal(err)
	}
	want := domain.ImportResult{Created: 2, Updated: 1, Skipped: 2, Invalid: 0}
	if res != want {
		t.Fatalf("result = %+v, want %+v", res, want)
	}
	if repo.imported[1].FullName != "Sahil Bhai" || repo.imported[2].PhoneE164 != "+31612345678" {
		t.Fatalf("overrides not applied: %+v", repo.imported)
	}
	if len(repo.tags) != 1 || repo.tags[0] != "Family" {
		t.Fatalf("tags = %q", repo.tags)
	}
	if _, err := svc.CommitImport(ctx, me, p.ImportID, nil, nil); !errors.Is(err, domain.ErrNotFound) {
		t.Fatal("import could be committed twice")
	}
}
