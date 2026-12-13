package ports

type RegisterUserInput struct {
	Login    string
	Password string
}

type LoginUserOutput struct {
	ID         int
	HashedPass string
}
