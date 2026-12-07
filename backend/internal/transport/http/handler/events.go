package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type EventHandler struct{ svc *service.EventService }

func NewEventHandler(svc *service.EventService) *EventHandler { return &EventHandler{svc: svc} }

// List godoc
// @Summary   List events
// @Tags      events
// @Produce   json
// @Success   200 {object} dto.EventList
// @Security  CookieAuth
// @Router    /events [get]
func (h *EventHandler) List(c *gin.Context) {
	es, err := h.svc.List(c.Request.Context(), actor(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.EventList{Items: es})
}

// Stats godoc
// @Summary   Delivery counts per event (dashboard)
// @Description Counts are for the signed-in user's guests; admins may pass scope=all for everyone's.
// @Tags      events
// @Produce   json
// @Param     scope query string false "mine (default) or all (admin only)"
// @Success   200 {object} dto.EventStatsList
// @Security  CookieAuth
// @Router    /dashboard/stats [get]
func (h *EventHandler) Stats(c *gin.Context) {
	st, err := h.svc.Stats(c.Request.Context(), actor(c), c.Query("scope") == "all")
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.EventStatsList{Items: st})
}

// Get godoc
// @Summary   Get an event
// @Tags      events
// @Produce   json
// @Param     id path string true "Event ID"
// @Success   200 {object} domain.Event
// @Security  CookieAuth
// @Router    /events/{id} [get]
func (h *EventHandler) Get(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	e, err := h.svc.Get(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

// Create godoc
// @Summary   Create an event (admin)
// @Tags      events
// @Accept    json
// @Produce   json
// @Param     body body dto.EventRequest true "Event"
// @Success   201 {object} domain.Event
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /events [post]
func (h *EventHandler) Create(c *gin.Context) {
	var req dto.EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	e, err := h.svc.Create(c.Request.Context(), actor(c), req.ToInput())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

// Update godoc
// @Summary   Edit an event (admin)
// @Tags      events
// @Accept    json
// @Produce   json
// @Param     id   path string true "Event ID"
// @Param     body body dto.EventRequest true "Fields to change"
// @Success   200 {object} domain.Event
// @Security  CookieAuth
// @Router    /events/{id} [patch]
func (h *EventHandler) Update(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.EventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	e, err := h.svc.Update(c.Request.Context(), actor(c), id, req.ToInput())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

// Invitations godoc
// @Summary   My guest list for an event
// @Tags      guests
// @Produce   json
// @Param     id path string true "Event ID"
// @Success   200 {object} dto.InvitationList
// @Security  CookieAuth
// @Router    /events/{id}/invitations [get]
func (h *EventHandler) Invitations(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	items, err := h.svc.ListInvitations(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.InvitationList{Items: items})
}

// SaveGuests godoc
// @Summary   Save my guest list for an event
// @Description Upserts invitations with display names (also saved as each contact's default) and removes unsent invitations.
// @Tags      guests
// @Accept    json
// @Produce   json
// @Param     id   path string true "Event ID"
// @Param     body body dto.SaveGuestsRequest true "Guests"
// @Success   200 {object} domain.GuestListResult
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /events/{id}/guests [put]
func (h *EventHandler) SaveGuests(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.SaveGuestsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	guests := make([]domain.GuestInput, len(req.Guests))
	for i, g := range req.Guests {
		guests[i] = domain.GuestInput{ContactID: g.ContactID, DisplayName: g.DisplayName}
	}
	res, err := h.svc.SaveGuestList(c.Request.Context(), actor(c), id, guests, req.RemoveContactIDs)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// UpdateInvitation godoc
// @Summary   Edit an invitation
// @Tags      guests
// @Accept    json
// @Produce   json
// @Param     id   path string true "Invitation ID"
// @Param     body body dto.InvitationPatchRequest true "Fields to change"
// @Success   200 {object} domain.Invitation
// @Security  CookieAuth
// @Router    /invitations/{id} [patch]
func (h *EventHandler) UpdateInvitation(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.InvitationPatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	inv, err := h.svc.UpdateInvitation(c.Request.Context(), actor(c), id, domain.InvitationPatch{
		DisplayName: req.DisplayName, Rsvp: req.Rsvp, PartySize: req.PartySize,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, inv)
}

// DeleteInvitation godoc
// @Summary   Remove an unsent invitation
// @Tags      guests
// @Param     id path string true "Invitation ID"
// @Success   204
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /invitations/{id} [delete]
func (h *EventHandler) DeleteInvitation(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteInvitation(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
