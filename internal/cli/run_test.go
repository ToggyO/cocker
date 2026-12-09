package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/ToggyO/cocker/internal/ptr"
	"github.com/ToggyO/cocker/internal/runtime/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRunner struct {
	wasCalled      bool
	expectedResult *process.Result
	expectedErr    error

	request process.Request // сознательно копирую request, чтобы не мутировать оригинальный объект
}

func (r *fakeRunner) Run(_ context.Context, request process.Request) (process.Result, error) {
	r.wasCalled = true
	r.request = request

	var result process.Result
	if r.expectedResult != nil {
		result = *r.expectedResult
	} else {
		result = process.Result{}
	}

	var err error
	if r.expectedErr != nil {
		err = r.expectedErr
	}

	return result, err
}

func TestRun_NoArguments(t *testing.T) {
	runner := &fakeRunner{}
	exitCode := Run([]string{}, runner)

	assertExitCode1Cases(t, exitCode, runner)
}

func TestRun_UnknownCommand(t *testing.T) {
	runner := &fakeRunner{}

	exitCode := Run([]string{"unknown"}, runner)

	assertExitCode1Cases(t, exitCode, runner)
}

func TestRun_MissingCommand(t *testing.T) {
	runner := &fakeRunner{}

	exitCode := Run([]string{"run", "--rootfs", "./rootfs"}, runner)

	assertExitCode1Cases(t, exitCode, runner)
}

func TestRun_ValidCommand(t *testing.T) {
	expectedExitCode := 0
	expectedCmd := "echo"
	expectedArgs := []string{"hello", "world"}
	runAndAssertCommand(t, expectedExitCode, expectedCmd, expectedArgs)
}

func TestRun_NonZeroExitCode(t *testing.T) {
	expectedExitCode := 42
	expectedCmd := "echo"
	expectedArgs := []string{"hello", "world"}
	runAndAssertCommand(t, expectedExitCode, expectedCmd, expectedArgs)
}

func TestRun_SignalTermination(t *testing.T) {
	runner := &fakeRunner{
		expectedResult: &process.Result{
			Signal: ptr.To(int(syscall.SIGTERM)),
		},
	}

	exitCode := Run([]string{"run", "--rootfs", "./rootfs", "any-command", "arg"}, runner)

	expectedExitCodeFromRunFunc := UnixExitCodeConventionMagicValue + int(syscall.SIGTERM)
	if exitCode != expectedExitCodeFromRunFunc {
		t.Errorf("Run() returned unexpected exit code: %d. Expected %d",
			exitCode, expectedExitCodeFromRunFunc)
	}

	if !runner.wasCalled {
		t.Fatal("runner was not called")
	}

	if *runner.expectedResult.Signal != int(syscall.SIGTERM) {
		t.Fatalf("Run() returned unexpected signal %d. Expected %d", *runner.expectedResult.Signal, syscall.SIGTERM)
	}
}

func TestRun_RunnerError(t *testing.T) {
	expectedErr := errors.New("runner failure")
	runner := &fakeRunner{
		expectedErr: expectedErr,
	}

	exitCode := Run([]string{"run", "--rootfs", "./rootfs", "echo", "hello", "world"}, runner)

	expectedExitCode := 1
	if exitCode != expectedExitCode {
		t.Errorf("Run() returned unexpected exit code: %d. Expected %d",
			exitCode, expectedExitCode)
	}

	if !runner.wasCalled {
		t.Fatal("runner was not called")
	}
}

func TestRun_Canceled(t *testing.T) {
	runner := &fakeRunner{
		expectedResult: &process.Result{
			Canceled: true,
		},
	}

	exitCode := Run([]string{"run", "--rootfs", "./rootfs", "echo", "hello", "world"}, runner)

	if exitCode != SigIntExitCode {
		t.Errorf("Run() returned unexpected exit code: %d. Expected %d", exitCode, SigIntExitCode)
	}

	if !runner.wasCalled {
		t.Fatal("runner was not called")
	}
}

func TestRun_CanceledTakesPrecedenceOverSignal(t *testing.T) {
	runner := &fakeRunner{
		expectedResult: &process.Result{
			Signal:   ptr.To(int(syscall.SIGTERM)),
			Canceled: true,
		},
	}

	exitCode := Run([]string{"run", "--rootfs", "./rootfs", "any-command"}, runner)

	if exitCode != SigIntExitCode {
		t.Errorf("Run() returned unexpected exit code: %d. Expected %d", exitCode, SigIntExitCode)
	}

	if !runner.wasCalled {
		t.Fatal("runner was not called")
	}
}

