package domainErrors

import "errors"

// ErrCreationTimeRequired indicates that metadata has no creation time.
var ErrCreationTimeRequired = errors.New("container creation time is required")
