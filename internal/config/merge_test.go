package config

import (
	"testing"

	configErrors "github.com/ToggyO/cocker/internal/config/errors"
	"github.com/ToggyO/cocker/internal/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergeJSONAndCLI_NoOverrides(t *testing.T) {
	actual, err := MergeJSONAndCLI(expectedValidInput, CLIOverrides{})
	require.NoError(t, err)
	require.Equal(t, expectedValidInput, actual)
}

func TestMergeJSONAndCLI_OverridesPriority(t *testing.T) {
	overrides := CLIOverrides{
		RootFS:     ptr.To("/super_root"),
		Command:    []string{"/bin/sleep", "3600"},
		Hostname:   ptr.To("super_host"),
		WorkingDir: ptr.To("/ultra_working_dir"),
		Env:        []EnvOverride{{Name: "TEST_ENV", Value: "test"}},
		Resources: ResourceOverrides{
			Memory: ptr.To("256B"),
			CPUs:   ptr.To("750m"),
			Pids:   ptr.To("32"),
		},
	}

	actual, err := MergeJSONAndCLI(expectedValidInput, overrides)
	require.NoError(t, err)
	require.Equal(t, Input{
		RootFS:     ptr.To("/super_root"),
		Command:    []string{"/bin/sleep", "3600"},
		Hostname:   ptr.To("super_host"),
		WorkingDir: ptr.To("/ultra_working_dir"),
		Env:        []envVar{{Name: "TEST_ENV", Value: "test"}},
		Resources: ptr.To(resourcesInput{
			Memory: ptr.To("256B"),
			CPUs:   ptr.To("750m"),
			Pids:   ptr.To(uint64(32)),
		}),
	}, actual)
}

func TestMergeJSONAndCLI_InvalidOverriddenResources(t *testing.T) {
	input := Input{Resources: &resourcesInput{CPUs: ptr.To("500m")}}
	overrides := CLIOverrides{
		Resources: ResourceOverrides{
			Memory: ptr.To("128MiB"),
			Pids:   ptr.To("3f2"),
		},
	}

	_, err := MergeJSONAndCLI(input, overrides)

	var fieldError *configErrors.FieldError
	require.ErrorAs(t, err, &fieldError)

	assert.Equal(t, "resources.pids", fieldError.Field)
	assert.Equal(t, &resourcesInput{CPUs: ptr.To("500m")}, input.Resources)
}

func TestMergeJSONAndCLI_PartialResourceOverride(t *testing.T) {
	input := Input{Resources: &resourcesInput{CPUs: ptr.To("500m")}}
	overrides := CLIOverrides{Resources: ResourceOverrides{Memory: ptr.To("128MiB")}}

	actual, err := MergeJSONAndCLI(input, overrides)
	require.NoError(t, err)
	assert.Equal(t, &resourcesInput{
		Memory: ptr.To("128MiB"),
		CPUs:   ptr.To("500m"),
	}, actual.Resources)
	assert.Equal(t, &resourcesInput{CPUs: ptr.To("500m")}, input.Resources)
}

func TestMergeJSONAndCLI_ResourceOverrideWithoutJSONResources(t *testing.T) {
	overrides := CLIOverrides{Resources: ResourceOverrides{Memory: ptr.To("128MiB")}}

	actual, err := MergeJSONAndCLI(Input{}, overrides)
	require.NoError(t, err)
	assert.Equal(t, &resourcesInput{Memory: ptr.To("128MiB")}, actual.Resources)
}

func TestMergeJSONAndCLI_ExplicitEmptyRootFS(t *testing.T) {
	input := Input{RootFS: ptr.To("./rootfs")}

	actual, err := MergeJSONAndCLI(input, CLIOverrides{RootFS: ptr.To("")})
	require.NoError(t, err)
	assert.Equal(t, ptr.To(""), actual.RootFS)
}
