package ports

import "context"

type UserRepository interface {
	RegisterUser(context.Context, string, string) error
	FindByLogin(context.Context, string) (LoginUserOutput, error)
	UpsertToken(context.Context, int, string) error
	GetUserIDByToken(context.Context, string) (int, error)
}
