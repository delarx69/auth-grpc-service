package auth

import (
	ssov1 "auth-grpc-service/gen/go/auth"
	"context"
	"fmt"
	"log/slog"

	"google.golang.org/grpc"
)

type authService interface {
	RegisterNewUser(ctx context.Context, req *ssov1.RegistrRequest) (int32, error)
}

type serverAPI struct {
	ssov1.UnimplementedAuthServer
	auth authService
	log  *slog.Logger
}

/*
func Register(gRPC *grpc.Server, h authService) {
	fmt.Println("AUTH SERVICE REGISTRATED")
	ssov1.RegisterAuthServer(gRPC, &serverAPI{auth: h})
}
*/

func Register(gRPC *grpc.Server, h authService, log *slog.Logger) {
	ssov1.RegisterAuthServer(gRPC, &serverAPI{
		auth: h,
		log:  log,
	})
}
func (s *serverAPI) Login(ctx context.Context, req *ssov1.LoginRequest) (*ssov1.LoginResponse, error) {
	panic("imolement me!")
}

func (s *serverAPI) Registr(ctx context.Context, req *ssov1.RegistrRequest) (*ssov1.RegistrResponse, error) {
	result, err := s.auth.RegisterNewUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("proccess registered user is failed: %w", err)
	}
	//userId, err := strconv.ParseInt(result, 10, 32)
	/*	if err != nil {
		return nil, fmt.Errorf("userID is empty: %w", err)
	}*/
	fmt.Println(result)
	response := ssov1.RegistrResponse{
		UserId: result,
	}
	return &response, nil
}
