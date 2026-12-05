package server

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/corvex/panel/internal/config"
	"github.com/rs/zerolog"
)

type Console struct{}

func NewConsole(_ any) *Console { return &Console{} }

type MetricsCollector struct{}

func NewMetricsCollector(_ *Manager, _ *sql.DB, _ zerolog.Logger) *MetricsCollector {
	return &MetricsCollector{}
}
func (m *MetricsCollector) Start(ctx context.Context) { <-ctx.Done() }

type BackupSystem struct{}

func NewBackupSystem(_ *Manager, _ *sql.DB, _ *config.Config, _ zerolog.Logger) *BackupSystem {
	return &BackupSystem{}
}

type FileSystem struct{ root string }

func NewFileSystem(root string) *FileSystem { return &FileSystem{root: root} }
func (f *FileSystem) ResolvePath(rel string) (string, error) {
	root, err := filepath.Abs(f.root)
	if err != nil {
		return "", err
	}
	target, err := filepath.Abs(filepath.Join(root, rel))
	if err != nil {
		return "", err
	}
	if target != root && !filepath.IsAbs(target) {
		return "", os.ErrPermission
	}
	return target, nil
}

type Editor struct{}

func NewEditor() *Editor { return &Editor{} }
