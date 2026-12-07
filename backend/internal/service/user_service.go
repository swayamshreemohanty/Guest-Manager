package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/auth"
	"github.com/swayam/guest-manager/internal/domain"
)

type UserService struct {
	users domain.UserRepository
	audit domain.AuditLogger
}

func NewUserService(users domain.UserRepository, audit domain.AuditLogger) *UserService {
	return &UserService{users: users, audit: audit}
}

func requireAdmin(a domain.Actor) error {
	if !a.IsAdmin() {
		return domain.ErrForbidden
	}
	return nil
}

func (s *UserService) List(ctx context.Context, actor domain.Actor) ([]domain.User, error) {
	if err := requireAdmin(actor); err != nil {
		return nil, err
	}
	return s.users.ListUsers(ctx)
}

func (s *UserService) Create(ctx context.Context, actor domain.Actor, name, email, password string, role domain.Role) (domain.User, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.User{}, err
	}
	u, err := s.create(ctx, name, email, password, role)
	if err != nil {
		return u, err
	}
	s.audit.Record(ctx, actor, "user.created", "user", u.ID.String(), map[string]any{"email": u.Email, "role": u.Role})
	return u, nil
}

// EnsureAdmin seeds the first admin if no admin exists yet (installer path).
func (s *UserService) EnsureAdmin(ctx context.Context, name, email, password string) (bool, error) {
	n, err := s.users.CountActiveAdmins(ctx)
	if err != nil || n > 0 || email == "" || password == "" {
		return false, err
	}
	_, err = s.create(ctx, name, email, password, domain.RoleAdmin)
	if errors.Is(err, domain.ErrConflict) {
		return false, nil
	}
	return err == nil, err
}

// CreateAdminFromCLI creates an admin account from the server's command line
// (`guest-manager admin create`, run by guestctl install). Whoever can run it
// already controls the server, so no signed-in actor is required.
func (s *UserService) CreateAdminFromCLI(ctx context.Context, name, email, password string) (domain.User, error) {
	u, err := s.create(ctx, name, email, password, domain.RoleAdmin)
	if errors.Is(err, domain.ErrConflict) {
		return u, fmt.Errorf("a user with email %s already exists; use `admin reset-password` instead: %w", email, err)
	}
	if err != nil {
		return u, err
	}
	s.audit.Record(ctx, domain.Actor{IP: "cli"}, "user.created", "user", u.ID.String(), map[string]any{"email": u.Email, "role": u.Role, "via": "cli"})
	return u, nil
}

// SetPasswordFromCLI sets a user's password from the server's command line
// (`guest-manager admin reset-password`) and reactivates the account if it was
// deactivated, so a locked-out admin can always get back in.
func (s *UserService) SetPasswordFromCLI(ctx context.Context, email, password string) (u domain.User, reactivated bool, err error) {
	u, err = s.users.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return u, false, fmt.Errorf("no user with email %s: %w", email, err)
		}
		return u, false, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return u, false, err
	}
	if err := s.users.UpdatePassword(ctx, u.ID, hash); err != nil {
		return u, false, err
	}
	if !u.IsActive {
		active := true
		if u, err = s.users.UpdateUser(ctx, u.ID, domain.UserPatch{IsActive: &active}); err != nil {
			return u, false, err
		}
		reactivated = true
	}
	s.audit.Record(ctx, domain.Actor{IP: "cli"}, "user.password_reset", "user", u.ID.String(), map[string]any{"via": "cli", "reactivated": reactivated})
	return u, reactivated, nil
}

func (s *UserService) create(ctx context.Context, name, email, password string, role domain.Role) (domain.User, error) {
	name, email = strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email))
	if name == "" {
		return domain.User{}, domain.Invalid("name is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return domain.User{}, domain.Invalid("email is not valid")
	}
	if !role.Valid() {
		return domain.User{}, domain.Invalid("role must be admin or user")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, err
	}
	return s.users.CreateUser(ctx, name, email, hash, role)
}

func (s *UserService) Update(ctx context.Context, actor domain.Actor, id uuid.UUID, p domain.UserPatch) (domain.User, error) {
	if err := requireAdmin(actor); err != nil {
		return domain.User{}, err
	}
	if p.Role != nil && !p.Role.Valid() {
		return domain.User{}, domain.Invalid("role must be admin or user")
	}
	demoting := (p.Role != nil && *p.Role != domain.RoleAdmin) || (p.IsActive != nil && !*p.IsActive)
	if demoting {
		if err := s.guardLastAdmin(ctx, id); err != nil {
			return domain.User{}, err
		}
	}
	u, err := s.users.UpdateUser(ctx, id, p)
	if err != nil {
		return u, err
	}
	s.audit.Record(ctx, actor, "user.updated", "user", id.String(), map[string]any{"role": p.Role, "is_active": p.IsActive})
	return u, nil
}

func (s *UserService) Delete(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := requireAdmin(actor); err != nil {
		return err
	}
	if id == actor.UserID {
		return domain.Invalid("you cannot delete your own account")
	}
	if err := s.guardLastAdmin(ctx, id); err != nil {
		return err
	}
	if err := s.users.DeleteUser(ctx, id); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "user.deleted", "user", id.String(), nil)
	return nil
}

// ResetPassword sets a random temporary password and returns it once.
func (s *UserService) ResetPassword(ctx context.Context, actor domain.Actor, id uuid.UUID) (string, error) {
	if err := requireAdmin(actor); err != nil {
		return "", err
	}
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tmp := base64.RawURLEncoding.EncodeToString(b)
	hash, err := auth.HashPassword(tmp)
	if err != nil {
		return "", err
	}
	if err := s.users.UpdatePassword(ctx, id, hash); err != nil {
		return "", err
	}
	s.audit.Record(ctx, actor, "user.password_reset", "user", id.String(), nil)
	return tmp, nil
}

func (s *UserService) guardLastAdmin(ctx context.Context, id uuid.UUID) error {
	u, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if !u.IsAdmin() || !u.IsActive {
		return nil
	}
	n, err := s.users.CountActiveAdmins(ctx)
	if err != nil {
		return err
	}
	if n <= 1 {
		return domain.Invalid("cannot remove the last active admin")
	}
	return nil
}
