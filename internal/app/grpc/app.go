package grpc

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"auth-grpc-service/internal/infrastructure/db"
	"auth-grpc-service/internal/infrastructure/kafka"
	"auth-grpc-service/internal/infrastructure/repository/pg"
	"auth-grpc-service/internal/service"
	authrpc "auth-grpc-service/internal/transport/grpc/auth"

	"google.golang.org/grpc"
)

type App struct {
	log        *slog.Logger
	gRPCServer *grpc.Server
	port       int
}

func New(
	log *slog.Logger,
	port int,
	dsn string,
) *App {
	gRPCServer := grpc.NewServer()
	kafkaCfg := kafka.Config{
		Brokers: []string{"localhost:9092"},
	}
	dataBase, err := db.NewClientRepository(dsn)
	if err != nil {
		log.Error("failed to connection db", "err", err)
	}
	admin := kafka.NewAdmin(kafkaCfg)

	if err := admin.EnsureTopics(context.Background(), kafka.Topics); err != nil {
		log.Error("failed to create topics", "err", err)
	}

	producer := kafka.NewProducer(kafkaCfg)
	newRepo := pg.NewUser(dataBase)
	authService := service.NewAuthService(newRepo, producer)

	authrpc.Register(gRPCServer, authService, log)
	return &App{
		log:        log,
		gRPCServer: gRPCServer,
		port:       port,
	}
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Run() error {
	const op = "grpcapp.Run"

	log := a.log.With(slog.String("op", op), slog.Int("port", a.port))

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("grpc server is running", slog.String("addr", l.Addr().String()))
	if err := a.gRPCServer.Serve(l); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (a *App) Stop() {
	const op = "grpcapp.Stop"

	a.log.With(slog.String("op", op))

	a.gRPCServer.GracefulStop()
}
