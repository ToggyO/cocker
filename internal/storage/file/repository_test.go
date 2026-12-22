package file_storage

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ToggyO/cocker/internal/domain"
	"github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

const stateDirName = "state-dir"

func TestRepository_CreateGetRoundTrip(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t)
	record.Metadata.Spec.Env = domain.EnvVars{}
	record.State.Status = domain.StatusFailed
	record.State.LastError = &domain.StoredError{Stage: "start", Kind: "exec", Message: "missing"}
	record.State.CleanupError = &domain.StoredError{Stage: "cleanup", Kind: "mount", Message: "busy"}

	err := repository.Create(t.Context(), record)
	require.NoError(t, err)

	actual, err := repository.Get(t.Context(), record.Metadata.ID)
	require.NoError(t, err)
	assertContainerRecordsEqual(t, &record, &actual)
}

func TestRepository_CreateWritesSchemaV1(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareSchemaRecord(t)

	err := repository.Create(t.Context(), record)
	require.NoError(t, err)

	actual, err := os.ReadFile(recordPath(repository, record.Metadata.ID))
	require.NoError(t, err)
	expected, err := os.ReadFile(filepath.Join("testdata", "record-v1.json"))
	require.NoError(t, err)
	require.JSONEq(t, string(expected), string(actual))
}

func TestRepository_GetMissingRecord(t *testing.T) {
	repository := prepareRepository(t)

	actual, err := repository.Get(t.Context(), "missing")

	require.ErrorIs(t, err, domainErrors.ErrNotFound)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsMalformedJSON(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	overwriteRecord(t, repository, id, []byte("{"))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrCorruptRecord)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsMissingSchemaVersion(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	overwriteRecord(t, repository, id, []byte(`{}`))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrCorruptRecord)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsUnsupportedSchemaVersion(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	overwriteRecord(t, repository, id, []byte(`{"schema_version":2}`))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrUnknownSchema)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsIncompleteRecord(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	overwriteRecord(t, repository, id, []byte(`{"schema_version":1}`))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrCorruptRecord)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsInvalidDomainRecord(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	envelope := envelopeFromDomain(prepareRecord(t))
	envelope.State.Status = "unknown"
	overwriteRecord(t, repository, id, marshalEnvelope(t, envelope))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrCorruptRecord)
	require.Zero(t, actual)
}

func TestRepository_GetRejectsMismatchedID(t *testing.T) {
	repository, id := repositoryWithRecord(t)
	envelope := envelopeFromDomain(prepareRecord(t))
	envelope.Metadata.ID = "other"
	overwriteRecord(t, repository, id, marshalEnvelope(t, envelope))

	actual, err := repository.Get(t.Context(), id)

	require.ErrorIs(t, err, domainErrors.ErrCorruptRecord)
	require.Zero(t, actual)
}

func TestRepository_CreateRejectsDuplicateRecord(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t)

	err := repository.Create(t.Context(), record)
	require.NoError(t, err)

	err = repository.Create(context.Background(), record)
	require.ErrorIs(t, err, domainErrors.ErrAlreadyExists)
}

func TestRepository_CreateReturnsContextError(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Microsecond)
	defer cancel()

	<-ctx.Done()

	err := repository.Create(ctx, record)
	require.Error(t, err)
	var storedError *domainErrors.StorageError
	require.ErrorAs(t, err, &storedError)
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestRepository_CreateRejectsInvalidID(t *testing.T) {
	record := prepareRecord(t)
	record.Metadata.ID = "454../344"
	repository := prepareRepository(t)

	err := repository.Create(t.Context(), record)
	require.Error(t, err)
	var storageError *domainErrors.StorageError
	require.ErrorAs(t, err, &storageError)
	require.ErrorIs(t, err, domainErrors.ErrInvalidID)
}

func TestRepository_GetRejectsInvalidID(t *testing.T) {
	record := prepareRecord(t)
	record.Metadata.ID = "454../344"
	repository := prepareRepository(t)

	_, err := repository.Get(t.Context(), record.Metadata.ID)
	require.Error(t, err)
	var storageError *domainErrors.StorageError
	require.ErrorAs(t, err, &storageError)
	require.ErrorIs(t, err, domainErrors.ErrInvalidID)
}

func TestRepository_NewRepository_CreateStateDirIfNotExists(t *testing.T) {
	tempDir := t.TempDir()
	stateDirPath := filepath.Join(tempDir, stateDirName)

	repository, err := NewRepository(stateDirPath)
	require.NoError(t, err)
	require.NotNil(t, repository)

	info, err := os.Lstat(stateDirPath)
	require.NoError(t, err)
	require.True(t, info.IsDir())

	info, err = os.Lstat(filepath.Join(stateDirPath, containersDirName))
	require.NoError(t, err)
	require.True(t, info.IsDir())
}

func TestRepository_NewRepository_ReopensExistingRepository(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), stateDirName)

	first, err := NewRepository(stateDir)
	require.NoError(t, err)

	second, err := NewRepository(stateDir)
	require.NoError(t, err)

	require.Equal(t, first.containersDir, second.containersDir)
}

func TestRepository_NewRepository_ErrorIfContainersDirIsRegularFile(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), stateDirName)
	require.NoError(t, os.Mkdir(stateDir, AllowedDirMode))

	containersPath := filepath.Join(stateDir, containersDirName)
	require.NoError(t, os.WriteFile(
		containersPath,
		nil,
		AllowedFileMode,
	))

	repository, err := NewRepository(stateDir)

	require.Nil(t, repository)
	require.Error(t, err)

	var storageError *domainErrors.StorageError
	require.ErrorAs(t, err, &storageError)
}

