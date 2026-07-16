package user

import (
	"context"
)

type Repository interface {
	CreateUser(ctx context.Context, username, email, password string) (int32, error)
}
