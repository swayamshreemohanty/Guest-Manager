package handler

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/service"
	tpl "github.com/swayam/guest-manager/internal/template"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type TemplateHandler struct {
	svc           *service.TemplateService
	publicBaseURL string
}

func NewTemplateHandler(svc *service.TemplateService, publicBaseURL string) *TemplateHandler {
	return &TemplateHandler{svc: svc, publicBaseURL: publicBaseURL}
}

// Get godoc
// @Summary   Get the invite or reminder template for an event
// @Tags      templates
// @Produce   json
// @Param     id   path string true "Event ID"
// @Param     kind path string true "invite or reminder"
// @Success   200 {object} domain.MessageTemplate
// @Security  CookieAuth
// @Router    /events/{id}/templates/{kind} [get]
func (h *TemplateHandler) Get(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	t, err := h.svc.Get(c.Request.Context(), actor(c), id, c.Param("kind"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// Put godoc
// @Summary   Save the invite or reminder template for an event
// @Tags      templates
// @Accept    json
// @Produce   json
// @Param     id   path string true "Event ID"
// @Param     kind path string true "invite or reminder"
// @Param     body body dto.TemplateRequest true "Template"
// @Success   200 {object} domain.MessageTemplate
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /events/{id}/templates/{kind} [put]
func (h *TemplateHandler) Put(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.TemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.Save(c.Request.Context(), actor(c), domain.MessageTemplate{
		EventID: id, Kind: c.Param("kind"), Body: req.Body,
		IncludeImage: req.IncludeImage, IncludeCalendar: req.IncludeCalendar,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

// Preview godoc
// @Summary   Render a template for one guest
// @Tags      templates
// @Accept    json
// @Produce   json
// @Param     id   path string true "Event ID"
// @Param     body body service.PreviewRequest true "What to render"
// @Success   200 {object} service.PreviewResult
// @Security  CookieAuth
// @Router    /events/{id}/preview [post]
func (h *TemplateHandler) Preview(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req service.PreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	res, err := h.svc.Preview(c.Request.Context(), actor(c), id, req)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// Calendar godoc
// @Summary   Public calendar link for an event
// @Description /c/{slug} redirects to Google Calendar; /c/{slug}.ics downloads an .ics file for Apple and Outlook.
// @Tags      public
// @Param     slug path string true "Event slug, optionally ending in .ics"
// @Success   302
// @Success   200 {string} string "text/calendar"
// @Failure   404
// @Router    /c/{slug} [get]
func (h *TemplateHandler) Calendar(c *gin.Context) {
	slug := c.Param("slug")
	asICS := strings.HasSuffix(slug, ".ics")
	slug = strings.TrimSuffix(slug, ".ics")
	e, err := h.svc.PublicEvent(c.Request.Context(), slug)
	if err != nil {
		c.String(http.StatusNotFound, "Event not found")
		return
	}
	info := service.EventInfo(e)
	if asICS {
		host := "guest-manager"
		if u, err := url.Parse(h.publicBaseURL); err == nil && u.Host != "" {
			host = u.Host
		}
		c.Header("Content-Disposition", `attachment; filename="`+slug+`.ics"`)
		c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(tpl.ICS(info, host, time.Now())))
		return
	}
	c.Redirect(http.StatusFound, tpl.GoogleCalendarURL(info))
}
