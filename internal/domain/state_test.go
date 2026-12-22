package domain

import (
	"testing"
	"time"

	domainErrors "github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/ToggyO/cocker/internal/ptr"
	"github.com/stretchr/testify/require"
)

func TestContainerState_Transition(t *testing.T) {
	testCases := []containerStateTestCase{
		{
			name: "successful state transition",
			from: ContainerState{Status: StatusRunning, LastError: &StoredError{Message: "previous diagnostic"}},
			to:   ContainerState{Status: StatusStopping, UpdatedAt: time.Now()},
		},
		{
			name:        "invalid state transition from 'created' to 'stopping'",
			from:        ContainerState{Status: StatusCreated},
			to:          ContainerState{Status: StatusStopping, UpdatedAt: time.Now()},
			expectedErr: buildAssertTransitionErrorFunc(StatusCreated, StatusStopping),
		},
		{
			name:        "invalid state transition from 'stopping' to 'stopping'",
			from:        ContainerState{Status: StatusStopping},
			to:          ContainerState{Status: StatusStopping, UpdatedAt: time.Now()},
			expectedErr: buildAssertTransitionErrorFunc(StatusStopping, StatusStopping),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			state, err := tc.from.transition(tc.to.Status, tc.to.UpdatedAt)
			if tc.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tc.to.Status, state.Status)
				require.Equal(t, tc.to.UpdatedAt, state.UpdatedAt)

				require.Equal(t, tc.from.ExitCode, state.ExitCode)
				require.Equal(t, tc.from.Signal, state.Signal)
				require.Equal(t, tc.from.StopReason, state.StopReason)
				require.Equal(t, tc.from.LastError, state.LastError)
				require.Equal(t, tc.from.CleanupError, state.CleanupError)
			} else {
				require.Error(t, err)
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
			}
		})
	}
}

func TestContainerState_BeginStarting(t *testing.T) {
	before := time.Unix(100, 0)
	now := before.Add(time.Second)
	testCases := []containerStateTestCase{
		{
			name: "created to starting",
			from: ContainerState{Status: StatusCreated, UpdatedAt: before, LastError: &StoredError{Message: "previous diagnostic"}},
			to:   ContainerState{Status: StatusStarting, UpdatedAt: now, LastError: &StoredError{Message: "previous diagnostic"}},
		},
		{
			name:        "reject stopped to starting",
			from:        ContainerState{Status: StatusStopped, UpdatedAt: before},
			expectedErr: buildAssertTransitionErrorFunc(StatusStopped, StatusStarting),
		},
		{
			name:        "reject starting to starting",
			from:        ContainerState{Status: StatusStarting, UpdatedAt: before},
			expectedErr: buildAssertTransitionErrorFunc(StatusStarting, StatusStarting),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			initial := tc.from
			state, err := initial.BeginStarting(now)
			require.Equal(t, tc.from, initial)
			if tc.expectedErr != nil {
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.to, state)
		})
	}
}

func TestContainerState_MarkRunning(t *testing.T) {
	before := time.Unix(100, 0)
	now := before.Add(time.Second)
	testCases := []containerStateTestCase{
		{
			name: "starting to running",
			from: ContainerState{Status: StatusStarting, UpdatedAt: before, LastError: &StoredError{Message: "previous diagnostic"}},
			to:   ContainerState{Status: StatusRunning, UpdatedAt: now, LastError: &StoredError{Message: "previous diagnostic"}},
		},
		{
			name:        "reject created to running",
			from:        ContainerState{Status: StatusCreated, UpdatedAt: before},
			expectedErr: buildAssertTransitionErrorFunc(StatusCreated, StatusRunning),
		},
		{
			name:        "reject running to running",
			from:        ContainerState{Status: StatusRunning, UpdatedAt: before},
			expectedErr: buildAssertTransitionErrorFunc(StatusRunning, StatusRunning),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			initial := tc.from
			state, err := initial.MarkRunning(now)
			require.Equal(t, tc.from, initial)
			if tc.expectedErr != nil {
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
				return
			}

			require.NoError(t, err)
			require.Equal(t, tc.to, state)
		})
	}
}

