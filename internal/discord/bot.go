package discord

import (
	"context"

	"github.com/corvex/panel/internal/config"
	"github.com/corvex/panel/internal/eventbus"
	"github.com/corvex/panel/internal/server"
	"github.com/rs/zerolog"
)

type Bot struct{}

func NewBot(_ *config.Config, _ *server.Manager, _ *eventbus.Bus, _ zerolog.Logger) (*Bot, error) {
	return &Bot{}, nil
}
func (b *Bot) Start(ctx context.Context) { <-ctx.Done() }
func (b *Bot) Stop()                     {}
