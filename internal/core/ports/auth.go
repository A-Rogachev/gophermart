package ports

type RegisterUserInput struct {
	Login string
	Pass  string
}

type LoginUserOutput struct {
	ID         int
	HashedPass string
}
