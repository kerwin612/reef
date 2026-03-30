package main

import (
	"context"
	"encoding/json"
	"flag"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kerwin612/reef/internal/core/config"
	"github.com/kerwin612/reef/internal/core/server"
	"github.com/kerwin612/reef/internal/mock"
	"github.com/kerwin612/reef/internal/modules/observer"
)

var consoleFS fs.FS

func main() {
	if len(os.Args) > 1 && os.Args[1] == "mock" {
		runMock(os.Args[2:])
		return
	}

	cfgPath := flag.String("config", "", "path to reef.yaml")
	dev := flag.Bool("dev", false, "dev mode (skip embedded console)")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	var staticFS fs.FS
	if !*dev {
		staticFS = consoleFS
	}

	srv := server.New(cfg.Server, staticFS)

	// Extract observer config from modules map and register.
	var obsCfg observer.Config
	if raw, ok := cfg.Modules["observer"]; ok {
		b, _ := json.Marshal(raw)
		_ = json.Unmarshal(b, &obsCfg)
	}
	obsCfg.SetServerToken = srv.SetToken
	srv.Register(observer.New(obsCfg))

	if err := srv.Start(); err != nil {
		slog.Error("failed to start", "err", err)
		os.Exit(1)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Stop(ctx)
}

func runMock(args []string) {
	fs := flag.NewFlagSet("mock", flag.ExitOnError)
	dir := fs.String("dir", "/tmp/reef-mock-openclaw", "mock data output directory")
	sessions := fs.Int("sessions", 5, "initial number of sessions")
	interval := fs.Duration("interval", 3*time.Second, "activity generation interval")
	_ = fs.Parse(args)

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	gen := mock.NewGenerator(*dir)
	if err := gen.Init(*sessions); err != nil {
		slog.Error("mock init failed", "err", err)
		os.Exit(1)
	}

	slog.Info("mock OC initialized", "dir", *dir, "sessions", *sessions)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	mock.Run(ctx, gen, *interval)
}
