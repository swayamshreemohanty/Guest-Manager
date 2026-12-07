package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type fakeUsers struct{ m map[uuid.UUID]domain.User }

func newFakeUsers() *fakeUsers { return &fakeUsers{m: map[uuid.UUID]domain.User{}} }

func (f *fakeUsers) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	u, ok := f.m[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}
func (f *fakeUsers) GetUserByEmail(_ context.Context, e string) (domain.User, error) {
	for _, u := range f.m {
		if u.Email == e {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}
func (f *fakeUsers) ListUsers(context.Context) ([]domain.User, error) {
	var out []domain.User
	for _, u := range f.m {
		out = append(out, u)
	}
	return out, nil
}
func (f *fakeUsers) CountActiveAdmins(context.Context) (int64, error) {
	var n int64
	for _, u := range f.m {
		if u.IsAdmin() && u.IsActive {
			n++
		}
	}
	return n, nil
}
func (f *fakeUsers) CreateUser(_ context.Context, name, email, hash string, role domain.Role) (domain.User, error) {
	if _, err := f.GetUserByEmail(context.Background(), email); err == nil {
		return domain.User{}, domain.ErrConflict
	}
	u := domain.User{ID: uuid.New(), Name: name, Email: email, PasswordHash: hash, Role: role, IsActive: true}
	f.m[u.ID] = u
	return u, nil
}
func (f *fakeUsers) UpdateUser(_ context.Context, id uuid.UUID, p domain.UserPatch) (domain.User, error) {
	u := f.m[id]
	if p.Role != nil {
		u.Role = *p.Role
	}
	if p.IsActive != nil {
		u.IsActive = *p.IsActive
	}
	f.m[id] = u
	return u, nil
}
func (f *fakeUsers) UpdatePassword(_ context.Context, id uuid.UUID, h string) error {
	u := f.m[id]
	u.PasswordHash = h
	f.m[id] = u
	return nil
}
func (f *fakeUsers) TouchLogin(context.Context, uuid.UUID) error { return nil }
func (f *fakeUsers) DeleteUser(_ context.Context, id uuid.UUID) error {
	delete(f.m, id)
	return nil
}

type nopAudit struct{}

func (nopAudit) Record(context.Context, domain.Actor, string, string, string, map[string]any) {}

func TestUserServicePolicies(t *testing.T) {
	ctx := context.Background()
	repo := newFakeUsers()
	svc := NewUserService(repo, nopAudit{})

	created, err := svc.EnsureAdmin(ctx, "Admin", "admin@example.com", "password123")
	if err != nil || !created {
		t.Fatalf("EnsureAdmin = %v, %v", created, err)
	}
	if again, _ := svc.EnsureAdmin(ctx, "Admin", "admin@example.com", "password123"); again {
		t.Fatal("EnsureAdmin should not create a second admin")
	}
	admin, _ := repo.GetUserByEmail(ctx, "admin@example.com")
	adminActor := domain.Actor{UserID: admin.ID, Role: domain.RoleAdmin}
	userActor := domain.Actor{UserID: uuid.New(), Role: domain.RoleUser}

	if _, err := svc.Create(ctx, userActor, "Mum", "mum@example.com", "password123", domain.RoleUser); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("user creating user: got %v, want forbidden", err)
	}
	if _, err := svc.Create(ctx, adminActor, "Mum", "not-an-email", "password123", domain.RoleUser); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad email: got %v, want validation", err)
	}
	if _, err := svc.Create(ctx, adminActor, "Mum", "mum@example.com", "short", domain.RoleUser); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("short password: got %v, want validation", err)
	}
	if _, err := svc.Create(ctx, adminActor, "Mum", "Mum@Example.com", "password123", domain.RoleUser); err != nil {
		t.Fatalf("create: %v", err)
	}

	userRole := domain.RoleUser
	if _, err := svc.Update(ctx, adminActor, admin.ID, domain.UserPatch{Role: &userRole}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("demoting last admin: got %v, want validation", err)
	}
	if err := svc.Delete(ctx, adminActor, admin.ID); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("deleting self: got %v, want validation", err)
	}
	tmp, err := svc.ResetPassword(ctx, adminActor, admin.ID)
	if err != nil || len(tmp) < 8 {
		t.Fatalf("reset password = %q, %v", tmp, err)
	}
}
