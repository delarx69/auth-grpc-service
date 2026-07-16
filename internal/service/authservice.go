package service

import (
	"context"
	"fmt"

	ssov1 "auth-grpc-service/gen/go/auth"
	"auth-grpc-service/internal/domain/event"
	"auth-grpc-service/internal/infrastructure/repository/pg"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo      *pg.UserRepo
	publisher event.Publisher
}

func NewAuthService(repo *pg.UserRepo, publisher event.Publisher) *AuthService {
	return &AuthService{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *AuthService) RegisterNewUser(ctx context.Context, req *ssov1.RegistrRequest) (int32, error) {
	password := req.GetPassword()
	if password == "" {
		return 0, fmt.Errorf("email is empty")

	}
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("error with hashed password: %w ", err)
	}
	userId, err := s.repo.CreateUser(ctx, req.GetUsername(), req.GetEmail(), string(hashPassword))
	if err != nil {
		return 0, fmt.Errorf("user is not created: %w", err)
	}

	err = s.publisher.UserRegistered(ctx, userId, req.GetEmail(), req.GetUsername())
	if err != nil {
		fmt.Println("SOSAAAAAAAAAAAAAAAL: %w", err)
	}
	return userId, nil

}
