package cli

import (
	"testing"

	"github.com/ToggyO/cocker/internal/config"
	"github.com/ToggyO/cocker/internal/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseRunArgs_SuccessfullyFulfilled(t *testing.T) {
	expected := RunArgs{
		ConfigPath: ptr.To("./config"),
		Overrides: config.CLIOverrides{
			RootFS:     ptr.To("./rootfs"),
			Command:    []string{"/bin/sh", "-c", "'echo hi'"},
			Hostname:   ptr.To("localhost"),
			WorkingDir: ptr.To("."),
			Env: []config.EnvOverride{
				{Name: "APP_ENV", Value: "val1"},
				{Name: "SOME_ENV", Value: "val2"},
			},
			Resources: config.ResourceOverrides{
				Memory: ptr.To("256MiB"),
				CPUs:   ptr.To("500m"),
				Pids:   ptr.To("64"),
			},
		},
	}

	input := []string{
		"--config", "./config",
		"--rootfs", "./rootfs",
		"--hostname", "localhost",
		"--workdir", ".",
		"--env", "APP_ENV=val1",
		"--env", "SOME_ENV=val2",
		"--memory", "256MiB",
		"--cpus", "500m",
		"--pids", "64",
		"--",
		"/bin/sh", "-c", "'echo hi'",
	}
	actual, err := ParseRunArgs(input)
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestParseRunArgs_ValidDefaultValues(t *testing.T) {
	expected := RunArgs{
		ConfigPath: nil,
		Overrides: config.CLIOverrides{
			RootFS:     nil,
			Command:    nil,
			Hostname:   nil,
			WorkingDir: nil,
			Env:        nil,
			Resources: config.ResourceOverrides{
				Memory: nil,
				CPUs:   nil,
				Pids:   nil,
			},
		},
	}

	actual, err := ParseRunArgs([]string{})
	require.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func TestParseRunArgs_EnvironmentVariablesOrder(t *testing.T) {
	expected := RunArgs{
		Overrides: config.CLIOverrides{
			Command: []string{"/bin/sh"},
			Env: []config.EnvOverride{
				{Name: "A", Value: "1"},
				{Name: "B", Value: "2"},
				{Name: "APP_ENV", Value: ""},
			},
		},
	}

	input := []string{"--env", "A=1", "--env", "B=2", "--env", "APP_ENV=", "/bin/sh"}
	actual, err := ParseRunArgs(input)
	require.NoError(t, err)

	assert.Equal(t, expected, actual)
}

func TestParseRunArgs_MissingCommand(t *testing.T) {
	input := []string{"--config", "./config"}
	actual, err := ParseRunArgs(input)
	require.NoError(t, err)
	require.Nil(t, actual.Overrides.Command)
}

func TestParseRunArgs_ExplicitEmptyRootFS(t *testing.T) {
	actual, err := ParseRunArgs([]string{"--rootfs="})
	require.NoError(t, err)
	require.NotNil(t, actual.Overrides.RootFS)
	assert.Empty(t, *actual.Overrides.RootFS)
}

func TestParseRunArgs_InvalidCases(t *testing.T) {
	testCases := []struct {
		name  string
		input []string
	}{
		{
			name:  "unknown options",
			input: []string{"--workdir", ".", "--unknown_opt", "unknown_value"},
		},
		{
			name:  "missing rootfs value",
			input: []string{"--rootfs"},
		},
		{
			name:  "environment variables '='",
			input: []string{"--env", "APP_ENV"},
		},
		{
			name:  "invalid environment variable declaration",
			input: []string{"--env", "=dev"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseRunArgs(tc.input)
			require.ErrorIs(t, err, ErrInvalidRunArgs)
		})
	}
}
