// Package dto holds request/response shapes for the HTTP API (snake_case JSON).
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type ErrorBody struct {
	Code    string `json:"code" example:"validation_failed"`
	Message string `json:"message" example:"email is not valid"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type User struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Role        string     `json:"role" enums:"admin,user"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func FromUser(u domain.User) User {
	return User{ID: u.ID, Name: u.Name, Email: u.Email, Role: string(u.Role), IsActive: u.IsActive, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	User User `json:"user"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
}

type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role     string `json:"role" binding:"required,oneof=admin user"`
}

type UpdateUserRequest struct {
	Name     *string `json:"name"`
	Role     *string `json:"role" binding:"omitempty,oneof=admin user"`
	IsActive *bool   `json:"is_active"`
}

type UserList struct {
	Items []User `json:"items"`
}

type ResetPasswordResponse struct {
	TemporaryPassword string `json:"temporary_password"`
}

type PhoneParseRequest struct {
	Number string `json:"number" binding:"required"`
	Region string `json:"region"`
}

type AuditList struct {
	Items []domain.AuditEntry `json:"items"`
}

type Health struct {
	Status string `json:"status" example:"ok"`
}
