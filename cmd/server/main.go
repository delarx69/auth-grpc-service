package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"auth-grpc-service/internal/app"
	"auth-grpc-service/internal/config"
)

const (
	envLocal = "local"

// envDev   = "dev"
// envProd  = "prod"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("Config is not founded")
	}
	log := setupLogger(*cfg.Env)

	log.Info("START APPLICATION", slog.String("env", *cfg.Env))

	// TODO: инициализация предложения (app)
	application := app.New(log, cfg.GRPCServer.GRPCServerPort, cfg.DataBase.DSN)
	log.Info("APPLICATION IS = ", "application", application)
	go application.GRPCServer.MustRun()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	sysSig := <-stop

	log.Info("stopping application", slog.String("signal", sysSig.String()))

	application.GRPCServer.Stop()

	log.Info("Gracefullstopdown! Application stop! :) ")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		fmt.Println("bilo")
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	}
	return log
}
