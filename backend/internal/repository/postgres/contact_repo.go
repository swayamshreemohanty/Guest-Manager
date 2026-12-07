package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type ContactRepo struct{ s *Store }

func NewContactRepo(s *Store) *ContactRepo { return &ContactRepo{s: s} }

func toContact(c db.Contact) domain.Contact {
	return domain.Contact{
		ID: c.ID, OwnerUserID: c.OwnerUserID, FullName: c.FullName, PhoneE164: c.PhoneE164,
		PhoneRegion: c.PhoneRegion, International: international(c.PhoneE164, c.PhoneRegion),
		Email: c.Email, DefaultDisplayName: c.DefaultDisplayName, Source: c.Source, Notes: c.Notes,
		Tags: []domain.Tag{}, CreatedAt: c.CreatedAt,
	}
}

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (r *ContactRepo) ListContacts(ctx context.Context, f domain.ContactFilter) ([]domain.Contact, int64, error) {
	p := db.ListContactsParams{
		OwnerID: f.OwnerID, EventID: nullUUID(f.EventID), TagID: nullUUID(f.TagID),
		Invited: f.Invited, Lim: f.Limit, Off: f.Offset,
	}
	if q := strings.TrimSpace(f.Q); q != "" {
		p.Q = &q
		if d := digitsOnly(q); len(d) >= 3 {
			p.QDigits = &d
		}
	}
	rows, err := r.s.q.ListContacts(ctx, p)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Contact, len(rows))
	ids := make([]uuid.UUID, len(rows))
	phones := make([]string, len(rows))
	var total int64
	for i, row := range rows {
		c := toContact(db.Contact{
			ID: row.ID, OwnerUserID: row.OwnerUserID, FullName: row.FullName, PhoneE164: row.PhoneE164,
			PhoneRegion: row.PhoneRegion, Email: row.Email, DefaultDisplayName: row.DefaultDisplayName,
			Source: row.Source, Notes: row.Notes, CreatedAt: row.CreatedAt,
		})
		if row.InvitationID.Valid {
			c.Invitation = &domain.InvitationRef{ID: row.InvitationID.UUID, DisplayName: deref(row.InvitationDisplayName), Status: deref(row.InvitationStatus), CreatedAt: derefTime(row.InvitationCreatedAt)}
		}
		if f.EventID != nil {
			c.AlsoInvitedBy = []string{}
		}
		out[i], ids[i], phones[i], total = c, row.ID, row.PhoneE164, row.Total
	}
	if len(out) == 0 {
		return out, 0, nil
	}
	if err := r.attachTags(ctx, out, ids); err != nil {
		return nil, 0, err
	}
	if f.EventID != nil {
		others, err := r.s.q.ListOtherInviters(ctx, db.ListOtherInvitersParams{EventID: *f.EventID, OwnerUserID: f.OwnerID, Phones: phones})
		if err != nil {
			return nil, 0, mapErr(err)
		}
		byPhone := map[string][]string{}
		for _, o := range others {
			byPhone[o.PhoneE164] = append(byPhone[o.PhoneE164], o.Name)
		}
		for i := range out {
			if names, ok := byPhone[out[i].PhoneE164]; ok {
				out[i].AlsoInvitedBy = names
			}
		}
	}
	return out, total, nil
}

func (r *ContactRepo) attachTags(ctx context.Context, cs []domain.Contact, ids []uuid.UUID) error {
	rows, err := r.s.q.ListTagsForContacts(ctx, ids)
	if err != nil {
		return mapErr(err)
	}
	idx := make(map[uuid.UUID]int, len(cs))
	for i, c := range cs {
		idx[c.ID] = i
	}
	for _, t := range rows {
		i := idx[t.ContactID]
		cs[i].Tags = append(cs[i].Tags, domain.Tag{ID: t.ID, Name: t.Name, Colour: t.Colour})
	}
	return nil
}

func (r *ContactRepo) withTags(ctx context.Context, c domain.Contact) (domain.Contact, error) {
	cs := []domain.Contact{c}
	err := r.attachTags(ctx, cs, []uuid.UUID{c.ID})
	return cs[0], err
}

func (r *ContactRepo) GetContact(ctx context.Context, owner, id uuid.UUID) (domain.Contact, error) {
	c, err := r.s.q.GetContact(ctx, db.GetContactParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return domain.Contact{}, mapErr(err)
	}
	return r.withTags(ctx, toContact(c))
}

func (r *ContactRepo) CreateContact(ctx context.Context, owner uuid.UUID, n domain.NewContact) (domain.Contact, error) {
	c, err := r.s.q.CreateContact(ctx, db.CreateContactParams{
		OwnerUserID: owner, FullName: n.FullName, PhoneE164: n.PhoneE164, PhoneRegion: n.PhoneRegion,
		Email: n.Email, DefaultDisplayName: n.DefaultDisplayName, Source: n.Source,
	})
	if err != nil {
		return domain.Contact{}, mapErr(err)
	}
	return toContact(c), nil
}

