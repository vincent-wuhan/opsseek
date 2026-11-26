package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"
	_ "time/tzdata"

	"opsseek/backend/config"
	"opsseek/backend/logging"
	"opsseek/backend/process"
)

func main() {
	logger := logging.NewRaw(os.Stdout)
	cfg, err := config.Load()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}
	configuredLogger, err := logging.New(os.Stdout, cfg.LogFormat)
	if err != nil {
		logger.Error("configure logging", "error_type", "logging", "error", err)
		os.Exit(1)
	}
	logger = configuredLogger
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := process.Run(ctx, logger, cfg); err != nil {
		summary := strings.Join(strings.Fields(err.Error()), " ")
		if len(summary) > 500 {
			summary = summary[:500] + "..."
		}
		logger.Error("service stopped", "error_type", "service-stopped", "error_summary", summary)
		os.Exit(1)
	}
}
