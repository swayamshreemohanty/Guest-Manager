package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type WhatsAppHandler struct {
	svc      *service.WhatsAppService
	settings *service.SettingsService
}

func NewWhatsAppHandler(svc *service.WhatsAppService, settings *service.SettingsService) *WhatsAppHandler {
	return &WhatsAppHandler{svc: svc, settings: settings}
}

func (h *WhatsAppHandler) list(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context(), actor(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	st, err := h.settings.Get(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DeviceList{Items: items, Enabled: h.svc.Enabled(), SendingPaused: st.SendingPaused})
}

// ListDevices godoc
// @Summary   List my linked WhatsApp numbers
// @Tags      whatsapp
// @Produce   json
// @Success   200 {object} dto.DeviceList
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices [get]
func (h *WhatsAppHandler) ListDevices(c *gin.Context) { h.list(c) }

// CreateDevice godoc
// @Summary   Start linking a WhatsApp number
// @Description Creates a pending device. Then open the QR stream and scan it in WhatsApp → Linked devices.
// @Tags      whatsapp
// @Accept    json
// @Produce   json
// @Param     body body dto.CreateDeviceRequest false "Label"
// @Success   201 {object} domain.WhatsAppDevice
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices [post]
func (h *WhatsAppHandler) CreateDevice(c *gin.Context) {
	var req dto.CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil && err != io.EOF {
		badRequest(c, err)
		return
	}
	d, err := h.svc.Create(c.Request.Context(), actor(c), req.Label)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, d)
}

// QR godoc
// @Summary   QR code stream for linking (Server-Sent Events)
// @Description Events: `code` {code, timeout_seconds} (render as a QR), then one of `success` {jid}, `timeout`, `error` {error}. Closing the stream before success abandons the pairing.
// @Tags      whatsapp
// @Produce   text/event-stream
// @Param     id path string true "Device ID"
// @Success   200 {object} domain.PairEvent
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices/{id}/qr [get]
func (h *WhatsAppHandler) QR(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	ctx := c.Request.Context()
	events, err := h.svc.Pair(ctx, actor(c), id)
	if err != nil {
		writeErr(c, err)
		return
	}
	w := c.Writer
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	w.Flush()
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			fmt.Fprint(w, ": ping\n\n")
			w.Flush()
		case ev, open := <-events:
			if !open {
				return
			}
			b, _ := json.Marshal(ev)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Type, b)
			w.Flush()
			if ev.Type != "code" {
				return
			}
		}
	}
}

// UpdateDevice godoc
// @Summary   Rename a number or make it my default sender
// @Tags      whatsapp
// @Accept    json
// @Produce   json
// @Param     id   path string true "Device ID"
// @Param     body body dto.UpdateDeviceRequest true "Changes"
// @Success   200 {object} domain.WhatsAppDevice
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices/{id} [patch]
func (h *WhatsAppHandler) UpdateDevice(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	d, err := h.svc.Update(c.Request.Context(), actor(c), id, req.Label, req.IsDefault)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *WhatsAppHandler) setPaused(c *gin.Context, paused bool) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	d, err := h.svc.SetPaused(c.Request.Context(), actor(c), id, paused)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

// PauseDevice godoc
// @Summary   Pause sending from one of my numbers
// @Tags      whatsapp
// @Produce   json
// @Param     id path string true "Device ID"
// @Success   200 {object} domain.WhatsAppDevice
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices/{id}/pause [post]
func (h *WhatsAppHandler) PauseDevice(c *gin.Context) { h.setPaused(c, true) }

// ResumeDevice godoc
// @Summary   Resume sending from one of my numbers
// @Tags      whatsapp
// @Produce   json
// @Param     id path string true "Device ID"
// @Success   200 {object} domain.WhatsAppDevice
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices/{id}/resume [post]
func (h *WhatsAppHandler) ResumeDevice(c *gin.Context) { h.setPaused(c, false) }

// DeleteDevice godoc
// @Summary   Unlink a number (logs it out of WhatsApp)
// @Tags      whatsapp
// @Param     id path string true "Device ID"
// @Success   204
// @Security  CookieAuth
// @Router    /channels/whatsapp/devices/{id} [delete]
func (h *WhatsAppHandler) DeleteDevice(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Unlink(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// KillSwitch godoc
// @Summary   Pause or resume ALL sending (kill switch)
// @Description Admin only. Queued messages wait while paused and continue on resume.
// @Tags      whatsapp
// @Accept    json
// @Produce   json
// @Param     body body dto.KillSwitchRequest true "Paused"
// @Success   200 {object} domain.Settings
// @Failure   403 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /channels/whatsapp/kill-switch [put]
func (h *WhatsAppHandler) KillSwitch(c *gin.Context) {
	var req dto.KillSwitchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	st, err := h.settings.SetSendingPaused(c.Request.Context(), actor(c), req.Paused)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}