func TestContainerState_BeginStopping(t *testing.T) {
	testCases := []containerStateTestCase{
		{
			name: "successful state begin stopping",
			from: ContainerState{Status: StatusRunning, LastError: &StoredError{Message: "previous diagnostic"}},
			to:   ContainerState{Status: StatusStopping, UpdatedAt: time.Now(), StopReason: "SIGTERM"},
		},
		{
			name:        "invalid state begin stopping from 'created' to 'stopping'",
			from:        ContainerState{Status: StatusCreated},
			to:          ContainerState{Status: StatusStopping, UpdatedAt: time.Now()},
			expectedErr: buildAssertTransitionErrorFunc(StatusCreated, StatusStopping),
		},
		{
			name:        "invalid state begin stopping from 'stopping' to 'stopping'",
			from:        ContainerState{Status: StatusStopping, StopReason: "original"},
			to:          ContainerState{Status: StatusStopping, UpdatedAt: time.Now()},
			expectedErr: buildAssertTransitionErrorFunc(StatusStopping, StatusStopping),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			state, err := tc.from.BeginStopping(tc.to.UpdatedAt, tc.to.StopReason)
			if tc.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tc.to.Status, state.Status)
				require.Equal(t, tc.to.UpdatedAt, state.UpdatedAt)
				require.Equal(t, tc.to.StopReason, state.StopReason)

				require.Equal(t, tc.from.ExitCode, state.ExitCode)
				require.Equal(t, tc.from.Signal, state.Signal)
				require.Equal(t, tc.from.LastError, state.LastError)
				require.Equal(t, tc.from.CleanupError, state.CleanupError)
			} else {
				require.Error(t, err)
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
			}
		})
	}
}

func TestContainerState_RecordExit(t *testing.T) {
	testCases := []containerStateTestCase{
		{
			name: "exit code clears previous signal",
			from: ContainerState{Status: StatusStopping, Signal: ptr.To(15)},
			to:   ContainerState{Status: StatusStopped, ExitCode: ptr.To(0), UpdatedAt: time.Unix(100, 0)},
		},
		{
			name: "signal clears previous exit code",
			from: ContainerState{Status: StatusStopping, ExitCode: ptr.To(42)},
			to:   ContainerState{Status: StatusStopped, Signal: ptr.To(9), UpdatedAt: time.Unix(100, 0)},
		},
		{
			name: "successful state record exit - exit code: 0, signal: nil",
			from: ContainerState{Status: StatusRunning, StopReason: "SIGTERM"},
			to:   ContainerState{Status: StatusStopped, ExitCode: ptr.To(0), StopReason: "SIGTERM", UpdatedAt: time.Now()},
		},
		{
			name: "successful state record exit - exit code: 42, signal: nil",
			from: ContainerState{Status: StatusRunning, StopReason: "SIGTERM"},
			to:   ContainerState{Status: StatusStopped, ExitCode: ptr.To(42), StopReason: "SIGTERM", UpdatedAt: time.Now()},
		},
		{
			name: "successful state record exit - exit code: nil, signal: 15",
			from: ContainerState{Status: StatusStopping, StopReason: "SIGTERM"},
			to:   ContainerState{Status: StatusStopped, Signal: ptr.To(15), UpdatedAt: time.Now()},
		},
		{
			name: "invalid state record exit - exit code: 0, signal: 15 - setting both are not allowed",
			from: ContainerState{Status: StatusRunning, StopReason: "SIGTERM"},
			to:   ContainerState{Status: StatusStopped, ExitCode: ptr.To(0), Signal: ptr.To(15), UpdatedAt: time.Now()},
			expectedErr: func(t *testing.T, err error) {
				require.ErrorIs(t, err, domainErrors.ErrExitCodeAndSignalMutuallyExclusive)
			},
		},
		{
			name: "invalid state record exit - exit code: nil, signal: nil - at least one of them are required",
			from: ContainerState{Status: StatusRunning, StopReason: "SIGTERM"},
			to:   ContainerState{Status: StatusStopped, UpdatedAt: time.Now()},
			expectedErr: func(t *testing.T, err error) {
				require.ErrorIs(t, err, domainErrors.ErrExitCodeOrSignalRequired)
			},
		},
		{
			name:        "cannot record exit while starting",
			from:        ContainerState{Status: StatusStarting},
			to:          ContainerState{Status: StatusStopped, ExitCode: ptr.To(0), UpdatedAt: time.Now()},
			expectedErr: buildAssertTransitionErrorFunc(StatusStarting, StatusStopped),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			state, err := tc.from.RecordExit(tc.to.UpdatedAt, tc.to.ExitCode, tc.to.Signal)
			if tc.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tc.to.Status, state.Status)
				require.Equal(t, tc.to.UpdatedAt, state.UpdatedAt)
				require.Equal(t, tc.to.ExitCode, state.ExitCode)
				require.Equal(t, tc.to.Signal, state.Signal)
				require.Equal(t, tc.from.StopReason, state.StopReason)
			} else {
				require.Error(t, err)
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
			}
		})
	}
}

