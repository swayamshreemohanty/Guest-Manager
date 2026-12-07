package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type CampaignHandler struct{ svc *service.CampaignService }

func NewCampaignHandler(svc *service.CampaignService) *CampaignHandler {
	return &CampaignHandler{svc: svc}
}

func queryUUID(c *gin.Context, name string) (*uuid.UUID, bool) {
	v := c.Query(name)
	if v == "" {
		return nil, true
	}
	id, err := uuid.Parse(v)
	if err != nil {
		fail(c, http.StatusBadRequest, "bad_request", name+" must be a UUID")
		return nil, false
	}
	return &id, true
}

// Create godoc
// @Summary   Send now or schedule an invite/reminder campaign
// @Description Creates the campaign and queues it. Messages go out from the chosen number with the throttle applied (8–20 s apart, ≤150/hour, a break after every 50) and wait during quiet hours unless ignore_quiet_hours is set. Guests already invited (or, for reminders, not yet invited) are skipped.
// @Tags      campaigns
// @Accept    json
// @Produce   json
// @Param     body body dto.CreateCampaignRequest true "Campaign"
// @Success   201 {object} service.CreateCampaignResult
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /campaigns [post]
func (h *CampaignHandler) Create(c *gin.Context) {
	var req dto.CreateCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	res, err := h.svc.Create(c.Request.Context(), actor(c), service.CreateCampaignInput{
		EventID: req.EventID, Kind: req.Kind, InvitationIDs: req.InvitationIDs, MediaIDs: req.MediaIDs,
		SenderDeviceID: req.SenderDeviceID, ScheduledAt: req.ScheduledAt, IgnoreQuietHours: req.IgnoreQuietHours, AllowResend: req.AllowResend,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// List godoc
// @Summary   List my campaigns with delivery counts
// @Tags      campaigns
// @Produce   json
// @Param     event_id query string false "Event ID"
// @Success   200 {object} dto.CampaignList
// @Security  CookieAuth
// @Router    /campaigns [get]
func (h *CampaignHandler) List(c *gin.Context) {
	eventID, ok := queryUUID(c, "event_id")
	if !ok {
		return
	}
	items, err := h.svc.List(c.Request.Context(), actor(c), eventID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.CampaignList{Items: items})
}

// Get godoc
// @Summary   Get one campaign with delivery counts
// @Tags      campaigns
// @Produce   json
// @Param     id path string true "Campaign ID"
// @Success   200 {object} domain.Campaign
// @Security  CookieAuth
// @Router    /campaigns/{id} [get]
func (h *CampaignHandler) Get(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	cp, err := h.svc.Get(c.Request.Context(), actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, cp)
}

// Cancel godoc
// @Summary   Cancel a campaign (messages not yet sent are cancelled)
// @Tags      campaigns
// @Param     id path string true "Campaign ID"
// @Success   204
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /campaigns/{id} [delete]
func (h *CampaignHandler) Cancel(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Cancel(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Reschedule godoc
// @Summary   Reschedule a campaign that has not started, or run it now
// @Description Moves the campaign to scheduled_at; with run_now (or no scheduled_at) it starts at once. Throttle and quiet hours still apply.
// @Tags      campaigns
// @Accept    json
// @Produce   json
// @Param     id   path string true "Campaign ID"
// @Param     body body dto.RescheduleCampaignRequest true "New time"
// @Success   200 {object} domain.Campaign
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /campaigns/{id} [patch]
func (h *CampaignHandler) Reschedule(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.RescheduleCampaignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	in := service.RescheduleInput{At: req.ScheduledAt, IgnoreQuietHours: req.IgnoreQuietHours}
	if req.RunNow {
		in.At = nil
	}
	cp, err := h.svc.Reschedule(c.Request.Context(), actor(c), id, in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, cp)
}

// Messages godoc
// @Summary   Message log (newest first)
// @Tags      campaigns
// @Produce   json
// @Param     event_id    query string false "Event ID"
// @Param     campaign_id query string false "Campaign ID"
// @Param     invitation_id query string false "Invitation ID (history of one guest)"
// @Success   200 {object} dto.MessageList
// @Security  CookieAuth
// @Router    /messages [get]
func (h *CampaignHandler) Messages(c *gin.Context) {
	eventID, ok := queryUUID(c, "event_id")
	if !ok {
		return
	}
	campaignID, ok := queryUUID(c, "campaign_id")
	if !ok {
		return
	}
	invitationID, ok := queryUUID(c, "invitation_id")
	if !ok {
		return
	}
	items, err := h.svc.Messages(c.Request.Context(), actor(c), eventID, campaignID, invitationID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MessageList{Items: items})
}

// Retry godoc
// @Summary   Retry a failed or cancelled message now
// @Tags      campaigns
// @Param     id path string true "Message log ID"
// @Success   202
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /messages/{id}/retry [post]
func (h *CampaignHandler) Retry(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Retry(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusAccepted)
}

// WhatsAppLink godoc
// @Summary   wa.me link with the personalised message (manual fallback)
// @Description Opens WhatsApp with the text pre-filled; you tap Send. Text only (no image).
// @Tags      campaigns
// @Produce   json
// @Param     id   path  string true  "Invitation ID"
// @Param     kind query string false "invite (default) or reminder"
// @Success   200 {object} dto.LinkResponse
// @Security  CookieAuth
// @Router    /invitations/{id}/whatsapp-link [get]
func (h *CampaignHandler) WhatsAppLink(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	url, err := h.svc.WhatsAppLink(c.Request.Context(), actor(c), id, c.Query("kind"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.LinkResponse{URL: url})
}
