package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/swayam/guest-manager/internal/transport/http/dto"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct{ db Pinger }

func NewHealthHandler(db Pinger) *HealthHandler { return &HealthHandler{db: db} }

// Healthz godoc
// @Summary  Liveness
// @Tags     health
// @Success  200 {object} dto.Health
// @Router   /healthz [get]
func (h *HealthHandler) Healthz(c *gin.Context) { c.JSON(http.StatusOK, dto.Health{Status: "ok"}) }

// Readyz godoc
// @Summary  Readiness (database reachable)
// @Tags     health
// @Success  200 {object} dto.Health
// @Failure  503 {object} dto.Health
// @Router   /readyz [get]
func (h *HealthHandler) Readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, dto.Health{Status: "database unavailable"})
		return
	}
	c.JSON(http.StatusOK, dto.Health{Status: "ok"})
}
