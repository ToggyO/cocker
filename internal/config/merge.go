package config

import (
	"slices"

	configErrors "github.com/ToggyO/cocker/internal/config/errors"
	"github.com/ToggyO/cocker/internal/ptr"
)

// MergeJSONAndCLI applies explicit CLI overrides to JSON input before normalization.
// Command and environment overrides replace their lists, while resource limits
// are merged individually. The function leaves both inputs unchanged, but
// the result may share data with them. An invalid CLI PIDs limit returns an error.
func MergeJSONAndCLI(input Input, overrides CLIOverrides) (Input, error) {
	input.RootFS = mergeString(input.RootFS, overrides.RootFS)
	input.Hostname = mergeString(input.Hostname, overrides.Hostname)
	input.WorkingDir = mergeString(input.WorkingDir, overrides.WorkingDir)
	mergeCommand(&input, &overrides)
	mergeEnvs(&input, &overrides)

	resources, err := mergeResources(input.Resources, overrides.Resources)
	if err != nil {
		return Input{}, err
	}
	input.Resources = resources
	return input, nil
}

func mergeString(input, override *string) *string {
	if override == nil {
		return input
	}

	return override
}

func mergeCommand(input *Input, overrides *CLIOverrides) {
	if overrides.Command != nil {
		input.Command = slices.Clone(overrides.Command)
	}
}

func mergeEnvs(input *Input, overrides *CLIOverrides) {
	if overrides.Env != nil {
		vars := make([]envVar, 0, len(overrides.Env))
		for _, env := range overrides.Env {
			vars = append(vars, envVar{Name: env.Name, Value: env.Value})
		}
		input.Env = vars
	}
}

func mergeResources(input *resourcesInput, overrides ResourceOverrides) (*resourcesInput, error) {
	if overrides.Memory == nil && overrides.CPUs == nil && overrides.Pids == nil {
		return input, nil
	}

	resources := resourcesInput{}
	if input != nil {
		resources = *input
	}

	if overrides.Memory != nil {
		resources.Memory = ptr.To(*overrides.Memory)
	}

	if overrides.CPUs != nil {
		resources.CPUs = ptr.To(*overrides.CPUs)
	}

	if overrides.Pids != nil {
		pids, err := ParsePidsLimit(*overrides.Pids)
		if err != nil {
			return nil, configErrors.NewFieldError("resources.pids", err)
		}
		resources.Pids = ptr.To(pids)
	}

	return &resources, nil
}
