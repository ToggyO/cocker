package domain

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

var lifecycleStatuses = []Status{
	StatusCreated, StatusStarting, StatusRunning,
	StatusStopping, StatusStopped, StatusFailed,
}

func TestStatus_CanTransitionTo(t *testing.T) {
	// Expected transitions from docs/specs/container-lifecycle/states.md.
	expected := map[Status][]Status{
		StatusCreated:  {StatusStarting},
		StatusStarting: {StatusRunning, StatusFailed},
		StatusRunning:  {StatusStopping, StatusStopped, StatusFailed},
		StatusStopping: {StatusStopped, StatusFailed},
		StatusStopped:  {},
		StatusFailed:   {},
	}

	for _, from := range lifecycleStatuses {
		for _, to := range lifecycleStatuses {
			t.Run(fmt.Sprintf("%s -> %s", from, to), func(t *testing.T) {
				want := slices.Contains(expected[from], to)
				require.Equal(t, want, from.CanTransitionTo(to))
			})
		}
	}
}

func TestStatus_CanTransitionTo_UnknownStatus(t *testing.T) {
	const unknown Status = "unknown"
	for _, status := range lifecycleStatuses {
		require.False(t, unknown.CanTransitionTo(status), "unknown -> %s", status)
		require.False(t, status.CanTransitionTo(unknown), "%s -> unknown", status)
	}
	require.False(t, unknown.CanTransitionTo(unknown))
}

func TestStatus_IsValid_AllowedStatuses(t *testing.T) {
	for _, status := range lifecycleStatuses {
		require.True(t, status.IsValid(), "status %q", status)
	}
}

func TestStatus_IsValid_UnknownStatus(t *testing.T) {
	require.False(t, Status("unknown").IsValid())
}
