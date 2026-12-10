package ports

type RegisterUserInput struct {
	Login string
	Pass  string
}

type LoginUserOutput struct {
	Id         int
	HashedPass string
}