func TestRun_ValidCLIConfigCallsRunner(t *testing.T) {
	runner := &fakeRunner{
		expectedResult: &process.Result{
			ExitCode: ptr.To(0),
		},
	}

	cliArgs := []string{
		"run",
		"--rootfs", "./rootfs",
		"--hostname", "localhost",
		"--workdir", "/working_dir",
		"--env", "APP_ENV=val1",
		"--env", "SOME_ENV=val2",
		"--memory", "256MiB",
		"--cpus", "500m",
		"--pids", "64",
		"--",
		"/bin/sh", "-c", "echo hi",
	}
	exitCode := Run(cliArgs, runner)

	assert.Equal(t, 0, exitCode)
	require.True(t, runner.wasCalled)
	assertCmdAndArgs(t, runner, "/bin/sh", []string{"-c", "echo hi"})
	assert.Same(t, os.Stdin, runner.request.Stdin)
	assert.Same(t, os.Stdout, runner.request.Stdout)
	assert.Same(t, os.Stderr, runner.request.Stderr)
}

func TestRun_ValidJSONConfigCallsRunner(t *testing.T) {
	configPath := writeRunConfig(t, `{"rootfs":"./rootfs","command":["/bin/sh","-c","echo hi"]}`)
	runner := &fakeRunner{
		expectedResult: &process.Result{
			ExitCode: ptr.To(0),
		},
	}

	exitCode := Run([]string{"run", "--config", configPath}, runner)

	assert.Equal(t, 0, exitCode)
	require.True(t, runner.wasCalled)
	assertCmdAndArgs(t, runner, "/bin/sh", []string{"-c", "echo hi"})
}

func TestRun_CLIOverridesJSONConfig(t *testing.T) {
	configPath := writeRunConfig(t, `{"rootfs":"./rootfs","command":["old","old-arg"],"resources":{"memory":"invalid","pids":64}}`)
	runner := &fakeRunner{expectedResult: &process.Result{ExitCode: ptr.To(0)}}

	exitCode := Run([]string{"run", "--config", configPath, "--memory", "256MiB", "--", "echo", "--literal"}, runner)

	assert.Equal(t, 0, exitCode)
	require.True(t, runner.wasCalled)
	assertCmdAndArgs(t, runner, "echo", []string{"--literal"})
}

func TestRun_InvalidConfigDoesNotCallRunner(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "unknown flag", args: []string{"--unknown", "--rootfs", "./rootfs", "echo"}},
		{name: "missing rootfs", args: []string{"echo"}},
		{name: "empty executable in JSON", args: []string{
			"--config", writeRunConfig(t, `{"rootfs":"./rootfs","command":[""]}`),
		}},
		{name: "empty rootfs override", args: []string{
			"--config", writeRunConfig(t, `{"rootfs":"./rootfs","command":["echo"]}`), "--rootfs=",
		}},
		{name: "invalid memory during normalization", args: []string{"--rootfs", "./rootfs", "--memory", "invalid", "echo"}},
		{name: "invalid pids during merge", args: []string{"--rootfs", "./rootfs", "--pids", "invalid", "echo"}},
		{name: "zero JSON pids during validation", args: []string{
			"--config", writeRunConfig(t, `{"rootfs":"./rootfs","command":["echo"],"resources":{"pids":0}}`),
		}},
		{name: "missing JSON file", args: []string{
			"--config", filepath.Join(t.TempDir(), "missing.json"), "--rootfs", "./rootfs", "echo",
		}},
		{name: "invalid JSON despite valid CLI", args: []string{
			"--config", writeRunConfig(t, `{"rootfs":`), "--rootfs", "./rootfs", "echo",
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &fakeRunner{}
			exitCode := Run(append([]string{"run"}, tt.args...), runner)
			assertExitCode1Cases(t, exitCode, runner)
		})
	}
}

func writeRunConfig(t *testing.T, contents string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0600))
	return path
}

func assertExitCode1Cases(t *testing.T, exitCode int, runner *fakeRunner) {
	t.Helper()

	expectedExitCode := 1
	if exitCode != expectedExitCode {
		t.Fatalf("Run() returned exit code %d. Expected %d", exitCode, expectedExitCode)
	}

	if runner.wasCalled {
		t.Fatal("runner was called, want it not to be called")
	}
}

func assertCmdAndArgs(t *testing.T, runner *fakeRunner, expectedCmd string, expectedArgs []string) {
	t.Helper()

	if runner.request.Command != expectedCmd {
		t.Fatalf("Run() returned wrong command. Expected %s, got %s", expectedCmd, runner.request.Command)
	}

	if !slices.Equal(runner.request.Args, expectedArgs) {
		t.Fatalf("Run() returned args %v. Expected %v", runner.request.Args, expectedArgs)
	}
}

func runAndAssertCommand(
	t *testing.T,
	expectedExitCode int,
	expectedCmd string,
	expectedArgs []string) {
	t.Helper()

	runner := &fakeRunner{
		expectedResult: &process.Result{
			ExitCode: ptr.To(expectedExitCode),
		},
	}

	exitCode := Run(append([]string{CmdRun, "--rootfs", "./rootfs", expectedCmd}, expectedArgs...), runner)

	if !runner.wasCalled {
		t.Fatal("runner was not called")
	}

	if exitCode != expectedExitCode {
		t.Fatalf("Run() returned exit code %d. Expected %d", exitCode, expectedExitCode)
	}

	assertCmdAndArgs(t, runner, expectedCmd, expectedArgs)
}
