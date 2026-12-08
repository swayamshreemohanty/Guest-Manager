// Command server runs the Guest Manager API.
//
//	guest-manager                 # serve (migrates on start unless MIGRATE_ON_START=false)
//	guest-manager migrate up|down N|version|force N
//	guest-manager admin create --name N --email E   # password on stdin
//	guest-manager admin reset-password --email E    # password on stdin
//
// @title                       Guest Manager API
// @version                     0.1.0
// @description                 Guest lists, personalised WhatsApp invitations and reminders.
// @BasePath                    /api/v1
// @securityDefinitions.apikey  CookieAuth
// @in                          cookie
// @name                        gm_session
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/stdlib"

	_ "github.com/swayam/guest-manager/docs/swagger" // generated spec
	"github.com/swayam/guest-manager/internal/auth"
	"github.com/swayam/guest-manager/internal/channel"
	"github.com/swayam/guest-manager/internal/config"
	"github.com/swayam/guest-manager/internal/database"
	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/jobs"
	"github.com/swayam/guest-manager/internal/media"
	"github.com/swayam/guest-manager/internal/repository/postgres"
	"github.com/swayam/guest-manager/internal/repository/postgres/db"
	"github.com/swayam/guest-manager/internal/service"
	tpl "github.com/swayam/guest-manager/internal/template"
	httpx "github.com/swayam/guest-manager/internal/transport/http"
	"github.com/swayam/guest-manager/internal/transport/http/handler"
)

// version is set at build time: -ldflags "-X main.version=1.2.3" (see Dockerfile).
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println(version)
		return
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	cfg, err := config.Load()
	if err != nil {
		fatal("config", err)
	}
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		if err := runMigrateCLI(cfg, os.Args[2:]); err != nil {
			fatal("migrate", err)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "admin" {
		if err := runAdminCLI(cfg, os.Args[2:], os.Stdin); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}
	if err := serve(cfg); err != nil {
		fatal("server", err)
	}
}

func fatal(what string, err error) {
	slog.Error(what+" failed", "err", err)
	os.Exit(1)
}

func runMigrateCLI(cfg config.Config, args []string) error {
	m, err := database.NewMigrator(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer m.Close()
	cmd := "up"
	if len(args) > 0 {
		cmd = args[0]
	}
	num := func() (int, error) {
		if len(args) < 2 {
			return 0, fmt.Errorf("%s needs a number", cmd)
		}
		return strconv.Atoi(args[1])
	}
	switch cmd {
	case "up":
		err = m.Up()
	case "down":
		var n int
		if n, err = num(); err == nil {
			err = m.Down(n)
		}
	case "force":
		var n int
		if n, err = num(); err == nil {
			err = m.Force(n)
		}
	case "version":
	default:
		return fmt.Errorf("unknown migrate command %q (up|down N|version|force N)", cmd)
	}
	if err != nil {
		return err
	}
	v, dirty, err := m.Version()
	fmt.Printf("schema version %d (dirty=%v)\n", v, dirty)
	return err
}

// runAdminCLI creates the first admin or resets a password from the command
// line. The password is read from the first line of stdin so it never appears
// in the process list, shell history or the env file.
func runAdminCLI(cfg config.Config, args []string, stdin io.Reader) error {
	usage := errors.New("usage: guest-manager admin create --name N --email E | reset-password --email E (password on stdin)")
	if len(args) == 0 {
		return usage
	}
	fs := flag.NewFlagSet("admin "+args[0], flag.ContinueOnError)
	name := fs.String("name", "Admin", "display name")
	email := fs.String("email", "", "email address used to sign in")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *email == "" {
		return usage
	}
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("read password from stdin: %w", err)
	}
	password := strings.TrimRight(line, "\r\n")

	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	q := db.New(pool)
	users := service.NewUserService(postgres.NewUserRepo(q), postgres.NewAuditRepo(q))

	switch args[0] {
	case "create":
		u, err := users.CreateAdminFromCLI(ctx, *name, *email, password)
		if err != nil {
			return err
		}
		fmt.Printf("admin %s <%s> created\n", u.Name, u.Email)
	case "reset-password":
		u, reactivated, err := users.SetPasswordFromCLI(ctx, *email, password)
		if err != nil {
			return err
		}
		fmt.Printf("password for %s <%s> updated\n", u.Name, u.Email)
		if reactivated {
			fmt.Println("the account was deactivated and has been reactivated")
		}
	default:
		return usage
	}
	return nil
}

