package domainErrors

import "errors"

// ErrInvalidID indicates that a container ID is empty or unsafe for use as a
// single filesystem path component.
var ErrInvalidID = errors.New("invalid container id")
