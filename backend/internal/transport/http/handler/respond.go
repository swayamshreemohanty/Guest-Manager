// Package handler contains Gin handlers. Handlers translate HTTP to service
// calls and back; they hold no business logic.
package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
	"github.com/swayam/guest-manager/internal/transport/http/middleware"
)

func fail(c *gin.Context, status int, code, msg string) {
	c.AbortWithStatusJSON(status, dto.ErrorResponse{Error: dto.ErrorBody{Code: code, Message: msg}})
}

func badRequest(c *gin.Context, err error) {
	fail(c, http.StatusBadRequest, "bad_request", err.Error())
}

// writeErr maps domain errors to HTTP status codes.
func writeErr(c *gin.Context, err error) {
	var ve domain.ValidationError
	switch {
	case errors.As(err, &ve):
		fail(c, http.StatusUnprocessableEntity, "validation_failed", ve.Msg)
	case errors.Is(err, domain.ErrValidation):
		fail(c, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		fail(c, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, domain.ErrUnauthorized):
		fail(c, http.StatusUnauthorized, "unauthorized", "invalid credentials or session")
	case errors.Is(err, domain.ErrForbidden):
		fail(c, http.StatusForbidden, "forbidden", "you do not have permission for this action")
	case errors.Is(err, domain.ErrConflict):
		fail(c, http.StatusConflict, "conflict", "a record with these details already exists")
	default:
		slog.ErrorContext(c.Request.Context(), "internal error", "err", err, "path", c.FullPath())
		fail(c, http.StatusInternalServerError, "internal", "something went wrong")
	}
}

func actor(c *gin.Context) domain.Actor { return middleware.ActorFrom(c) }

func pathUUID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		fail(c, http.StatusBadRequest, "bad_request", name+" must be a UUID")
		return uuid.Nil, false
	}
	return id, true
}
