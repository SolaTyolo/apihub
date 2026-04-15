package storage

import "errors"

// ErrNotFound is returned when a delete or update affects zero rows.
var ErrNotFound = errors.New("storage: not found")
