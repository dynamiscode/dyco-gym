package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/dynamiscode/dyco-gym/internal/appmodules/generated"
	"github.com/dynamiscode/dyco-gym/internal/bootstrap"
	"github.com/dynamiscode/dyco-gym/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.LoadSharedFrom(os.LookupEnv)
	if err != nil {
		slog.Error("configuration invalid", "error", err)
		os.Exit(1)
	}
	cfg.PrivateUIServiceCredential, err = config.LoadPrivateUIFrom(os.LookupEnv, cfg.PublicURL)
	if err != nil {
		slog.Error("private UI configuration invalid", "error", err)
		os.Exit(1)
	}

	agentConfig, err := config.LoadAgentFrom(os.LookupEnv, cfg.PublicURL)
	if err != nil {
		slog.Error("Agent configuration invalid", "error", err)
		os.Exit(1)
	}

	filesConfig, err := config.LoadFilesFrom(os.LookupEnv)
	if err != nil {
		slog.Error("Files configuration invalid", "error", err)
		os.Exit(1)
	}

	clientsConfig, err := config.LoadClientsFrom(os.LookupEnv)
	if err != nil {
		slog.Error("Clients configuration invalid", "error", err)
		os.Exit(1)
	}

	aiConfig, err := config.LoadAIFrom(os.LookupEnv)
	if err != nil {
		slog.Error("AI configuration invalid", "error", err)
		os.Exit(1)
	}

	if err := bootstrap.Run(ctx, cfg, generated.Plan(agentConfig, filesConfig, clientsConfig, aiConfig)); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}
