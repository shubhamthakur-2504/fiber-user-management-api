package models

import "errors"

// Standardized domain sentinel errors
var (
    ErrNotFound       = errors.New("resource not found")
    ErrInvalidInput   = errors.New("invalid input data")
    ErrAlreadyExists  = errors.New("resource already exists")
    ErrInternalServer = errors.New("an unexpected error occurred")
)
