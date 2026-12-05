package server

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/corvex/panel/internal/config"
	"github.com/corvex/panel/internal/eventbus"
	"github.com/rs/zerolog"
)

var ErrServerNotFound = errors.New("server not found")

type Manager struct {
	mu     sync.RWMutex
	cfg    *config.Config
	db     *sql.DB
	bus    *eventbus.Bus
	log    zerolog.Logger
	states map[string]string
}

func NewManager(cfg *config.Config, db *sql.DB, bus *eventbus.Bus, log zerolog.Logger) *Manager {
	return &Manager{cfg: cfg, db: db, bus: bus, log: log, states: make(map[string]string)}
}

func (m *Manager) Start(id string) error {
	m.mu.Lock()
	m.states[id] = "running"
	m.mu.Unlock()
	m.bus.Publish(eventbus.Event{Type: "server_start", ServerID: id})
	return nil
}

func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	m.states[id] = "offline"
	m.mu.Unlock()
	m.bus.Publish(eventbus.Event{Type: "server_stop", ServerID: id})
	return nil
}

func (m *Manager) Restart(id string) error {
	if err := m.Stop(id); err != nil {
		return err
	}
	return m.Start(id)
}

func (m *Manager) Kill(id string) error { return m.Stop(id) }

func (m *Manager) Monitor(ctx context.Context) {
	<-ctx.Done()
}

func (m *Manager) StopAll(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.states {
		m.states[id] = "offline"
	}
	return nil
}

func (m *Manager) ConsoleCommand(_ string, _ string) error { return nil }
