package scheduler

import (
	"context"
	"database/sql"

	"github.com/corvex/panel/internal/server"
	"github.com/rs/zerolog"
)

type Scheduler struct{}

func NewScheduler(_ *server.Manager, _ *server.BackupSystem, _ *sql.DB, _ zerolog.Logger) *Scheduler {
	return &Scheduler{}
}
func (s *Scheduler) Start(ctx context.Context) { <-ctx.Done() }
