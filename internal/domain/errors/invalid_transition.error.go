package domainErrors

import (
	"fmt"
)

// InvalidTransitionError identifies a rejected transition between lifecycle statuses.
type InvalidTransitionError struct {
	FromStatus string
	ToStatus   string
}

// NewInvalidTransitionError describes a rejected transition from fromStatus to toStatus.
func NewInvalidTransitionError(fromStatus, toStatus string) *InvalidTransitionError {
	return &InvalidTransitionError{
		FromStatus: fromStatus,
		ToStatus:   toStatus,
	}
}

// Error reports the current and requested statuses.
func (e InvalidTransitionError) Error() string {
	return fmt.Sprintf("transition error: from %s to %s", e.FromStatus, e.ToStatus)
}
