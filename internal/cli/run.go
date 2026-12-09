package cli

import (
	"context"
	"fmt"
	"os"
	"syscall"

	"github.com/ToggyO/cocker/internal/config"
	"github.com/ToggyO/cocker/internal/runtime/process"
)

const (
	// CmdRun is the name of the command that starts a process.
	CmdRun = "run"

	ArgConfig   = "config"
	ArgRootFs   = "rootfs"
	ArgHostname = "hostname"
	ArgWorkDir  = "workdir"
	ArgMemory   = "memory"
	ArgCPUS     = "cpus"
	ArgPids     = "pids"
	ArgEnv      = "env"

	// UnixExitCodeConventionMagicValue is the base value used for signal-based exit codes.
	UnixExitCodeConventionMagicValue = 128
	// SigIntExitCode is the exit code returned when execution is canceled.
	SigIntExitCode = UnixExitCodeConventionMagicValue + int(syscall.SIGINT)
)

// Run parses CLI arguments, executes the requested command, and returns its exit code.
func Run(args []string, runner process.Runner) int {
	if len(args) == 0 {
		printUsage()
		return 1
	}

	if args[0] != CmdRun {
		printError(fmt.Sprintf("cocker: unknown command %v", args[0]))
		return 1
	}

	runArgs, err := ParseRunArgs(args[1:])
	if err != nil {
		printError(fmt.Sprintf("cocker: parse run args error: %v", err))
		return 1
	}

	var input config.Input
	if runArgs.ConfigPath != nil {
		input, err = readJSONConfig(*runArgs.ConfigPath)
		if err != nil {
			printError(fmt.Sprintf("cocker: %v", err))
			return 1
		}
	}

	input, err = config.MergeJSONAndCLI(input, runArgs.Overrides)
	if err != nil {
		printError(fmt.Sprintf("cocker: merge configuration error: %v", err))
		return 1
	}

	spec, err := config.Normalize(input)
	if err != nil {
		printError(fmt.Sprintf("cocker: normalize configuration error: %v", err))
		return 1
	}

	err = spec.Validate()
	if err != nil {
		printError(fmt.Sprintf("cocker: %v", err))
		return 1
	}

	ctx := context.Background() //Заглушка
	request := process.Request{
		Command: spec.Command[0],
		Args:    spec.Command[1:],

		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}

	return handleRunCmd(ctx, request, runner)
}

func readJSONConfig(configPath string) (config.Input, error) {
	file, err := os.Open(configPath)
	if err != nil {
		return config.Input{}, err
	}
	defer func() {
		_ = file.Close()
	}()

	input, err := config.DecodeJSON(file)
	if err != nil {
		return config.Input{}, fmt.Errorf("read config %v: %w", configPath, err)
	}

	return input, nil
}

func handleRunCmd(ctx context.Context, request process.Request, runner process.Runner) int {
	result, err := runner.Run(ctx, request)
	if err != nil {
		printError(fmt.Sprintf("cocker: %v", err))
		return 1
	}

	if result.ExitCode != nil {
		return *result.ExitCode
	}

	if result.Canceled {
		return SigIntExitCode
	}

	if result.Signal != nil {
		return UnixExitCodeConventionMagicValue + *result.Signal
	}

	return 1
}

func printUsage() {
	_, _ = fmt.Fprintln(os.Stderr, "usage: cocker run --rootfs <path> [options] [--] <command> [args...]")
	_, _ = fmt.Fprintln(os.Stderr, "       cocker run --config <file> [--rootfs <path>] [options] [-- <command> [args...]]")
}

func printError(message string) {
	_, _ = fmt.Fprintln(os.Stderr, message)
}
