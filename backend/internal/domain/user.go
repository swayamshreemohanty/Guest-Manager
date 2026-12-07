package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleUser }

type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Role         Role
	IsActive     bool
	LastLoginAt  *time.Time
	CreatedAt    time.Time
}

func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// Actor is the signed-in user performing a use case.
type Actor struct {
	UserID uuid.UUID
	Role   Role
	IP     string
}

func (a Actor) IsAdmin() bool { return a.Role == RoleAdmin }

type UserPatch struct {
	Name     *string
	Role     *Role
	IsActive *bool
}

type UserReader interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	ListUsers(ctx context.Context) ([]User, error)
	CountActiveAdmins(ctx context.Context) (int64, error)
}

type UserWriter interface {
	CreateUser(ctx context.Context, name, email, passwordHash string, role Role) (User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, p UserPatch) (User, error)
	UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error
	TouchLogin(ctx context.Context, id uuid.UUID) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type UserRepository interface {
	UserReader
	UserWriter
}