func (r *ContactRepo) UpdateContact(ctx context.Context, owner, id uuid.UUID, p domain.ContactPatch) (domain.Contact, error) {
	c, err := r.s.q.UpdateContact(ctx, db.UpdateContactParams{
		ID: id, OwnerID: owner, FullName: p.FullName, DefaultDisplayName: p.DefaultDisplayName,
		Email: p.Email, Notes: p.Notes, PhoneE164: p.PhoneE164, PhoneRegion: p.PhoneRegion,
	})
	if err != nil {
		return domain.Contact{}, mapErr(err)
	}
	return r.withTags(ctx, toContact(c))
}

func (r *ContactRepo) DeleteContact(ctx context.Context, owner, id uuid.UUID) error {
	n, err := r.s.q.DeleteContact(ctx, db.DeleteContactParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ContactRepo) ExistingPhones(ctx context.Context, owner uuid.UUID, phones []string) (map[string]uuid.UUID, error) {
	rows, err := r.s.q.ContactIDsByPhones(ctx, db.ContactIDsByPhonesParams{OwnerUserID: owner, Phones: phones})
	if err != nil {
		return nil, mapErr(err)
	}
	out := make(map[string]uuid.UUID, len(rows))
	for _, row := range rows {
		out[row.PhoneE164] = row.ID
	}
	return out, nil
}

func (r *ContactRepo) ImportContacts(ctx context.Context, owner uuid.UUID, cs []domain.NewContact, tagNames []string) (int, error) {
	phones := make([]string, len(cs))
	for i, c := range cs {
		phones[i] = c.PhoneE164
	}
	var created int
	err := r.s.inTx(ctx, func(q *db.Queries) error {
		before, err := q.ContactIDsByPhones(ctx, db.ContactIDsByPhonesParams{OwnerUserID: owner, Phones: phones})
		if err != nil {
			return err
		}
		created = len(cs) - len(before)
		for _, c := range cs {
			if err := q.UpsertImportedContact(ctx, db.UpsertImportedContactParams{
				OwnerUserID: owner, FullName: c.FullName, PhoneE164: c.PhoneE164,
				PhoneRegion: c.PhoneRegion, Email: c.Email, Source: c.Source,
			}); err != nil {
				return err
			}
		}
		if len(tagNames) == 0 {
			return nil
		}
		after, err := q.ContactIDsByPhones(ctx, db.ContactIDsByPhonesParams{OwnerUserID: owner, Phones: phones})
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(after))
		for i, a := range after {
			ids[i] = a.ID
		}
		for _, name := range tagNames {
			t, err := q.UpsertTagByName(ctx, db.UpsertTagByNameParams{OwnerUserID: owner, Name: name})
			if err != nil {
				return err
			}
			if _, err := q.AddContactTags(ctx, db.AddContactTagsParams{ContactIds: ids, OwnerID: owner, TagID: t.ID}); err != nil {
				return err
			}
		}
		return nil
	})
	return created, mapErr(err)
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return t.UTC()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// TagRepo implements domain.TagRepository.
type TagRepo struct{ s *Store }

func NewTagRepo(s *Store) *TagRepo { return &TagRepo{s: s} }

func (r *TagRepo) ListTags(ctx context.Context, owner uuid.UUID) ([]domain.Tag, error) {
	rows, err := r.s.q.ListTags(ctx, owner)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Tag, len(rows))
	for i, t := range rows {
		out[i] = domain.Tag{ID: t.ID, Name: t.Name, Colour: t.Colour}
	}
	return out, nil
}

func (r *TagRepo) CreateTag(ctx context.Context, owner uuid.UUID, name, colour string) (domain.Tag, error) {
	t, err := r.s.q.CreateTag(ctx, db.CreateTagParams{OwnerUserID: owner, Name: name, Colour: colour})
	if err != nil {
		return domain.Tag{}, mapErr(err)
	}
	return domain.Tag{ID: t.ID, Name: t.Name, Colour: t.Colour}, nil
}

func (r *TagRepo) DeleteTag(ctx context.Context, owner, id uuid.UUID) error {
	n, err := r.s.q.DeleteTag(ctx, db.DeleteTagParams{ID: id, OwnerUserID: owner})
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TagRepo) TagContacts(ctx context.Context, owner, tagID uuid.UUID, ids []uuid.UUID, add bool) (int64, error) {
	if add {
		n, err := r.s.q.AddContactTags(ctx, db.AddContactTagsParams{ContactIds: ids, OwnerID: owner, TagID: tagID})
		return n, mapErr(err)
	}
	n, err := r.s.q.RemoveContactTags(ctx, db.RemoveContactTagsParams{OwnerID: owner, ContactIds: ids, TagID: tagID})
	return n, mapErr(err)
}
