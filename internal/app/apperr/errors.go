package apperr

import "errors"

var (
	ErrValidation       = errors.New("service: validation failed")
	ErrDuplicateRequest = errors.New("service: duplicate request")
	ErrConflict         = errors.New("service: conflict")
)
