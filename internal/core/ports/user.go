package ports

type RegisterUserInput struct {
	Login string
	Pass  string
}

type RegisterUserOutput struct {
	Id        int
	Login     string
	CreatedAt string
}
