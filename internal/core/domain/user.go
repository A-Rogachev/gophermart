package domain

const (
	loginMaxLength        = 50
	passwordHashMaxLength = 255
)

type User struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (u *User) Validate() error {
	return nil
}
