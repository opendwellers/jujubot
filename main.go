package main

import (
	"os"
	// Embed the IANA time zone database so TZ works without OS tzdata
	// (the image is distroless; this costs ~450 KB).
	_ "time/tzdata"

	"github.com/opendwellers/jujubot/pkg/bot"
	"github.com/opendwellers/jujubot/pkg/config"
	"github.com/opendwellers/jujubot/pkg/version"
	"go.uber.org/zap"
)

var logger *zap.Logger

func initLogger() {
	if os.Getenv("IS_DEBUG") == "true" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	zap.ReplaceGlobals(logger)
}

// Documentation for the Go driver can be found
// at https://godoc.org/github.com/mattermost/platform/model#Client
func main() {
	// `jujubot healthcheck` is the readiness probe: the image has no shell or cat.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if _, err := os.Stat(bot.ReadinessFile); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Initialize logger
	initLogger()
	defer func() { _ = logger.Sync() }()

	logger.Sugar().Info("Starting jujubot " + version.String())

	// Load configuration
	logger.Sugar().Info("Loading configuration")
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Sugar().Fatal("Failed to load configuration", zap.Error(err))
	}
	logger.Sugar().Info("Configuration loaded")

	// Create and start the bot
	b, err := bot.New(cfg)
	if err != nil {
		logger.Sugar().Fatal("Failed to create bot", zap.Error(err))
	}

	if err := b.Start(); err != nil {
		logger.Sugar().Fatal("Failed to start bot", zap.Error(err))
	}

	// Block forever
	select {}
}
