package event

import "context"

type Publisher interface {
	UserRegistered(
		ctx context.Context,
		userId int32,
		email string,
		username string,
	) error
}
