package repository

import "errors"

const (
	ErrCreatingStubConnectionMsg = "error while opening stub db connection"
	validOrderNumber             = "12345678903"
	userID                       = 1
)

var ErrDB = errors.New("database is unavailable")
