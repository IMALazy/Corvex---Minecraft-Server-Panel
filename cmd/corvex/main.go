package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexflint/go-arg"
	"github.com/corvex/panel/internal/api"
	"github.com/corvex/panel/internal/auth"
	"github.com/corvex/panel/internal/config"
	"github.com/corvex/panel/internal/db"
	"github.com/rs/zerolog"
	_ "modernc.org/sqlite"
)

var (
	version = "dev"
	commit  = "unknown"
)

type CLIArgs struct {
	Port      int           `arg:"--port,env:CORVEX_PORT" help:"HTTP server port"`
	Host      string        `arg:"--host,env:CORVEX_HOST" help:"HTTP server host"`
	Config    string        `arg:"--config,env:CORVEX_CONFIG" help:"Config file path"`
	NoBanner  bool          `arg:"--no-banner" help:"Suppress startup banner"`
	Version   bool          `arg:"--version" help:"Show version and exit"`
	Start     *StartCmd     `arg:"subcommand:start" help:"Start the panel"`
	Status    *StatusCmd    `arg:"subcommand:status" help:"Show panel status"`
	Update    *UpdateCmd    `arg:"subcommand:update" help:"Check for updates"`
	Uninstall *UninstallCmd `arg:"subcommand:uninstall" help:"Remove binary and PATH entry"`
	Migrate   *MigrateCmd   `arg:"subcommand:migrate" help:"Run database migrations"`
}

type StartCmd struct{}
type StatusCmd struct{}
type UpdateCmd struct{}
type UninstallCmd struct {
	Purge bool `arg:"--purge" help:"Also remove data directory"`
}
type MigrateCmd struct{}

func (StartCmd) Description() string     { return "Start the CORVEX panel server" }
func (StatusCmd) Description() string    { return "Display status of running panel" }
func (UpdateCmd) Description() string    { return "Check for updates" }
func (UninstallCmd) Description() string { return "Uninstall CORVEX panel" }
func (MigrateCmd) Description() string   { return "Run database migrations" }

func main() {
	var args CLIArgs
	arg.MustParse(&args)
	if args.Version {
		fmt.Printf("CORVEX Panel v%s (%s)\n", version, commit)
		return
	}

	cfg, err := config.Load(args.Config)
	if err != nil {
		log.Fatalf("Config load failed: %v", err)
	}
	if args.Port != 0 {
		cfg.Server.Port = args.Port
	}
	if args.Host != "" {
		cfg.Server.Host = args.Host
	}

	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()
	database, err := db.Open(cfg.Database.Path)
	if err != nil {
		logger.Fatal().Err(err).Msg("Database connection failed")
	}
	defer database.Close()
	if err := db.Migrate(database); err != nil {
		logger.Fatal().Err(err).Msg("Database migration failed")
	}

	switch {
	case args.Migrate != nil:
		fmt.Println("Migrations completed successfully")
		return
	case args.Status != nil:
		showStatus(cfg)
		return
	case args.Update != nil:
		doUpdate()
		return
	case args.Uninstall != nil:
		doUninstall(args.Uninstall.Purge)
		return
	default:
		if err := startServer(cfg, database, logger, args.NoBanner); err != nil {
			logger.Fatal().Err(err).Msg("Panel stopped with error")
		}
	}
}

func startServer(cfg *config.Config, database *sql.DB, logger zerolog.Logger, noBanner bool) error {
	if err := auth.InitJWTFromFile(cfg.SessionKeyPath()); err != nil {
		return fmt.Errorf("initialize session key: %w", err)
	}
	sessions := auth.NewSQLiteSessionStore(database)
	authService := auth.NewService(database, sessions, auth.NewRateLimiter())
	router := api.NewRouter(api.Dependencies{
		DB:       database,
		Auth:     authService,
		Sessions: sessions,
		Logger:   logger,
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if !noBanner {
		printBanner(cfg, addr)
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info().Str("addr", addr).Msg("HTTP server starting")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)
	select {
	case sig := <-sigCh:
		logger.Info().Str("signal", sig.String()).Msg("Shutdown signal received")
	case err := <-serverErr:
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		_ = httpServer.Close()
		return fmt.Errorf("HTTP server shutdown: %w", err)
	}
	logger.Info().Msg("CORVEX Panel stopped")
	return nil
}

func printBanner(cfg *config.Config, addr string) {
	fmt.Println()
	fmt.Printf("CORVEX Panel v%s\n", version)
	fmt.Println("Cross-Platform Minecraft & Discord Control")
	fmt.Printf("Web UI/API: http://%s\n", addr)
	fmt.Printf("Database: %s\n", cfg.Database.Path)
	fmt.Printf("Status: Running\n")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()
}

func showStatus(cfg *config.Config) {
	_ = cfg
	fmt.Println("Status check is not implemented yet")
}

func doUpdate() { fmt.Println("Update is not implemented yet") }

func doUninstall(purge bool) {
	_ = purge
	fmt.Println("Uninstall is not implemented yet")
}
