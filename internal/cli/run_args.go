package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/ToggyO/cocker/internal/config"
	"github.com/ToggyO/cocker/internal/ptr"
)

const equalsSign = "="

var ErrInvalidRunArgs = errors.New("invalid run arguments")

// RunArgs holds the optional JSON configuration path and explicit CLI overrides.
type RunArgs struct {
	ConfigPath *string
	Overrides  config.CLIOverrides
}

// ParseRunArgs parses the arguments following the run subcommand.
// Option parsing ends at the first positional argument or at a standalone --.
// The remaining arguments form the command override. If none remain, the
// command override is nil and the command can come from the JSON configuration.
func ParseRunArgs(args []string) (RunArgs, error) {
	fs := flag.NewFlagSet(CmdRun, flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var result RunArgs
	set(fs, ArgConfig, "Path to the JSON configuration file", &result.ConfigPath)
	set(fs, ArgRootFs, "Path to the container root filesystem", &result.Overrides.RootFS)
	set(fs, ArgHostname, "Container hostname", &result.Overrides.Hostname)
	set(fs, ArgWorkDir, "Working directory inside the container", &result.Overrides.WorkingDir)
	set(fs, ArgMemory, "Memory limit in bytes or with KiB, MiB, or GiB suffix", &result.Overrides.Resources.Memory)
	set(fs, ArgCPUS, "CPU limit in millicores (for example, 500m)", &result.Overrides.Resources.CPUs)
	set(fs, ArgPids, "Maximum number of processes", &result.Overrides.Resources.Pids)
	fs.Func(ArgEnv, "Environment variable as NAME=VALUE (repeatable)", envSetter(&result.Overrides.Env))

	if err := fs.Parse(args); err != nil {
		return RunArgs{}, fmt.Errorf("%w: %w", ErrInvalidRunArgs, err)
	}

	command := fs.Args()
	if len(command) > 0 {
		result.Overrides.Command = command
	}

	return result, nil
}

func set(fs *flag.FlagSet, name, usage string, dst **string) {
	fs.Func(name, usage, func(raw string) error {
		*dst = ptr.To(raw)
		return nil
	})
}

func envSetter(env *[]config.EnvOverride) func(raw string) error {
	return func(raw string) error {
		key, value, found := strings.Cut(raw, equalsSign)
		if !found || key == "" {
			return fmt.Errorf("invalid environment variable %s: %s", key, value)
		}

		*env = append(*env, config.EnvOverride{
			Name:  key,
			Value: value,
		})

		return nil
	}
}
