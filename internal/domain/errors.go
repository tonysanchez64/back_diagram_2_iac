package domain

import "errors"

var (
	// ErrNotFound is returned when a requested resource is not found.
	ErrNotFound = errors.New("resource not found")

	// ErrAccessDenied is returned when access to a resource is denied (e.g., IDOR prevention).
	ErrAccessDenied = errors.New("access denied")

	// ErrInvalidData is returned when the input data is invalid.
	ErrInvalidData = errors.New("invalid data")
)
