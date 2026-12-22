package domainErrors

import "errors"

var (
	// ErrNotFound indicates that the requested container record does not exist.
	ErrNotFound = errors.New("container record not found")
	// ErrAlreadyExists indicates that a record with the requested ID already exists.
	ErrAlreadyExists = errors.New("container record already exists")
	// ErrCorruptRecord indicates that a stored record cannot be decoded or validated.
	ErrCorruptRecord = errors.New("corrupt container record")
	// ErrUnknownSchema indicates that a stored record uses an unsupported schema version.
	ErrUnknownSchema = errors.New("unknown container record schema")
)

// StorageError adds storage operation context while preserving the original cause.
type StorageError struct {
	message string
	err     error
}

// NewStorageError creates a storage error with message and an optional cause.
func NewStorageError(message string, cause error) *StorageError {
	return &StorageError{
		message: message,
		err:     cause,
	}
}

func (e StorageError) Error() string {
	if e.err == nil {
		return e.message
	}
	if e.message == "" {
		return e.err.Error()
	}
	return e.message + ": " + e.err.Error()
}

func (e StorageError) Unwrap() error {
	return e.err
}
