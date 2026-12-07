package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/phone"
	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type SettingsHandler struct {
	svc   *service.SettingsService
	audit domain.AuditReader
}

func NewSettingsHandler(svc *service.SettingsService, audit domain.AuditReader) *SettingsHandler {
	return &SettingsHandler{svc: svc, audit: audit}
}

// Get godoc
// @Summary   App settings
// @Tags      settings
// @Produce   json
// @Success   200 {object} domain.Settings
// @Security  CookieAuth
// @Router    /settings [get]
func (h *SettingsHandler) Get(c *gin.Context) {
	s, err := h.svc.Get(c.Request.Context())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// Update godoc
// @Summary   Update app settings
// @Tags      settings
// @Accept    json
// @Produce   json
// @Param     body body domain.Settings true "Settings"
// @Success   200 {object} domain.Settings
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /settings [put]
func (h *SettingsHandler) Update(c *gin.Context) {
	var in domain.Settings
	if err := c.ShouldBindJSON(&in); err != nil {
		badRequest(c, err)
		return
	}
	s, err := h.svc.Update(c.Request.Context(), actor(c), in)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

// ParsePhone godoc
// @Summary   Parse a phone number
// @Description Returns E.164, detected country and validity. Region defaults to the app's default_region.
// @Tags      phone
// @Accept    json
// @Produce   json
// @Param     body body dto.PhoneParseRequest true "Number"
// @Success   200 {object} phone.Parsed
// @Security  CookieAuth
// @Router    /phone/parse [post]
func (h *SettingsHandler) ParsePhone(c *gin.Context) {
	var req dto.PhoneParseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	region := req.Region
	if region == "" {
		s, err := h.svc.Get(c.Request.Context())
		if err != nil {
			writeErr(c, err)
			return
		}
		region = s.DefaultRegion
	}
	c.JSON(http.StatusOK, phone.Parse(req.Number, region))
}

// AuditLogs godoc
// @Summary   Audit log
// @Tags      audit
// @Produce   json
// @Param     limit  query int false "Page size (max 200)"
// @Param     offset query int false "Offset"
// @Success   200 {object} dto.AuditList
// @Security  CookieAuth
// @Router    /audit-logs [get]
func (h *SettingsHandler) AuditLogs(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	items, err := h.audit.ListAudit(c.Request.Context(), int32(limit), int32(offset))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.AuditList{Items: items})
}
