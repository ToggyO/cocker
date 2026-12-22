package file_storage

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ToggyO/cocker/internal/domain"
	"github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

func TestRepositoryRecordSchema(t *testing.T) {
	r := prepareRepository(t)
	record := prepareRecord(t, nil)
	created := time.Date(2026, 12, 22, 10, 0, 0, 123456789, time.UTC)
	started, finished := created.Add(time.Second), created.Add(2*time.Second)
	m := &record.Metadata
	m.CreatedAt, m.StartedAt, m.FinishedAt = created, &started, &finished
	m.Spec.Env = domain.EnvVars{{Name: "A", Value: "1"}, {Name: "B", Value: "2"}}
	memory, pids := uint64(4096), uint64(32)
	m.Spec.Resources = domain.ResourceSpec{MemoryBytes: &memory, PidsLimit: &pids, CPUQuota: &domain.CPUQuota{Quota: 50000, Period: 100000}}
	m.Spec.IO.AttachStdin = false
	m.Spec.Namespaces.Network = false
	exit := 0
	record.State = domain.ContainerState{Status: domain.StatusStopped, ExitCode: &exit, StopReason: "requested", UpdatedAt: finished}
	createValidRecord(t, r, &record)
	data, err := os.ReadFile(filepath.Join(r.containersDir, m.ID.String(), "record.json"))
	require.NoError(t, err)
	require.JSONEq(t, `{
 "schema_version":2,
 "metadata":{
 "id":"container-20261222-a2b3c5d1","host_pid":1337,"cgroup_path":"/cgroup","state_dir":"/stateDir",
 "stdout_log_path":"/stdoutLog","stderr_log_path":"/stderrLog",
 "created_at":"2026-12-22T10:00:00.123456789Z","started_at":"2026-12-22T10:00:01.123456789Z",
 "finished_at":"2026-12-22T10:00:02.123456789Z",
 "spec":{"rootfs":"/rootfs","command":["/bin/sh","-c","exit 0"],"hostname":"demo","working_dir":"/work",
 "env":[{"name":"A","value":"1"},{"name":"B","value":"2"}],
 "resources":{"memory_bytes":4096,"pids_limit":32,"cpu_quota":{"quota":50000,"period":100000}},
 "namespaces":{"pid":true,"mount":true,"uts":true,"ipc":true,"network":false,"user":false},
 "io":{"attach_stdin":false,"attach_stdout":true,"attach_stderr":true}}},
 "state":{"status":"stopped","exit_code":0,"signal":null,"stop_reason":"requested",
 "last_error":null,"cleanup_error":null,"updated_at":"2026-12-22T10:00:02.123456789Z"}
 }`, string(data))
}

func TestRepositoryFailureDiagnostics(t *testing.T) {
	record := prepareRecord(t, nil)
	record.Metadata.Spec.Env = domain.EnvVars{}
	record.State.Status = domain.StatusFailed
	record.State.LastError = &domain.StoredError{Stage: "start", Kind: "exec", Message: "missing"}
	record.State.CleanupError = &domain.StoredError{Stage: "cleanup", Kind: "mount", Message: "busy"}
	createValidRecord(t, prepareRepository(t), &record)
}

func TestRepositoryGetInvalidRecord(t *testing.T) {
	r := prepareRepository(t)
	record := prepareRecord(t, nil)
	id := record.Metadata.ID
	_, err := r.Get(t.Context(), id)
	require.ErrorIs(t, err, domainErrors.ErrNotFound)
	createValidRecord(t, r, &record)
	path := filepath.Join(r.containersDir, id.String(), recordFileName)
	invalid := func(change func(*recordEnvelope)) string {
		e := envelopeFromDomain(record)
		change(&e)
		data, err := json.Marshal(e)
		require.NoError(t, err)
		return string(data)
	}
	for _, tc := range []struct {
		name, data string
		want       error
	}{
		{"syntax", "{", domainErrors.ErrCorruptRecord},
		{"missing version", "{}", domainErrors.ErrCorruptRecord},
		{"legacy", `{"schema_version":1,"metadata":{"HostPID":42}}`, domainErrors.ErrUnknownSchema},
		{"future", `{"schema_version":99,"metadata":false}`, domainErrors.ErrUnknownSchema},
		{"incomplete", `{"schema_version":2}`, domainErrors.ErrCorruptRecord},
		{"wrong ID", invalid(func(e *recordEnvelope) { e.Metadata.ID = "other" }), domainErrors.ErrCorruptRecord},
		{"invalid spec", invalid(func(e *recordEnvelope) { e.Metadata.Spec.Command = nil }), domainErrors.ErrCorruptRecord},
		{"invalid status", invalid(func(e *recordEnvelope) { e.State.Status = "bad" }), domainErrors.ErrCorruptRecord},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(path, []byte(tc.data), AllowedFileMode))
			got, err := r.Get(t.Context(), id)
			require.ErrorIs(t, err, tc.want)
			require.Zero(t, got)
		})
	}
}

