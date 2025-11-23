package main

import (
	"os"
	"os/signal"
	"syscall"

	"file_storage_grpc/internal/config"
	"file_storage_grpc/internal/logger"
	"file_storage_grpc/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	appLogger, err := logger.New(cfg.LogLevel)
	if err != nil {
		panic(err)
	}
	defer appLogger.Sync()

	appLogger.Infow("starting file storage gRPC server",
		"addr", cfg.ServerAddress,
		"storage", cfg.StoragePath,
		"log_level", cfg.LogLevel,
	)

	srv, err := server.NewServer(cfg, appLogger)
	if err != nil {
		appLogger.Fatalw("failed to create server", "err", err)
	}

	go func() {
		if err := srv.Start(); err != nil {
			appLogger.Fatalw("server stopped with error", "err", err)
		}
	}()

	// graceful shutdown
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs

	appLogger.Info("shutting down...")
	srv.Stop()
	appLogger.Info("shutdown complete")
}
