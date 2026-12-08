// Package http wires Gin routes to handlers.
package http

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"golang.org/x/time/rate"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/transport/http/handler"
	mw "github.com/swayam/guest-manager/internal/transport/http/middleware"
)

type Handlers struct {
	Auth      *handler.AuthHandler
	Users     *handler.UserHandler
	Settings  *handler.SettingsHandler
	Health    *handler.HealthHandler
	Contacts  *handler.ContactHandler
	Events    *handler.EventHandler
	Templates *handler.TemplateHandler
	Media     *handler.MediaHandler
	WhatsApp  *handler.WhatsAppHandler
	Campaigns *handler.CampaignHandler
	Calls     *handler.CallHandler
}

type RouterConfig struct {
	CORSOrigins    []string
	SwaggerEnabled bool
	Authenticate   func(c *gin.Context, token string) (domain.User, error)
}

func NewRouter(cfg RouterConfig, h Handlers) *gin.Engine {
	r := gin.New()
	r.MaxMultipartMemory = 8 << 20
	r.Use(mw.RequestID(), mw.Logger(), mw.Recovery())
	if len(cfg.CORSOrigins) > 0 {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     cfg.CORSOrigins,
			AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:     []string{"Content-Type", "X-Request-ID"},
			AllowCredentials: true,
			MaxAge:           12 * time.Hour,
		}))
	}

	r.GET("/healthz", h.Health.Healthz)
	r.GET("/readyz", h.Health.Readyz)
	if cfg.SwaggerEnabled {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	r.GET("/c/:slug", h.Templates.Calendar)

	v1 := r.Group("/api/v1")
	v1.GET("/healthz", h.Health.Healthz)
	v1.GET("/readyz", h.Health.Readyz)
	v1.POST("/auth/login", mw.RateLimitByIP(rate.Every(6*time.Second), 10), h.Auth.Login)
	v1.POST("/auth/logout", h.Auth.Logout)

	authed := v1.Group("", mw.RequireAuth(cfg.Authenticate))
	authed.GET("/me", h.Auth.Me)
	authed.PUT("/me/password", h.Auth.ChangePassword)
	authed.GET("/settings", h.Settings.Get)
	authed.POST("/phone/parse", h.Settings.ParsePhone)

	authed.POST("/contacts/import", h.Contacts.Import)
	authed.POST("/contacts/import/:id/commit", h.Contacts.CommitImport)
	authed.GET("/contacts", h.Contacts.List)
	authed.POST("/contacts", h.Contacts.Create)
	authed.POST("/contacts/tags", h.Contacts.TagContacts)
	authed.PATCH("/contacts/:id", h.Contacts.Update)
	authed.DELETE("/contacts/:id", h.Contacts.Delete)
	authed.GET("/media", h.Media.List)
	authed.POST("/media", h.Media.Upload)
	authed.GET("/media/:id/file", h.Media.File)
	authed.GET("/tags", h.Contacts.ListTags)
	authed.POST("/tags", h.Contacts.CreateTag)
	authed.DELETE("/tags/:id", h.Contacts.DeleteTag)

	authed.GET("/events", h.Events.List)
	authed.GET("/dashboard/stats", h.Events.Stats)
	authed.GET("/events/:id", h.Events.Get)
	authed.GET("/events/:id/invitations", h.Events.Invitations)
	authed.PUT("/events/:id/guests", h.Events.SaveGuests)
	authed.GET("/events/:id/templates/:kind", h.Templates.Get)
	authed.PUT("/events/:id/templates/:kind", h.Templates.Put)
	authed.POST("/events/:id/preview", h.Templates.Preview)
	authed.PATCH("/invitations/:id", h.Events.UpdateInvitation)
	authed.DELETE("/invitations/:id", h.Events.DeleteInvitation)
	authed.GET("/invitations/:id/whatsapp-link", h.Campaigns.WhatsAppLink)
	authed.GET("/events/:id/calls", h.Calls.Guests)
	authed.POST("/invitations/:id/calls", h.Calls.Log)
	authed.GET("/invitations/:id/calls", h.Calls.History)
	authed.DELETE("/calls/:id", h.Calls.Undo)

	authed.GET("/channels/whatsapp/devices", h.WhatsApp.ListDevices)
	authed.POST("/channels/whatsapp/devices", h.WhatsApp.CreateDevice)
	authed.GET("/channels/whatsapp/devices/:id/qr", h.WhatsApp.QR)
	authed.PATCH("/channels/whatsapp/devices/:id", h.WhatsApp.UpdateDevice)
	authed.POST("/channels/whatsapp/devices/:id/pause", h.WhatsApp.PauseDevice)
	authed.POST("/channels/whatsapp/devices/:id/resume", h.WhatsApp.ResumeDevice)
	authed.DELETE("/channels/whatsapp/devices/:id", h.WhatsApp.DeleteDevice)

	authed.POST("/campaigns", h.Campaigns.Create)
	authed.GET("/campaigns", h.Campaigns.List)
	authed.GET("/campaigns/:id", h.Campaigns.Get)
	authed.PATCH("/campaigns/:id", h.Campaigns.Reschedule)
	authed.DELETE("/campaigns/:id", h.Campaigns.Cancel)
	authed.GET("/messages", h.Campaigns.Messages)
	authed.POST("/messages/:id/retry", h.Campaigns.Retry)

	admin := authed.Group("", mw.RequireRole(domain.RoleAdmin))
	admin.GET("/users", h.Users.List)
	admin.POST("/users", h.Users.Create)
	admin.PATCH("/users/:id", h.Users.Update)
	admin.DELETE("/users/:id", h.Users.Delete)
	admin.POST("/users/:id/reset-password", h.Users.ResetPassword)
	admin.PUT("/settings", h.Settings.Update)
	admin.GET("/audit-logs", h.Settings.AuditLogs)
	admin.POST("/events", h.Events.Create)
	admin.PATCH("/events/:id", h.Events.Update)
	admin.PUT("/channels/whatsapp/kill-switch", h.WhatsApp.KillSwitch)

	return r
}
