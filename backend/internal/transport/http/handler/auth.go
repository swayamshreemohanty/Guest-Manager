package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/auth"
	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
	"github.com/swayam/guest-manager/internal/transport/http/middleware"
)

type AuthHandler struct {
	svc          *service.AuthService
	tokens       *auth.TokenIssuer
	cookieSecure bool
}

func NewAuthHandler(svc *service.AuthService, tokens *auth.TokenIssuer, cookieSecure bool) *AuthHandler {
	return &AuthHandler{svc: svc, tokens: tokens, cookieSecure: cookieSecure}
}

func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(auth.CookieName, value, maxAge, "/", "", h.cookieSecure, true)
}

// Login godoc
// @Summary  Sign in
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body dto.LoginRequest true "Credentials"
// @Success  200 {object} dto.LoginResponse
// @Failure  401 {object} dto.ErrorResponse
// @Failure  429 {object} dto.ErrorResponse
// @Router   /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	u, tok, err := h.svc.Login(c.Request.Context(), req.Email, req.Password, c.ClientIP())
	if err != nil {
		writeErr(c, err)
		return
	}
	h.setCookie(c, tok, int(h.tokens.TTL().Seconds()))
	c.JSON(http.StatusOK, dto.LoginResponse{User: dto.FromUser(u)})
}

// Logout godoc
// @Summary  Sign out
// @Tags     auth
// @Success  204
// @Router   /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	h.setCookie(c, "", -1)
	c.Status(http.StatusNoContent)
}

// Me godoc
// @Summary   Current user
// @Tags      me
// @Produce   json
// @Success   200 {object} dto.User
// @Failure   401 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, dto.FromUser(middleware.UserFrom(c)))
}

// ChangePassword godoc
// @Summary   Change own password
// @Tags      me
// @Accept    json
// @Param     body body dto.ChangePasswordRequest true "Passwords"
// @Success   204
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /me/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	if err := h.svc.ChangeOwnPassword(c.Request.Context(), actor(c), req.CurrentPassword, req.NewPassword); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
