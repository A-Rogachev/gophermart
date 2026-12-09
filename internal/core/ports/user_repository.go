package ports

import "context"

type UserRepository interface {
	RegisterUser(context.Context, string, string) error
}
