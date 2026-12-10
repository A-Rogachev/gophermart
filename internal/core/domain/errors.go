package domain

import "errors"

var ErrLoginAlreadyExists = errors.New("user with this login already exists")
var InvalidCredentials = errors.New("invalid credentials")
var InvalidOrderNumber = errors.New("invalid order number")