func TestContainerState_RecordExit_CopiesExitCode(t *testing.T) {
	initial := ContainerState{Status: StatusRunning}
	exitCode := 42
	state, err := initial.RecordExit(time.Unix(100, 0), &exitCode, nil)
	require.NoError(t, err)

	exitCode = 0
	require.Equal(t, ptr.To(42), state.ExitCode)
}

func TestContainerState_RecordExit_CopiesSignal(t *testing.T) {
	initial := ContainerState{Status: StatusStopping}
	signal := 15
	state, err := initial.RecordExit(time.Unix(100, 0), nil, &signal)
	require.NoError(t, err)

	signal = 9
	require.Equal(t, ptr.To(15), state.Signal)
}

func TestContainerState_Fail(t *testing.T) {
	lastError := &StoredError{
		Stage:   string(StatusStarting),
		Kind:    "field",
		Message: "rootfs is required",
	}

	cleanupError := &StoredError{Stage: "cleanup", Kind: "busy", Message: "cgroup still in use"}

	testCases := []containerStateTestCase{
		{
			name: "nil cleanup error clears previous diagnostic",
			from: ContainerState{Status: StatusStarting, CleanupError: cleanupError},
			to:   ContainerState{Status: StatusFailed, LastError: lastError, UpdatedAt: time.Unix(100, 0)},
		},
		{
			name: "successful state fail - from state 'starting' and cleanup error is nil",
			from: ContainerState{Status: StatusStarting},
			to:   ContainerState{Status: StatusFailed, LastError: lastError, UpdatedAt: time.Now()},
		},
		{
			name: "successful state fail - from state 'starting' and cleanup error not nil",
			from: ContainerState{Status: StatusStarting},
			to:   ContainerState{Status: StatusFailed, LastError: lastError, CleanupError: cleanupError, UpdatedAt: time.Now()},
		},
		{
			name: "successful state fail - from state 'running' and cleanup error is nil",
			from: ContainerState{Status: StatusRunning},
			to:   ContainerState{Status: StatusFailed, LastError: lastError, UpdatedAt: time.Now()},
		},
		{
			name: "successful state fail - from state 'running' and cleanup error not nil",
			from: ContainerState{Status: StatusRunning},
			to:   ContainerState{Status: StatusFailed, LastError: lastError, CleanupError: cleanupError, UpdatedAt: time.Now()},
		},
		{
			name: "successful state fail - from state 'stopping' and cleanup error is nil",
			from: ContainerState{Status: StatusStopping, StopReason: "requested", ExitCode: ptr.To(42)},
			to:   ContainerState{Status: StatusFailed, StopReason: "requested", ExitCode: ptr.To(42), LastError: lastError, UpdatedAt: time.Now()},
		},
		{
			name: "failure during cleanup preserves signal and stop reason",
			from: ContainerState{Status: StatusStopping, StopReason: "requested", Signal: ptr.To(15)},
			to:   ContainerState{Status: StatusFailed, StopReason: "requested", Signal: ptr.To(15), LastError: lastError, CleanupError: cleanupError, UpdatedAt: time.Now()},
		},
		{
			name:        "invalid state fail - from state 'created' and cleanup error is nil",
			from:        ContainerState{Status: StatusCreated},
			to:          ContainerState{Status: StatusFailed, LastError: lastError},
			expectedErr: buildAssertTransitionErrorFunc(StatusCreated, StatusFailed),
		},
		{
			name:        "invalid state fail - from state 'stopped' and cleanup error is nil",
			from:        ContainerState{Status: StatusStopped},
			to:          ContainerState{Status: StatusFailed, LastError: lastError},
			expectedErr: buildAssertTransitionErrorFunc(StatusStopped, StatusFailed),
		},
		{
			name:        "invalid state fail - from state 'failed' and cleanup error is nil",
			from:        ContainerState{Status: StatusFailed, LastError: &StoredError{Message: "original"}, CleanupError: cleanupError, UpdatedAt: time.Unix(100, 0)},
			to:          ContainerState{Status: StatusFailed, LastError: lastError},
			expectedErr: buildAssertTransitionErrorFunc(StatusFailed, StatusFailed),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			state, err := tc.from.Fail(tc.to.UpdatedAt, *tc.to.LastError, tc.to.CleanupError)
			if tc.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tc.to, state)
			} else {
				require.Error(t, err)
				tc.expectedErr(t, err)
				require.Equal(t, tc.from, state)
			}
		})
	}
}

