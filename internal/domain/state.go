package domain

import (
	"time"

	"github.com/ToggyO/cocker/internal/domain/errors"
)

// StoredError captures the stage, category, and message of a failure for later inspection.
type StoredError struct {
	Stage   string
	Kind    string
	Message string
}

// ContainerState records a container's lifecycle status, exit result, and diagnostics.
// Its transition methods return the original state on error.
type ContainerState struct {
	Status       Status
	ExitCode     *int
	Signal       *int
	StopReason   string
	LastError    *StoredError
	CleanupError *StoredError
	UpdatedAt    time.Time
}

// BeginStarting moves a created container to starting before runtime setup begins.
func (s ContainerState) BeginStarting(now time.Time) (ContainerState, error) {
	return s.transition(StatusStarting, now)
}

// MarkRunning moves a starting container to running after the caller confirms exec.
func (s ContainerState) MarkRunning(now time.Time) (ContainerState, error) {
	return s.transition(StatusRunning, now)
}

// BeginStopping records why a running container was asked to stop.
func (s ContainerState) BeginStopping(
	now time.Time,
	reason string,
) (ContainerState, error) {
	newState, err := s.transition(StatusStopping, now)
	if err != nil {
		return s, err
	}

	newState.StopReason = reason

	return newState, nil
}

// RecordExit marks a running or stopping container as stopped after cleanup.
// Exactly one of exitCode and signal must be non-nil. A nonzero exit code is valid.
func (s ContainerState) RecordExit(
	now time.Time,
	exitCode *int,
	signal *int,
) (ContainerState, error) {
	if exitCode == nil && signal == nil {
		return s, domainErrors.ErrExitCodeOrSignalRequired
	}

	if exitCode != nil && signal != nil {
		return s, domainErrors.ErrExitCodeAndSignalMutuallyExclusive
	}

	newState, err := s.transition(StatusStopped, now)
	if err != nil {
		return s, err
	}

	newState.ExitCode = nil
	newState.Signal = nil

	if exitCode != nil {
		copied := *exitCode
		newState.ExitCode = &copied
	}

	if signal != nil {
		copied := *signal
		newState.Signal = &copied
	}

	return newState, nil
}

// Fail marks the container as failed and records the cause and any supplied cleanup error.
// It preserves the stop reason and any recorded exit result.
func (s ContainerState) Fail(
	now time.Time,
	cause StoredError,
	cleanupErr *StoredError,
) (ContainerState, error) {
	newState, err := s.transition(StatusFailed, now)
	if err != nil {
		return s, err
	}

	newState.LastError = &cause
	newState.CleanupError = nil

	if cleanupErr != nil {
		copied := *cleanupErr
		newState.CleanupError = &copied
	}

	return newState, nil
}

// Validate checks that the state is a consistent lifecycle snapshot.
func (s ContainerState) Validate() error {
	if !s.Status.IsValid() {
		return domainErrors.ErrInvalidStatus
	}

	if s.UpdatedAt.IsZero() {
		return domainErrors.ErrUpdateTimeRequired
	}

	if s.ExitCode != nil && s.Signal != nil {
		return domainErrors.ErrExitCodeAndSignalMutuallyExclusive
	}

	if s.Status == StatusStopped &&
		s.ExitCode == nil &&
		s.Signal == nil {
		return domainErrors.ErrExitCodeOrSignalRequired
	}

	if s.Status == StatusFailed && s.LastError == nil {
		return domainErrors.ErrFailureDiagnosticsRequired
	}

	return nil
}

// transition returns a copy with only Status and UpdatedAt changed on success.
func (s ContainerState) transition(
	next Status,
	now time.Time,
) (ContainerState, error) {
	newState := s

	if !s.Status.CanTransitionTo(next) {
		return s, domainErrors.NewInvalidTransitionError(string(s.Status), string(next))
	}

	newState.Status = next
	newState.UpdatedAt = now

	return newState, nil
}
