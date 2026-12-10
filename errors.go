package base

import "errors"

var (
	// ErrInvalidConfig reports a Config that failed validation.
	ErrInvalidConfig = errors.New("appwrite-go-kit: invalid config")
)
