package domain

import (
	"time"

	"github.com/ToggyO/cocker/internal/domain/errors"
)

// ContainerMetadata describes a container's identity, configuration, resources, and lifecycle timestamps.
type ContainerMetadata struct {
	ID            ContainerID
	Spec          ContainerSpec
	HostPID       int
	CgroupPath    string
	StateDir      string
	StdoutLogPath string
	StderrLogPath string
	CreatedAt     time.Time
	StartedAt     *time.Time
	FinishedAt    *time.Time
}

// Validate checks the metadata identity, configuration, and required creation time.
func (m ContainerMetadata) Validate() error {
	if err := m.ID.Validate(); err != nil {
		return err
	}

	if err := m.Spec.Validate(); err != nil {
		return err
	}

	if m.CreatedAt.IsZero() {
		return domainErrors.ErrCreationTimeRequired
	}

	return nil
}
