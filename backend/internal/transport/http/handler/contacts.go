package handler

import (
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/service"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

const maxImportBytes = 10 << 20

type ContactHandler struct{ svc *service.ContactService }

func NewContactHandler(svc *service.ContactService) *ContactHandler { return &ContactHandler{svc: svc} }

// Import godoc
// @Summary   Upload a contacts file for preview
// @Description Parses .vcf, .csv or .xlsx and returns normalised rows. Nothing is saved until commit.
// @Tags      contacts
// @Accept    multipart/form-data
// @Produce   json
// @Param     file   formData file   true  "Contacts file (.vcf, .csv, .xlsx; max 10 MB)"
// @Param     region formData string false "Country for numbers without a country code (ISO, e.g. IN)"
// @Success   200 {object} service.ImportPreview
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /contacts/import [post]
func (h *ContactHandler) Import(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes+1<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "bad_request", "attach the contacts file as 'file'")
		return
	}
	if fh.Size > maxImportBytes {
		fail(c, http.StatusRequestEntityTooLarge, "too_large", "file is larger than 10 MB")
		return
	}
	f, err := fh.Open()
	if err != nil {
		writeErr(c, err)
		return
	}
	defer f.Close()
	p, err := h.svc.PreviewImport(c.Request.Context(), actor(c), filepath.Base(fh.Filename), f, c.PostForm("region"))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

// CommitImport godoc
// @Summary   Save a previewed import
// @Tags      contacts
// @Accept    json
// @Produce   json
// @Param     id   path string true "Import ID"
// @Param     body body dto.CommitImportRequest true "Overrides and tags"
// @Success   200 {object} domain.ImportResult
// @Failure   404 {object} dto.ErrorResponse "Preview expired or not found"
// @Security  CookieAuth
// @Router    /contacts/import/{id}/commit [post]
func (h *ContactHandler) CommitImport(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.CommitImportRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			badRequest(c, err)
			return
		}
	}
	res, err := h.svc.CommitImport(c.Request.Context(), actor(c), id, req.Overrides, req.TagNames)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// List godoc
// @Summary   List my contacts
// @Tags      contacts
// @Produce   json
// @Param     q         query string false "Search name, display name or phone"
// @Param     tag_id    query string false "Tag ID"
// @Param     event_id  query string false "Include invitation info for this event"
// @Param     invited   query string false "yes or no (needs event_id)"
// @Param     page      query int    false "Page (1-based)"
// @Param     page_size query int    false "Page size (max 1000, default 100)"
// @Success   200 {object} dto.ContactList
// @Security  CookieAuth
// @Router    /contacts [get]
func (h *ContactHandler) List(c *gin.Context) {
	f := domain.ContactFilter{Q: c.Query("q")}
	var ok bool
	if f.TagID, ok = optUUID(c, "tag_id"); !ok {
		return
	}
	if f.EventID, ok = optUUID(c, "event_id"); !ok {
		return
	}
	switch c.Query("invited") {
	case "yes":
		t := true
		f.Invited = &t
	case "no":
		v := false
		f.Invited = &v
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "100"))
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 1000 {
		size = 100
	}
	f.Limit, f.Offset = int32(size), int32((page-1)*size)
	items, total, err := h.svc.List(c.Request.Context(), actor(c), f)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.ContactList{Items: items, Total: total})
}

// Create godoc
// @Summary   Add a contact by hand
// @Tags      contacts
// @Accept    json
// @Produce   json
// @Param     body body dto.ContactRequest true "Contact"
// @Success   201 {object} domain.Contact
// @Failure   409 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /contacts [post]
func (h *ContactHandler) Create(c *gin.Context) {
	var req dto.ContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	ct, err := h.svc.Create(c.Request.Context(), actor(c), req.ToInput())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, ct)
}

// Update godoc
// @Summary   Edit a contact
// @Tags      contacts
// @Accept    json
// @Produce   json
// @Param     id   path string true "Contact ID"
// @Param     body body dto.ContactRequest true "Fields to change"
// @Success   200 {object} domain.Contact
// @Security  CookieAuth
// @Router    /contacts/{id} [patch]
func (h *ContactHandler) Update(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var req dto.ContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	ct, err := h.svc.Update(c.Request.Context(), actor(c), id, req.ToInput())
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, ct)
}

// Delete godoc
// @Summary   Delete a contact
// @Tags      contacts
// @Param     id path string true "Contact ID"
// @Success   204
// @Security  CookieAuth
// @Router    /contacts/{id} [delete]
func (h *ContactHandler) Delete(c *gin.Context) {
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

// ListTags godoc
// @Summary   List my tags
// @Tags      tags
// @Produce   json
// @Success   200 {object} dto.TagList
// @Security  CookieAuth
// @Router    /tags [get]
func (h *ContactHandler) ListTags(c *gin.Context) {
	ts, err := h.svc.ListTags(c.Request.Context(), actor(c))
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.TagList{Items: ts})
}

// CreateTag godoc
// @Summary   Create a tag
// @Tags      tags
// @Accept    json
// @Produce   json
// @Param     body body dto.TagRequest true "Tag"
// @Success   201 {object} domain.Tag
// @Failure   409 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /tags [post]
func (h *ContactHandler) CreateTag(c *gin.Context) {
	var req dto.TagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	t, err := h.svc.CreateTag(c.Request.Context(), actor(c), req.Name, req.Colour)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

// DeleteTag godoc
// @Summary   Delete a tag
// @Tags      tags
// @Param     id path string true "Tag ID"
// @Success   204
// @Security  CookieAuth
// @Router    /tags/{id} [delete]
func (h *ContactHandler) DeleteTag(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteTag(c.Request.Context(), actor(c), id); err != nil {
		writeErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// TagContacts godoc
// @Summary   Add or remove a tag on many contacts
// @Tags      tags
// @Accept    json
// @Produce   json
// @Param     body body dto.TagContactsRequest true "Contacts and tag"
// @Success   200 {object} dto.Affected
// @Security  CookieAuth
// @Router    /contacts/tags [post]
func (h *ContactHandler) TagContacts(c *gin.Context) {
	var req dto.TagContactsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	n, err := h.svc.TagContacts(c.Request.Context(), actor(c), req.TagID, req.ContactIDs, req.Action == "add")
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.Affected{Affected: n})
}

func optUUID(c *gin.Context, name string) (*uuid.UUID, bool) {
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