func serve(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.MigrateOnStart {
		m, err := database.NewMigrator(cfg.DatabaseURL)
		if err != nil {
			return err
		}
		if err := m.Up(); err != nil {
			m.Close()
			return fmt.Errorf("migrate up: %w", err)
		}
		v, _, _ := m.Version()
		m.Close()
		slog.Info("schema migrated", "version", v)
	}
	if err := jobs.Migrate(ctx, pool); err != nil {
		return err
	}

	// Adapters
	q := db.New(pool)
	userRepo := postgres.NewUserRepo(q)
	settingsRepo := postgres.NewSettingsRepo(q)
	auditRepo := postgres.NewAuditRepo(q)
	store := postgres.NewStore(pool)
	contactRepo := postgres.NewContactRepo(store)
	tagRepo := postgres.NewTagRepo(store)
	eventRepo := postgres.NewEventRepo(store)
	guestRepo := postgres.NewGuestRepo(store)
	templateRepo := postgres.NewTemplateRepo(store)
	tokens := auth.NewTokenIssuer(cfg.JWTSecret, cfg.JWTTTL)

	// Services
	authSvc := service.NewAuthService(userRepo, tokens, auditRepo)
	userSvc := service.NewUserService(userRepo, auditRepo)
	qStart, qEnd := splitQuiet(cfg.QuietHours)
	settingsSvc := service.NewSettingsService(settingsRepo, auditRepo, domain.Settings{
		DefaultRegion: cfg.DefaultRegion, Timezone: cfg.Timezone, SendRatePerHour: cfg.SendRatePerHr,
		QuietHoursStart: qStart, QuietHoursEnd: qEnd,
	})

	contactSvc := service.NewContactService(contactRepo, tagRepo, settingsSvc, auditRepo)
	eventSvc := service.NewEventService(eventRepo, guestRepo, auditRepo)
	callSvc := service.NewCallService(postgres.NewCallRepo(store), auditRepo)
	renderer := tpl.Renderer{PublicBaseURL: shortLinkBase(cfg.PublicBaseURL)}
	templateSvc := service.NewTemplateService(templateRepo, eventRepo, guestRepo, renderer, auditRepo)

	mediaLib := media.NewLibrary(cfg.MediaDir, postgres.NewMediaRepo(store))

	// First-run seed
	if err := settingsSvc.Seed(ctx); err != nil {
		return fmt.Errorf("seed settings: %w", err)
	}
	if created, err := userSvc.EnsureAdmin(ctx, cfg.AdminName, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	} else if created {
		slog.Info("first admin created", "email", cfg.AdminEmail)
	}

	// Messaging: channel registry, WhatsApp manager (whatsmeow mode only), River.
	deviceRepo := postgres.NewDeviceRepo(store)
	campaignRepo := postgres.NewCampaignRepo(store)
	registry := channel.NewRegistry()
	registry.Register(channel.LinkChannel{})
	automatic := cfg.WhatsAppMode == "whatsmeow"
	var (
		manager   *channel.Manager
		linker    domain.WhatsAppLinker
		waChannel domain.Channel
	)
	if automatic {
		sqlDB := stdlib.OpenDBFromPool(pool)
		defer sqlDB.Close()
		manager, err = channel.NewManager(ctx, sqlDB, deviceRepo, campaignRepo, slog.Default())
		if err != nil {
			return err
		}
		defer manager.Close()
		st, err := settingsSvc.Get(ctx)
		if err != nil {
			return err
		}
		gate := channel.NewGate(channel.DefaultPolicy(st.SendRatePerHour), campaignRepo.RecentDeviceSends)
		paused := func(ctx context.Context, device uuid.UUID) (bool, error) {
			st, err := settingsSvc.Get(ctx)
			if err != nil {
				return false, err
			}
			gate.SetPerHour(st.SendRatePerHour)
			if st.SendingPaused {
				return true, nil
			}
			d, err := deviceRepo.GetDeviceByID(ctx, device)
			if errors.Is(err, domain.ErrNotFound) {
				return false, domain.ErrChannelNotLinked
			}
			return d.Status == domain.DevicePaused, err
		}
		waChannel = channel.NewRateLimited(channel.NewPausable(manager, paused), gate)
		registry.Register(waChannel)
		linker = manager
		active, err := deviceRepo.ListActiveDevices(ctx)
		if err != nil {
			return err
		}
		manager.Start(ctx, active)
	}
	invitationSvc := service.NewInvitationService(campaignRepo, eventRepo, mediaLib, settingsSvc, waChannel, nil, renderer)
	runner, err := jobs.NewRunner(pool, invitationSvc, automatic)
	if err != nil {
		return err
	}
	invitationSvc.SetScheduler(runner)
	if automatic {
		if err := runner.Start(context.Background()); err != nil {
			return fmt.Errorf("start job runner: %w", err)
		}
	}
	whatsappSvc := service.NewWhatsAppService(deviceRepo, linker, auditRepo)
	campaignSvc := service.NewCampaignService(service.CampaignDeps{
		Campaigns: campaignRepo, Devices: deviceRepo, Templates: templateSvc, Guests: guestRepo, Events: eventRepo,
		Media: mediaLib, Scheduler: runner, Registry: registry, Renderer: renderer, Audit: auditRepo, Enabled: automatic,
	})

	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := httpx.NewRouter(httpx.RouterConfig{
		CORSOrigins:    cfg.CORSOrigins,
		SwaggerEnabled: cfg.SwaggerEnabled,
		Authenticate: func(c *gin.Context, tok string) (domain.User, error) {
			return authSvc.Authenticate(c.Request.Context(), tok)
		},
	}, httpx.Handlers{
		Auth:      handler.NewAuthHandler(authSvc, tokens, cfg.CookieSecure),
		Users:     handler.NewUserHandler(userSvc),
		Settings:  handler.NewSettingsHandler(settingsSvc, auditRepo),
		Health:    handler.NewHealthHandler(pool),
		Contacts:  handler.NewContactHandler(contactSvc),
		Events:    handler.NewEventHandler(eventSvc),
		Templates: handler.NewTemplateHandler(templateSvc, cfg.PublicBaseURL),
		Media:     handler.NewMediaHandler(mediaLib),
		WhatsApp:  handler.NewWhatsAppHandler(whatsappSvc, settingsSvc),
		Campaigns: handler.NewCampaignHandler(campaignSvc),
		Calls:     handler.NewCallHandler(callSvc),
	})

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", "version", version, "addr", cfg.HTTPAddr, "whatsapp_mode", cfg.WhatsAppMode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	if automatic {
		if serr := runner.Stop(shutdownCtx); serr != nil {
			slog.Warn("job runner stop", "err", serr)
		}
	}
	return err
}

func splitQuiet(s string) (string, string) {
	for i := 0; i < len(s); i++ {
		if s[i] == '-' {
			return s[:i], s[i+1:]
		}
	}
	return "21:30", "08:00"
}

// shortLinkBase enables /c/{slug} links in messages only when the app is
// served publicly over HTTPS (e.g. a Cloudflare Tunnel). Otherwise guests get
// the full Google Calendar URL, which always works from their phones.
func shortLinkBase(publicURL string) string {
	if len(publicURL) > 8 && publicURL[:8] == "https://" {
		return publicURL
	}
	return ""
}
