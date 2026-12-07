package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/media"
	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type MediaHandler struct{ lib *media.Library }

func NewMediaHandler(lib *media.Library) *MediaHandler { return &MediaHandler{lib: lib} }

// List godoc
// @Summary   List files in my media folder
// @Tags      media
// @Produce   json
// @Success   200 {object} dto.MediaList
// @Security  CookieAuth
// @Router    /media [get]
func (h *MediaHandler) List(c *gin.Context) {
	items, err := h.lib.List(c.Request.Context(), actor(c).UserID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MediaList{Items: items})
}

// Upload godoc
// @Summary   Upload an image or video into my media folder
// @Description JPEG/PNG up to 16 MB (sent at original resolution), MP4 up to 16 MB. Stored on disk, not in the database.
// @Tags      media
// @Accept    multipart/form-data
// @Produce   json
// @Param     file formData file true "Image or video"
// @Success   201 {object} media.Asset
// @Failure   422 {object} dto.ErrorResponse
// @Security  CookieAuth
// @Router    /media [post]
func (h *MediaHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, media.MaxVideoBytes+1<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "bad_request", "attach the file as 'file' (max 16 MB)")
		return
	}
	f, err := fh.Open()
	if err != nil {
		writeErr(c, err)
		return
	}
	defer f.Close()
	a, err := h.lib.Save(c.Request.Context(), actor(c).UserID, fh.Filename, fh.Size, f)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

// File godoc
// @Summary   Download one of my media files (for previews)
// @Tags      media
// @Param     id path string true "Media ID"
// @Success   200 {file} file
// @Security  CookieAuth
// @Router    /media/{id}/file [get]
func (h *MediaHandler) File(c *gin.Context) {
	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	path, mime, _, err := h.lib.Open(c.Request.Context(), actor(c).UserID, id, false)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.Header("Content-Type", mime)
	c.Header("Cache-Control", "private, max-age=300")
	c.File(path)
}
