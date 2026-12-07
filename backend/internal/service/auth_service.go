// Package service holds the application use cases. Services depend only on
// domain interfaces; concrete adapters are injected in cmd/server/main.go.
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/swayam/guest-manager/internal/auth"
	"github.com/swayam/guest-manager/internal/domain"
)

type AuthService struct {
	users  domain.UserRepository
	tokens *auth.TokenIssuer
	audit  domain.AuditLogger
}

func NewAuthService(users domain.UserRepository, tokens *auth.TokenIssuer, audit domain.AuditLogger) *AuthService {
	return &AuthService{users: users, tokens: tokens, audit: audit}
}

// Login returns the user and a signed session token.
func (s *AuthService) Login(ctx context.Context, email, password, ip string) (domain.User, string, error) {
	u, err := s.users.GetUserByEmail(ctx, strings.TrimSpace(email))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			// Burn similar time to avoid user enumeration.
			auth.CheckPassword("$2a$10$7EqJtq98hPqEX7fNZaFWoOhi5BWX4Z2Y5r1dJb1X0rQyHqF8E8nCq", password)
			return domain.User{}, "", domain.ErrUnauthorized
		}
		return domain.User{}, "", err
	}
	if !u.IsActive || !auth.CheckPassword(u.PasswordHash, password) {
		return domain.User{}, "", domain.ErrUnauthorized
	}
	tok, err := s.tokens.Issue(u)
	if err != nil {
		return domain.User{}, "", err
	}
	_ = s.users.TouchLogin(ctx, u.ID)
	s.audit.Record(ctx, domain.Actor{UserID: u.ID, Role: u.Role, IP: ip}, "auth.login", "user", u.ID.String(), nil)
	return u, tok, nil
}

// Authenticate resolves a session token to an active user.
func (s *AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	id, _, err := s.tokens.Parse(token)
	if err != nil {
		return domain.User{}, err
	}
	u, err := s.users.GetUserByID(ctx, id)
	if err != nil || !u.IsActive {
		return domain.User{}, domain.ErrUnauthorized
	}
	return u, nil
}

func (s *AuthService) ChangeOwnPassword(ctx context.Context, actor domain.Actor, current, next string) error {
	u, err := s.users.GetUserByID(ctx, actor.UserID)
	if err != nil {
		return err
	}
	if !auth.CheckPassword(u.PasswordHash, current) {
		return domain.Invalid("current password is incorrect")
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, u.ID, hash); err != nil {
		return err
	}
	s.audit.Record(ctx, actor, "user.password_changed", "user", u.ID.String(), nil)
	return nil
}
