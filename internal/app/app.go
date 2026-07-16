package app

import (
	grpcapp "auth-grpc-service/internal/app/grpc"

	"log/slog"
)

type App struct {
	GRPCServer *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	dsn string,
	// storagePath string,
	// tokenTTL time.Duration,
) *App {
	grpcApp := grpcapp.New(log, grpcPort, dsn)

	return &App{
		GRPCServer: grpcApp,
	}

}
