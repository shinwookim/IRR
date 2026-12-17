package storage

import "errors"

var (
	ErrNotFound      = errors.New("storage: file not found")
	ErrAlreadyExists = errors.New("storage: file already exists")
	ErrInvalidKey    = errors.New("storage: invalid key")
	ErrNotDirectory  = errors.New("storage: not a directory")
)