func TestContainerState_Fail_CopiesCleanupError(t *testing.T) {
	initial := ContainerState{Status: StatusStarting}
	cause := StoredError{Stage: "rootfs", Message: "mount failed"}
	cleanup := StoredError{Stage: "cleanup", Kind: "busy", Message: "cgroup still in use"}
	want := cleanup
	state, err := initial.Fail(time.Unix(100, 0), cause, &cleanup)
	require.NoError(t, err)

	cleanup.Message = "changed"
	require.Equal(t, &want, state.CleanupError)
}

func TestContainerState_ValidateCreatedState(t *testing.T) {
	state := validContainerState()

	require.NoError(t, state.Validate())
}

func TestContainerState_ValidateStoppedStateWithExitCode(t *testing.T) {
	state := validContainerState()
	state.Status = StatusStopped
	state.ExitCode = ptr.To(0)

	require.NoError(t, state.Validate())
}

func TestContainerState_ValidateFailedStateWithDiagnostics(t *testing.T) {
	state := validContainerState()
	state.Status = StatusFailed
	state.LastError = &StoredError{Message: "start failed"}

	require.NoError(t, state.Validate())
}

func TestContainerState_ValidateRejectsUnknownStatus(t *testing.T) {
	state := validContainerState()
	state.Status = "unknown"

	err := state.Validate()

	require.ErrorIs(t, err, domainErrors.ErrInvalidStatus)
}

func TestContainerState_ValidateRejectsMissingUpdateTime(t *testing.T) {
	state := validContainerState()
	state.UpdatedAt = time.Time{}

	err := state.Validate()

	require.ErrorIs(t, err, domainErrors.ErrUpdateTimeRequired)
}

func TestContainerState_ValidateRejectsExitCodeAndSignal(t *testing.T) {
	state := validContainerState()
	state.Status = StatusStopped
	state.ExitCode = ptr.To(0)
	state.Signal = ptr.To(15)

	err := state.Validate()

	require.ErrorIs(t, err, domainErrors.ErrExitCodeAndSignalMutuallyExclusive)
}

func TestContainerState_ValidateRejectsStoppedStateWithoutResult(t *testing.T) {
	state := validContainerState()
	state.Status = StatusStopped

	err := state.Validate()

	require.ErrorIs(t, err, domainErrors.ErrExitCodeOrSignalRequired)
}

func TestContainerState_ValidateRejectsFailedStateWithoutDiagnostics(t *testing.T) {
	state := validContainerState()
	state.Status = StatusFailed

	err := state.Validate()

	require.ErrorIs(t, err, domainErrors.ErrFailureDiagnosticsRequired)
}

func validContainerState() ContainerState {
	return ContainerState{
		Status:    StatusCreated,
		UpdatedAt: time.Unix(100, 0),
	}
}

func buildAssertTransitionErrorFunc(from Status, to Status) func(t *testing.T, err error) {
	return func(t *testing.T, err error) {
		t.Helper()
		var transitionError *domainErrors.InvalidTransitionError
		require.ErrorAs(t, err, &transitionError)
		require.Equal(t, from, Status(transitionError.FromStatus))
		require.Equal(t, to, Status(transitionError.ToStatus))
	}
}

type containerStateTestCase struct {
	name        string
	from        ContainerState
	to          ContainerState
	expectedErr func(t *testing.T, err error)
}