func TestFileStorageRepository_Create_SecondCallOnSameContainerIDReturnsError(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t, nil)

	createValidRecord(t, repository, &record)

	err := repository.Create(context.Background(), record)
	require.ErrorIs(t, err, domainErrors.ErrAlreadyExists)
}

func TestFileStorageRepository_Create_ContextError(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t, nil)

	createValidRecord(t, repository, &record)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Microsecond)
	defer cancel()

	<-ctx.Done()

	err := repository.Create(ctx, record)
	require.Error(t, err)
	var storedError *domainErrors.StorageError
	require.ErrorAs(t, err, &storedError)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestFileStorageRepository_Create_InvalidContainerId(t *testing.T) {
	id := domain.ContainerID("454../344")
	record := prepareRecord(t, &id)
	repository := prepareRepository(t)

	err := repository.Create(context.Background(), record)
	require.Error(t, err)
	var storageError *domainErrors.StorageError
	require.ErrorAs(t, err, &storageError)
	require.ErrorIs(t, err, domainErrors.ErrInvalidID)
}

func createValidRecord(t *testing.T, repository *Repository, record *domain.ContainerRecord) {
	t.Helper()

	err := repository.Create(context.Background(), *record)
	require.NoError(t, err)

	expectedRecordPath := filepath.Join(repository.containersDir, record.Metadata.ID.String(), recordFileName)
	require.FileExists(t, expectedRecordPath)

	actualRecord, err := repository.Get(t.Context(), record.Metadata.ID)
	require.NoError(t, err)

	assertContainerRecordsEqual(t, record, &actualRecord)
}

func prepareRepository(t *testing.T) *Repository {
	t.Helper()

	tempDir := t.TempDir()

	repository, err := NewRepository(tempDir)
	require.NoError(t, err)

	return repository
}

func prepareRecord(t *testing.T, containerId *domain.ContainerID) domain.ContainerRecord {
	t.Helper()

	if containerId == nil {
		id, err := domain.NewContainerID("container-20261222-a2b3c5d1")
		require.NoError(t, err)
		containerId = &id
	}

	return domain.ContainerRecord{
		Metadata: domain.ContainerMetadata{
			ID: *containerId,
			Spec: domain.ContainerSpec{
				RootFS: "/rootfs", Command: []string{"/bin/sh", "-c", "exit 0"},
				Hostname: "demo", WorkingDir: "/work",
				Namespaces: domain.DefaultNamespaceSpec(), IO: domain.DefaultIOSpec(),
			},
			HostPID:       1337,
			CgroupPath:    "/cgroup",
			StateDir:      "/stateDir",
			StdoutLogPath: "/stdoutLog",
			StderrLogPath: "/stderrLog",
			CreatedAt:     time.Now(),
		},
		State: domain.ContainerState{
			Status:    domain.StatusCreated,
			UpdatedAt: time.Now(),
		},
	}
}

func assertContainerRecordsEqual(t *testing.T, expectedPtr *domain.ContainerRecord, actualPtr *domain.ContainerRecord) {
	t.Helper()

	expected := *expectedPtr
	actual := *actualPtr

	require.Equal(t, expected.Metadata.ID, actual.Metadata.ID)
	require.Equal(t, expected.Metadata.Spec, actual.Metadata.Spec)
	require.Equal(t, expected.Metadata.HostPID, actual.Metadata.HostPID)
	require.Equal(t, expected.Metadata.CgroupPath, actual.Metadata.CgroupPath)
	require.Equal(t, expected.Metadata.StateDir, actual.Metadata.StateDir)
	require.Equal(t, expected.Metadata.StdoutLogPath, actual.Metadata.StdoutLogPath)
	require.Equal(t, expected.Metadata.StderrLogPath, actual.Metadata.StderrLogPath)

	require.True(t, expected.Metadata.CreatedAt.Equal(actual.Metadata.CreatedAt))

	if expected.Metadata.StartedAt == nil {
		require.Nil(t, actual.Metadata.StartedAt)
	} else {
		require.NotNil(t, actual.Metadata.StartedAt)
		require.True(t, expected.Metadata.StartedAt.Equal(*actual.Metadata.StartedAt))
	}

	if expected.Metadata.FinishedAt == nil {
		require.Nil(t, actual.Metadata.FinishedAt)
	} else {
		require.NotNil(t, actual.Metadata.FinishedAt)
		require.True(t, expected.Metadata.FinishedAt.Equal(*actual.Metadata.FinishedAt))
	}

	require.Equal(t, expected.State.Status, actual.State.Status)
	require.Equal(t, expected.State.ExitCode, actual.State.ExitCode)
	require.Equal(t, expected.State.Signal, actual.State.Signal)
	require.Equal(t, expected.State.StopReason, actual.State.StopReason)
	require.Equal(t, expected.State.LastError, actual.State.LastError)
	require.Equal(t, expected.State.CleanupError, actual.State.CleanupError)
	require.True(t, expected.State.UpdatedAt.Equal(actual.State.UpdatedAt))
}
