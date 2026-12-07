package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type UserHandler struct{ svc *service.UserService }

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

// List godoc
// @Summary   List users
// @Tags      users
// @Produce   json
// @Success   200 {object} dto.UserList
// @Failure   403 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /users [get]
func (h *UserHandler) List(c *gin.Context) {
	us, err := h.svc.List(c.Request.Context(), actor(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	out := dto.UserList{Items: make([]dto.User, len(us))}
	for i, u := range us {
		out.Items[i] = dto.FromUser(u)
	}
	c.JSON(http.StatusOK, out)
}

// Create godoc
// @Summary   Create a user
// @Tags      users
// @Accept    json
// @Produce   json
// @Param     body body dto.CreateUserRequest true "New user"
// @Success   201 {object} dto.User
// @Failure   409 {object} dto.ErrorResponse
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	u, err := h.svc.Create(c.Request.Context(), actor(c), req.Name, req.Email, req.Password, domain.Role(req.Role))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.FromUser(u))
}

// Update godoc
// @Summary   Change a user's name, role or active flag
// @Tags      users
// @Accept    json
// @Produce   json
// @Param     id   path string true "User ID"
// @Param     body body dto.UpdateUserRequest true "Fields to change"
// @Success   200 {object} dto.User
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /users/{id} [patch]
func (h *UserHandler) Update(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	p := domain.UserPatch{Name: req.Name, IsActive: req.IsActive}
	if req.Role != nil {
		r := domain.Role(*req.Role)
		p.Role = &r
	}
	u, err := h.svc.Update(c.Request.Context(), actor(c), id, p)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.FromUser(u))
}

// Delete godoc
// @Summary   Delete a user
// @Tags      users
// @Param     id path string true "User ID"
// @Success   204
// @Security  CookieAuth
// @Router    /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ResetPassword godoc
// @Summary   Reset a user's password to a temporary one
// @Tags      users
// @Produce   json
// @Param     id path string true "User ID"
// @Success   200 {object} dto.ResetPasswordResponse
// @Security  CookieAuth
// @Router    /users/{id}/reset-password [post]
func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	tmp, err := h.svc.ResetPassword(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ResetPasswordResponse{TemporaryPassword: tmp})
}
