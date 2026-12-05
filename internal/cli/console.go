package cli

import (
	"context"
	"database/sql"

	"github.com/corvex/panel/internal/server"
	"github.com/rs/zerolog"
)

type Console struct{}

func NewConsole(_ *server.Manager, _ *sql.DB, _ zerolog.Logger) *Console { return &Console{} }
func (c *Console) Run(ctx context.Context)                               { <-ctx.Done() }
