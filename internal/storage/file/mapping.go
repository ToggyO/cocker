package file_storage

import (
	"fmt"

	"github.com/ToggyO/cocker/internal/domain"
)

func envelopeFromDomain(record domain.ContainerRecord) recordEnvelope {
	m, s := record.Metadata, record.State
	return recordEnvelope{
		SchemaVersion: currentSchemaVersion,
		Metadata: metadataDTO{
			ID: m.ID.String(), Spec: specFromDomain(m.Spec), HostPID: m.HostPID,
			CgroupPath: m.CgroupPath, StateDir: m.StateDir,
			StdoutLogPath: m.StdoutLogPath, StderrLogPath: m.StderrLogPath,
			CreatedAt: m.CreatedAt, StartedAt: m.StartedAt, FinishedAt: m.FinishedAt,
		},
		State: stateDTO{
			Status: string(s.Status), ExitCode: s.ExitCode, Signal: s.Signal, StopReason: s.StopReason,
			LastError: errorFromDomain(s.LastError), CleanupError: errorFromDomain(s.CleanupError),
			UpdatedAt: s.UpdatedAt,
		},
	}
}

func (e recordEnvelope) toDomain() (domain.ContainerRecord, error) {
	m, s := e.Metadata, e.State
	id, err := domain.NewContainerID(m.ID)
	if err != nil {
		return domain.ContainerRecord{}, err
	}
	record := domain.ContainerRecord{
		Metadata: domain.ContainerMetadata{
			ID: id, Spec: m.Spec.toDomain(), HostPID: m.HostPID,
			CgroupPath: m.CgroupPath, StateDir: m.StateDir,
			StdoutLogPath: m.StdoutLogPath, StderrLogPath: m.StderrLogPath,
			CreatedAt: m.CreatedAt, StartedAt: m.StartedAt, FinishedAt: m.FinishedAt,
		},
		State: domain.ContainerState{
			Status: domain.Status(s.Status), ExitCode: s.ExitCode, Signal: s.Signal, StopReason: s.StopReason,
			LastError: s.LastError.toDomain(), CleanupError: s.CleanupError.toDomain(),
			UpdatedAt: s.UpdatedAt,
		},
	}
	if err := validateRecord(record); err != nil {
		return domain.ContainerRecord{}, err
	}
	return record, nil
}

func validateRecord(record domain.ContainerRecord) error {
	s := record.State
	if !s.Status.IsValid() {
		return fmt.Errorf("invalid status %q", s.Status)
	}
	if record.Metadata.CreatedAt.IsZero() || s.UpdatedAt.IsZero() {
		return fmt.Errorf("missing creation or update time")
	}
	if s.ExitCode != nil && s.Signal != nil {
		return domain.ErrExitCodeAndSignalMutuallyExclusive
	}
	if s.Status == domain.StatusStopped && s.ExitCode == nil && s.Signal == nil {
		return domain.ErrExitCodeOrSignalRequired
	}
	if s.Status == domain.StatusFailed && s.LastError == nil {
		return fmt.Errorf("missing failure diagnostics")
	}
	return record.Metadata.Spec.Validate()
}

func errorFromDomain(e *domain.StoredError) *storedErrorDTO {
	if e == nil {
		return nil
	}
	return &storedErrorDTO{Stage: e.Stage, Kind: e.Kind, Message: e.Message}
}

func (e *storedErrorDTO) toDomain() *domain.StoredError {
	if e == nil {
		return nil
	}
	return &domain.StoredError{Stage: e.Stage, Kind: e.Kind, Message: e.Message}
}

func specFromDomain(s domain.ContainerSpec) specDTO {
	r, n, i := s.Resources, s.Namespaces, s.IO
	result := specDTO{
		RootFS: s.RootFS, Command: s.Command, Hostname: s.Hostname, WorkingDir: s.WorkingDir,
		Resources:  resourcesDTO{MemoryBytes: r.MemoryBytes, PidsLimit: r.PidsLimit},
		Namespaces: namespacesDTO{PID: n.PID, Mount: n.Mount, UTS: n.UTS, IPC: n.IPC, Network: n.Network, User: n.User},
		IO:         ioDTO{AttachStdin: i.AttachStdin, AttachStdout: i.AttachStdout, AttachStderr: i.AttachStderr},
	}
	if q := r.CPUQuota; q != nil {
		result.Resources.CPUQuota = &cpuQuotaDTO{Quota: q.Quota, Period: q.Period}
	}
	if s.Env != nil {
		result.Env = make([]envVarDTO, len(s.Env))
		for j, v := range s.Env {
			result.Env[j] = envVarDTO{Name: v.Name, Value: v.Value}
		}
	}
	return result
}

func (s specDTO) toDomain() domain.ContainerSpec {
	r, n, i := s.Resources, s.Namespaces, s.IO
	result := domain.ContainerSpec{
		RootFS: s.RootFS, Command: s.Command, Hostname: s.Hostname, WorkingDir: s.WorkingDir,
		Resources:  domain.ResourceSpec{MemoryBytes: r.MemoryBytes, PidsLimit: r.PidsLimit},
		Namespaces: domain.NamespaceSpec{PID: n.PID, Mount: n.Mount, UTS: n.UTS, IPC: n.IPC, Network: n.Network, User: n.User},
		IO:         domain.IOSpec{AttachStdin: i.AttachStdin, AttachStdout: i.AttachStdout, AttachStderr: i.AttachStderr},
	}
	if q := r.CPUQuota; q != nil {
		result.Resources.CPUQuota = &domain.CPUQuota{Quota: q.Quota, Period: q.Period}
	}
	if s.Env != nil {
		result.Env = make(domain.EnvVars, len(s.Env))
		for j, v := range s.Env {
			result.Env[j] = domain.EnvVar{Name: v.Name, Value: v.Value}
		}
	}
	return result
}
