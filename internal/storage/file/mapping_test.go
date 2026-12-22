package file_storage

import (
	"testing"
	"time"

	"github.com/ToggyO/cocker/internal/domain"
	"github.com/ToggyO/cocker/internal/ptr"
	"github.com/stretchr/testify/require"
)

func TestMappingRecord(t *testing.T) {
	t.Run("signal and full spec", func(t *testing.T) {
		record, envelope := mappingFixtures()
		check(t, record, envelope)
	})

	t.Run("zero exit code", func(t *testing.T) {
		record, envelope := mappingFixtures()
		record.State.Signal, envelope.State.Signal = nil, nil
		record.State.ExitCode, envelope.State.ExitCode = ptr.To(0), ptr.To(0)
		check(t, record, envelope)
	})

	t.Run("failure and cleanup diagnostics", func(t *testing.T) {
		record, envelope := mappingFixtures()
		record.State = domain.ContainerState{
			Status:       domain.StatusFailed,
			UpdatedAt:    record.State.UpdatedAt,
			LastError:    &domain.StoredError{Stage: "wait", Kind: "process", Message: "lost"},
			CleanupError: &domain.StoredError{Stage: "cleanup", Kind: "mount", Message: "busy"},
		}
		envelope.State = stateDTO{
			Status:       "failed",
			UpdatedAt:    envelope.State.UpdatedAt,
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

func TestMappingRejectsInvalidContainerID(t *testing.T) {
	_, envelope := mappingFixtures()
	envelope.Metadata.ID = "../job"

	got, err := envelope.toDomain()

	require.Error(t, err)
	require.Zero(t, got)
}

// Build both fixtures independently so symmetric mapping mistakes are visible.
func mappingFixtures() (domain.ContainerRecord, recordEnvelope) {
	created := time.Date(2026, 12, 22, 10, 0, 0, 123, time.UTC)
	started := created.Add(time.Second)
	finished := started.Add(time.Minute)
	updated := finished.Add(time.Second)

	record := domain.ContainerRecord{
		Metadata: domain.ContainerMetadata{
			ID:            "job-1",
			HostPID:       456,
			CgroupPath:    "/cg/job-1",
			StateDir:      "/state",
			StdoutLogPath: "/out",
			StderrLogPath: "/err",
			CreatedAt:     created,
			StartedAt:     ptr.To(started),
			FinishedAt:    ptr.To(finished),
			Spec: domain.ContainerSpec{
				RootFS:     "/root",
				Command:    []string{"echo", "ok"},
				Hostname:   "worker",
				WorkingDir: "/work",
				Env: domain.EnvVars{
					{Name: "B", Value: "2"},
					{Name: "A", Value: "1"},
				},
				Resources: domain.ResourceSpec{
					MemoryBytes: ptr.To(uint64(4096)),
					PidsLimit:   ptr.To(uint64(16)),
					CPUQuota:    &domain.CPUQuota{Quota: 50000, Period: 100000},
				},
				Namespaces: domain.NamespaceSpec{PID: true, Mount: true, IPC: true},
				IO:         domain.IOSpec{AttachStdin: true, AttachStderr: true},
			},
		},
		State: domain.ContainerState{
			Status:     domain.StatusStopped,
			Signal:     ptr.To(15),
			StopReason: "requested",
			UpdatedAt:  updated,
		},
	}
	envelope := recordEnvelope{
		SchemaVersion: 1,
		Metadata: metadataDTO{
			ID:            "job-1",
			HostPID:       456,
			CgroupPath:    "/cg/job-1",
			StateDir:      "/state",
			StdoutLogPath: "/out",
			StderrLogPath: "/err",
			CreatedAt:     created,
			StartedAt:     ptr.To(started),
			FinishedAt:    ptr.To(finished),
			Spec: specDTO{
				RootFS:     "/root",
				Command:    []string{"echo", "ok"},
				Hostname:   "worker",
				WorkingDir: "/work",
				Env: []envVarDTO{
					{Name: "B", Value: "2"},
					{Name: "A", Value: "1"},
				},
				Resources: resourcesDTO{
					MemoryBytes: ptr.To(uint64(4096)),
					PidsLimit:   ptr.To(uint64(16)),
					CPUQuota:    &cpuQuotaDTO{Quota: 50000, Period: 100000},
				},
				Namespaces: namespacesDTO{PID: true, Mount: true, IPC: true},
				IO:         ioDTO{AttachStdin: true, AttachStderr: true},
			},
		},
		State: stateDTO{
			Status:     "stopped",
			Signal:     ptr.To(15),
			StopReason: "requested",
			UpdatedAt:  updated,
		},
	}
	return record, envelope
}

func check(t *testing.T, record domain.ContainerRecord, envelope recordEnvelope) {
	t.Helper()

	require.Equal(t, envelope, envelopeFromDomain(record))
	got, err := envelope.toDomain()
	require.NoError(t, err)
	require.Equal(t, record, got)
}
