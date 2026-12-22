package file_storage

import (
	"testing"
	"time"

	"github.com/ToggyO/cocker/internal/domain"
	domainErrors "github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

// Build both fixtures independently so symmetric mapping mistakes are visible.
func mappingFixtures() (domain.ContainerRecord, recordEnvelope) {
	created := time.Date(2026, 12, 22, 10, 0, 0, 123, time.UTC)
	started := created.Add(time.Second)
	finished := started.Add(time.Minute)
	updated := finished.Add(time.Second)
	record := domain.ContainerRecord{
		Metadata: domain.ContainerMetadata{
			ID: "job-1", HostPID: 456, CgroupPath: "/cg/job-1",
			StateDir: "/state", StdoutLogPath: "/out", StderrLogPath: "/err",
			CreatedAt: created, StartedAt: new(started), FinishedAt: new(finished),
			Spec: domain.ContainerSpec{
				RootFS: "/root", Command: []string{"echo", "ok"},
				Hostname: "worker", WorkingDir: "/work",
				Env: domain.EnvVars{{Name: "B", Value: "2"}, {Name: "A", Value: "1"}},
				Resources: domain.ResourceSpec{
					MemoryBytes: new(uint64(4096)), PidsLimit: new(uint64(16)),
					CPUQuota: &domain.CPUQuota{Quota: 50000, Period: 100000},
				},
				Namespaces: domain.NamespaceSpec{PID: true, Mount: true, IPC: true},
				IO:         domain.IOSpec{AttachStdin: true, AttachStderr: true},
			},
		},
		State: domain.ContainerState{
			Status: domain.StatusStopped, Signal: new(15), StopReason: "requested", UpdatedAt: updated,
		},
	}
	envelope := recordEnvelope{
		SchemaVersion: 2,
		Metadata: metadataDTO{
			ID: "job-1", HostPID: 456, CgroupPath: "/cg/job-1",
			StateDir: "/state", StdoutLogPath: "/out", StderrLogPath: "/err",
			CreatedAt: created, StartedAt: new(started), FinishedAt: new(finished),
			Spec: specDTO{
				RootFS: "/root", Command: []string{"echo", "ok"},
				Hostname: "worker", WorkingDir: "/work",
				Env: []envVarDTO{{Name: "B", Value: "2"}, {Name: "A", Value: "1"}},
				Resources: resourcesDTO{
					MemoryBytes: new(uint64(4096)), PidsLimit: new(uint64(16)),
					CPUQuota: &cpuQuotaDTO{Quota: 50000, Period: 100000},
				},
				Namespaces: namespacesDTO{PID: true, Mount: true, IPC: true},
				IO:         ioDTO{AttachStdin: true, AttachStderr: true},
			},
		},
		State: stateDTO{
			Status: "stopped", Signal: new(15), StopReason: "requested", UpdatedAt: updated,
		},
	}
	return record, envelope
}

func TestMappingRecord(t *testing.T) {
	check := func(t *testing.T, record domain.ContainerRecord, envelope recordEnvelope) {
		t.Helper()
		require.Equal(t, envelope, envelopeFromDomain(record))
		got, err := envelope.toDomain()
		require.NoError(t, err)
		require.Equal(t, record, got)
	}

	t.Run("signal and full spec", func(t *testing.T) {
		record, envelope := mappingFixtures()
		check(t, record, envelope)
	})
	t.Run("zero exit code", func(t *testing.T) {
		record, envelope := mappingFixtures()
		record.State.Signal, envelope.State.Signal = nil, nil
		record.State.ExitCode, envelope.State.ExitCode = new(0), new(0)
		check(t, record, envelope)
	})
	t.Run("failure and cleanup diagnostics", func(t *testing.T) {
		record, envelope := mappingFixtures()
		record.State = domain.ContainerState{
			Status: domain.StatusFailed, UpdatedAt: record.State.UpdatedAt,
			LastError:    &domain.StoredError{Stage: "wait", Kind: "process", Message: "lost"},
			CleanupError: &domain.StoredError{Stage: "cleanup", Kind: "mount", Message: "busy"},
		}
		envelope.State = stateDTO{
			Status: "failed", UpdatedAt: envelope.State.UpdatedAt,
			LastError:    &storedErrorDTO{Stage: "wait", Kind: "process", Message: "lost"},
			CleanupError: &storedErrorDTO{Stage: "cleanup", Kind: "mount", Message: "busy"},
		}
		check(t, record, envelope)
	})
}

func TestMappingOptionalSpecFields(t *testing.T) {
	require.Equal(t, specDTO{}, specFromDomain(domain.ContainerSpec{}))
	require.Equal(t, domain.ContainerSpec{}, (specDTO{}).toDomain())
	spec := domain.ContainerSpec{Env: domain.EnvVars{}}
	dto := specDTO{Env: []envVarDTO{}}
	require.Equal(t, dto, specFromDomain(spec))
	require.Equal(t, spec, dto.toDomain())
}

func TestMappingRejectsInvalidEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*recordEnvelope)
		cause  error
	}{
		{"invalid ID", func(e *recordEnvelope) { e.Metadata.ID = "../job" }, domainErrors.ErrInvalidID},
		{"unknown status", func(e *recordEnvelope) { e.State.Status = "unknown" }, nil},
		{"missing creation time", func(e *recordEnvelope) { e.Metadata.CreatedAt = time.Time{} }, nil},
		{"missing update time", func(e *recordEnvelope) { e.State.UpdatedAt = time.Time{} }, nil},
		{"two results", func(e *recordEnvelope) { e.State.ExitCode = new(0) }, domain.ErrExitCodeAndSignalMutuallyExclusive},
		{"missing result", func(e *recordEnvelope) { e.State.Signal = nil }, domain.ErrExitCodeOrSignalRequired},
		{"missing diagnostics", func(e *recordEnvelope) { e.State.Status = "failed"; e.State.Signal = nil }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, envelope := mappingFixtures()
			tc.change(&envelope)
			got, err := envelope.toDomain()
			require.Error(t, err)
			if tc.cause != nil {
				require.ErrorIs(t, err, tc.cause)
			}
			require.Zero(t, got)
		})
	}
	t.Run("invalid nested CPU quota", func(t *testing.T) {
		_, envelope := mappingFixtures()
		envelope.Metadata.Spec.Resources.CPUQuota.Period = 0
		got, err := envelope.toDomain()
		var validation *domainErrors.ValidationErrors
		require.ErrorAs(t, err, &validation)
		require.Len(t, validation.Errors, 1)
		require.Equal(t, "resources.cpuQuota.period", validation.Errors[0].Field)
		require.Zero(t, got)
	})
}
