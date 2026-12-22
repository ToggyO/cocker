package file_storage

import "time"

const currentSchemaVersion = 2

// recordEnvelope defines the on-disk schema independently of domain field names.
type recordEnvelope struct {
	SchemaVersion int         `json:"schema_version"`
	Metadata      metadataDTO `json:"metadata"`
	State         stateDTO    `json:"state"`
}

type metadataDTO struct {
	ID            string     `json:"id"`
	Spec          specDTO    `json:"spec"`
	HostPID       int        `json:"host_pid"`
	CgroupPath    string     `json:"cgroup_path"`
	StateDir      string     `json:"state_dir"`
	StdoutLogPath string     `json:"stdout_log_path"`
	StderrLogPath string     `json:"stderr_log_path"`
	CreatedAt     time.Time  `json:"created_at"`
	StartedAt     *time.Time `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at"`
}

type stateDTO struct {
	Status       string          `json:"status"`
	ExitCode     *int            `json:"exit_code"`
	Signal       *int            `json:"signal"`
	StopReason   string          `json:"stop_reason"`
	LastError    *storedErrorDTO `json:"last_error"`
	CleanupError *storedErrorDTO `json:"cleanup_error"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type storedErrorDTO struct {
	Stage   string `json:"stage"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}
