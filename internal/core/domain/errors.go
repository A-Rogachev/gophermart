package domain

import "errors"

var ErrLoginAlreadyExists = errors.New("user with this login already exists")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrInvalidOrderNumber = errors.New("invalid order number")
