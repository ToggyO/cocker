package config

// CLIOverrides holds explicitly supplied configuration values from the CLI.
// Nil pointers and slices leave the corresponding JSON values in place.
type CLIOverrides struct {
	RootFS     *string
	Command    []string
	Hostname   *string
	WorkingDir *string
	Env        []EnvOverride
	Resources  ResourceOverrides
}

// EnvOverride holds one CLI environment variable as a name and value.
// Value may be empty.
type EnvOverride struct {
	Name  string
	Value string
}

// ResourceOverrides holds CLI resource limits in their original string form.
// A nil field leaves the corresponding JSON limit in place.
type ResourceOverrides struct {
	Memory *string
	CPUs   *string
	Pids   *string
}
