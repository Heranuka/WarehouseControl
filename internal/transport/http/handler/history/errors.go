package history

import "errors"

var (
	ErrBadRequest = errors.New("invalid request body")
	ErrInvalidID  = errors.New("invalid request ID")
)
