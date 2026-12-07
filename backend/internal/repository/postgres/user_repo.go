package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
)

type UserRepo struct{ q db.Querier }

func NewUserRepo(q db.Querier) *UserRepo { return &UserRepo{q: q} }

func toUser(u db.User) domain.User {
	return domain.User{
		ID: u.ID, Name: u.Name, Email: u.Email, PasswordHash: u.PasswordHash,
		Role: domain.Role(u.Role), IsActive: u.IsActive, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt,
	}
}

func (r *UserRepo) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, err := r.q.GetUserByID(ctx, id)
	return toUser(u), mapErr(err)
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	u, err := r.q.GetUserByEmail(ctx, email)
	return toUser(u), mapErr(err)
}

func (r *UserRepo) ListUsers(ctx context.Context) ([]domain.User, error) {
	rows, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.User, len(rows))
	for i, u := range rows {
		out[i] = toUser(u)
	}
	return out, nil
}

func (r *UserRepo) CountActiveAdmins(ctx context.Context) (int64, error) {
	n, err := r.q.CountAdmins(ctx)
	return n, mapErr(err)
}

func (r *UserRepo) CreateUser(ctx context.Context, name, email, hash string, role domain.Role) (domain.User, error) {
	u, err := r.q.CreateUser(ctx, db.CreateUserParams{Name: name, Email: email, PasswordHash: hash, Role: string(role)})
	return toUser(u), mapErr(err)
}

func (r *UserRepo) UpdateUser(ctx context.Context, id uuid.UUID, p domain.UserPatch) (domain.User, error) {
	params := db.UpdateUserParams{ID: id, Name: p.Name, IsActive: p.IsActive}
	if p.Role != nil {
		s := string(*p.Role)
		params.Role = &s
	}
	u, err := r.q.UpdateUser(ctx, params)
	return toUser(u), mapErr(err)
}

func (r *UserRepo) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	return mapErr(r.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{ID: id, PasswordHash: hash}))
}

func (r *UserRepo) TouchLogin(ctx context.Context, id uuid.UUID) error {
	return mapErr(r.q.TouchUserLogin(ctx, id))
}

func (r *UserRepo) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return mapErr(r.q.DeleteUser(ctx, id))
}
