package domain

import (
	"time"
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
