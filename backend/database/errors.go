// Storage-layer errors, kept here so services can check them without importing repositories or caches.

package database

import "errors"

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrMissingRef    = errors.New("referenced record does not exist")
)
