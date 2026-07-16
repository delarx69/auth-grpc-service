package pg

import (
	"auth-grpc-service/internal/infrastructure/db"

	"context"
	"database/sql"
	"fmt"
)

type UserRepo struct {
	DB *sql.DB
}

func NewUser(db *db.Client) *UserRepo {
	return &UserRepo{
		DB: db.DB,
	}
}

func (r *UserRepo) CreateUser(ctx context.Context, username, email, password string) (int32, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error: %w", err)
	}
	var userid int32
	err = tx.QueryRowContext(ctx, `INSERT INTO USERS(username, password, email) VALUES ($1,$2,$3) RETURNING userid`, username, password, email).Scan(&userid)
	if err != nil {
		return 0, fmt.Errorf("user is not create: %w", err)
	}
	fmt.Println(userid)
	err = tx.Commit()

	if err != nil {
		return 0, fmt.Errorf("transaction is failed: %w ", err)

	}
	return userid, nil
}