func TestRepository_GetRejectsSymlinkOutsideContainersDirectory(t *testing.T) {
	tempDir := t.TempDir()
	stateDir := filepath.Join(tempDir, stateDirName)
	repository, err := NewRepository(stateDir)
	require.NoError(t, err)

	record := prepareRecord(t)

	outsideDir := filepath.Join(tempDir, "outside")
	require.NoError(t, os.Mkdir(outsideDir, AllowedDirMode))

	data := marshalEnvelope(t, envelopeFromDomain(record))
	require.NoError(t, os.WriteFile(
		filepath.Join(outsideDir, recordFileName),
		data,
		AllowedFileMode,
	))

	containerLink := filepath.Join(
		repository.containersDir,
		record.Metadata.ID.String(),
	)
	require.NoError(t, os.Symlink(outsideDir, containerLink))

	actual, err := repository.Get(t.Context(), record.Metadata.ID)

	require.Zero(t, actual)
	require.Error(t, err)

	var storageError *domainErrors.StorageError
	require.ErrorAs(t, err, &storageError)
}

func TestRepository_CreatesPathsWithRestrictedPermissions(t *testing.T) {
	stateDir := filepath.Join(t.TempDir(), stateDirName)
	repository, err := NewRepository(stateDir)
	require.NoError(t, err)

	record := prepareRecord(t)
	require.NoError(t, repository.Create(t.Context(), record))

	requireModeDoesNotExceed(t, stateDir, AllowedDirMode)
	requireModeDoesNotExceed(t, repository.containersDir, AllowedDirMode)
	requireModeDoesNotExceed(
		t,
		filepath.Join(repository.containersDir, record.Metadata.ID.String()),
		AllowedDirMode,
	)
	requireModeDoesNotExceed(t, recordPath(repository, record.Metadata.ID), AllowedFileMode)
}

func TestRepository_CreateDoesNotChangeFilesystemOnEncodeError(t *testing.T) {
	repository := prepareRepository(t)
	record := prepareRecord(t)
	record.Metadata.CreatedAt = time.Date(
		10000, time.January, 1,
		0, 0, 0, 0, time.UTC,
	)

	err := repository.Create(t.Context(), record)

	require.Error(t, err)

	containerDir := filepath.Join(
		repository.containersDir,
		record.Metadata.ID.String(),
	)
	_, statErr := os.Lstat(containerDir)
	require.ErrorIs(t, statErr, fs.ErrNotExist)
}

func repositoryWithRecord(t *testing.T) (*Repository, domain.ContainerID) {
	t.Helper()

	repository := prepareRepository(t)
	record := prepareRecord(t)
	err := repository.Create(t.Context(), record)
	require.NoError(t, err)

	return repository, record.Metadata.ID
}

func overwriteRecord(t *testing.T, repository *Repository, id domain.ContainerID, data []byte) {
	t.Helper()

	require.NoError(t, os.WriteFile(recordPath(repository, id), data, AllowedFileMode))
}

func marshalEnvelope(t *testing.T, envelope recordEnvelope) []byte {
	t.Helper()

	data, err := json.Marshal(envelope)
	require.NoError(t, err)

	return data
}

func recordPath(repository *Repository, id domain.ContainerID) string {
	return filepath.Join(repository.containersDir, id.String(), recordFileName)
}

func requireModeDoesNotExceed(t *testing.T, path string, allowed fs.FileMode) {
	t.Helper()

	info, err := os.Lstat(path)
	require.NoError(t, err)
	require.Zero(t, info.Mode().Perm()&^allowed)
}

func prepareSchemaRecord(t *testing.T) domain.ContainerRecord {
	t.Helper()

	record := prepareRecord(t)
	created := time.Date(2026, 12, 22, 10, 0, 0, 123456789, time.UTC)
	started := created.Add(time.Second)
	finished := created.Add(2 * time.Second)
	memory := uint64(4096)
	pids := uint64(32)
	exitCode := 0

	record.Metadata.CreatedAt = created
	record.Metadata.StartedAt = &started
	record.Metadata.FinishedAt = &finished
	record.Metadata.Spec.Env = domain.EnvVars{
		{Name: "A", Value: "1"},
		{Name: "B", Value: "2"},
	}
	record.Metadata.Spec.Resources = domain.ResourceSpec{
		MemoryBytes: &memory,
		PidsLimit:   &pids,
		CPUQuota:    &domain.CPUQuota{Quota: 50000, Period: 100000},
	}
	record.Metadata.Spec.IO.AttachStdin = false
	record.Metadata.Spec.Namespaces.Network = false
	record.State = domain.ContainerState{
		Status:     domain.StatusStopped,
		ExitCode:   &exitCode,
		StopReason: "requested",
		UpdatedAt:  finished,
	}

	return record
}

func prepareRepository(t *testing.T) *Repository {
	t.Helper()

	repository, err := NewRepository(t.TempDir())
	require.NoError(t, err)

	return repository
}

func prepareRecord(t *testing.T) domain.ContainerRecord {
	t.Helper()

	id, err := domain.NewContainerID("container-20261222-a2b3c5d1")
	require.NoError(t, err)

	return domain.ContainerRecord{
		Metadata: domain.ContainerMetadata{
			ID: id,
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
