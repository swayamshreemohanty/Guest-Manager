// Package jobs runs campaigns on River, a Postgres-backed job queue.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/swayam/guest-manager/internal/domain"
	"github.com/swayam/guest-manager/internal/service"
)

const maxSendAttempts = 3

// CampaignArgs is the fan-out job: runs at the campaign's scheduled time.
type CampaignArgs struct {
	CampaignID uuid.UUID `json:"campaign_id"`
}

func (CampaignArgs) Kind() string { return "campaign_fanout" }

// SendInvitationArgs sends one message log (one guest).
type SendInvitationArgs struct {
	LogID uuid.UUID `json:"log_id"`
}

func (SendInvitationArgs) Kind() string { return "send_invitation" }

type CampaignWorker struct {
	river.WorkerDefaults[CampaignArgs]
	svc *service.InvitationService
}

func (w *CampaignWorker) Work(ctx context.Context, job *river.Job[CampaignArgs]) error {
	return w.svc.FanOut(ctx, job.Args.CampaignID)
}

type SendInvitationWorker struct {
	river.WorkerDefaults[SendInvitationArgs]
	svc *service.InvitationService
}

// Timeout covers the inline throttle wait, media upload and typing delay.
func (w *SendInvitationWorker) Timeout(*river.Job[SendInvitationArgs]) time.Duration {
	return 5 * time.Minute
}

func (w *SendInvitationWorker) Work(ctx context.Context, job *river.Job[SendInvitationArgs]) error {
	out := w.svc.Send(ctx, job.Args.LogID, job.Attempt, job.Attempt >= job.MaxAttempts)
	switch {
	case out.Snooze > 0:
		return river.JobSnooze(out.Snooze)
	case out.Err == nil:
		return nil
	case out.Permanent:
		return river.JobCancel(out.Err)
	default:
		return out.Err
	}
}

// Runner owns the River client and implements domain.JobScheduler.
type Runner struct {
	client *river.Client[pgx.Tx]
}

// Migrate creates or upgrades River's tables.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	m, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return err
	}
	res, err := m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("river migrate: %w", err)
	}
	if len(res.Versions) > 0 {
		slog.Info("river migrated", "versions", len(res.Versions))
	}
	return nil
}

// NewRunner builds the River client. svc may get its scheduler later
// (svc.SetScheduler(runner)) to break the construction cycle.
func NewRunner(pool *pgxpool.Pool, svc *service.InvitationService, workersEnabled bool) (*Runner, error) {
	cfg := &river.Config{Logger: slog.Default().With("component", "river")}
	if workersEnabled {
		workers := river.NewWorkers()
		river.AddWorker(workers, &CampaignWorker{svc: svc})
		river.AddWorker(workers, &SendInvitationWorker{svc: svc})
		cfg.Workers = workers
		cfg.Queues = map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 8}}
	}
	c, err := river.NewClient(riverpgxv5.New(pool), cfg)
	if err != nil {
		return nil, err
	}
	return &Runner{client: c}, nil
}

func (r *Runner) Start(ctx context.Context) error { return r.client.Start(ctx) }

func (r *Runner) Stop(ctx context.Context) error {
	err := r.client.Stop(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		return r.client.StopAndCancel(context.Background())
	}
	return err
}

func (r *Runner) EnqueueCampaign(ctx context.Context, campaignID uuid.UUID, at time.Time) (int64, error) {
	res, err := r.client.Insert(ctx, CampaignArgs{CampaignID: campaignID}, &river.InsertOpts{ScheduledAt: at, MaxAttempts: 5})
	if err != nil {
		return 0, err
	}
	return res.Job.ID, nil
}

// CancelJob cancels a job that has not run yet. A job that already finished is left alone.
func (r *Runner) CancelJob(ctx context.Context, jobID int64) error {
	_, err := r.client.JobCancel(ctx, jobID)
	if errors.Is(err, river.ErrNotFound) {
		return nil
	}
	return err
}

func (r *Runner) EnqueueSend(ctx context.Context, logID uuid.UUID, at time.Time) error {
	return r.EnqueueSends(ctx, []domain.ScheduledSend{{LogID: logID, At: at}})
}

func (r *Runner) EnqueueSends(ctx context.Context, sends []domain.ScheduledSend) error {
	params := make([]river.InsertManyParams, len(sends))
	for i, s := range sends {
		params[i] = river.InsertManyParams{
			Args:       SendInvitationArgs{LogID: s.LogID},
			InsertOpts: &river.InsertOpts{ScheduledAt: s.At, MaxAttempts: maxSendAttempts},
		}
	}
	_, err := r.client.InsertMany(ctx, params)
	return err
}
