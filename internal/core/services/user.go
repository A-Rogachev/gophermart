package services

type UserService struct {
	repository string
}

func NewUserService(repository string) (*UserService, error) {
	return &UserService{}, nil
}

func (s *UserService) Login(login string, password string) (string, error) {
	return "", nil
}

func (s *UserService) Register(login string, password string) error {
	return nil
}
