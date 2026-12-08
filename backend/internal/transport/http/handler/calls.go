package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/service"
)

type CallHandler struct{ svc *service.CallService }

func NewCallHandler(svc *service.CallService) *CallHandler { return &CallHandler{svc: svc} }

type logCallRequest struct {
	Outcome string `json:"outcome"`
	Note    string `json:"note"`
}

// Guests godoc
// @Summary   Invited guests of an event with their call summary
// @Tags      calls
// @Produce   json
// @Param     id path string true "Event ID"
// @Success   200 {object} map[string][]domain.CallGuest
// @Security  CookieAuth
// @Router    /events/{id}/calls [get]
func (h *CallHandler) Guests(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.ListGuests(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// Log godoc
// @Summary   Log a call made to a guest
// @Tags      calls
// @Accept    json
// @Produce   json
// @Param     id   path string true "Invitation ID"
// @Param     body body logCallRequest false "Outcome (default reached) and note"
// @Success   201 {object} domain.CallLog
// @Security  CookieAuth
// @Router    /invitations/{id}/calls [post]
func (h *CallHandler) Log(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req logCallRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			badRequest(c, err)
			return
		}
	}
	l, err := h.svc.Log(c.Request.Context(), actor(c), id, req.Outcome, req.Note)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, l)
}

// History godoc
// @Summary   Calls made to one guest
// @Tags      calls
// @Produce   json
// @Param     id path string true "Invitation ID"
// @Success   200 {object} map[string][]domain.CallLog
// @Security  CookieAuth
// @Router    /invitations/{id}/calls [get]
func (h *CallHandler) History(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.History(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

// Undo godoc
// @Summary   Remove a call log entry
// @Tags      calls
// @Param     id path string true "Call log ID"
// @Success   204
// @Security  CookieAuth
// @Router    /calls/{id} [delete]
func (h *CallHandler) Undo(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Undo(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
