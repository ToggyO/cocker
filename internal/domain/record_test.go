package domain

import (
	"testing"
	"time"

	"github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

func TestContainerRecord_ValidateValidRecord(t *testing.T) {
	record := validContainerRecord()

	require.NoError(t, record.Validate())
}

func TestContainerRecord_ValidatePropagatesMetadataError(t *testing.T) {
	record := validContainerRecord()
	record.Metadata.ID = "../job"

	err := record.Validate()

	require.ErrorIs(t, err, domainErrors.ErrInvalidID)
}

func TestContainerRecord_ValidatePropagatesStateError(t *testing.T) {
	record := validContainerRecord()
	record.State.Status = "unknown"

	err := record.Validate()

	require.ErrorIs(t, err, domainErrors.ErrInvalidStatus)
}

func validContainerRecord() ContainerRecord {
	return ContainerRecord{
		Metadata: ContainerMetadata{
			ID: "job-1",
			Spec: ContainerSpec{
				RootFS:     "/rootfs",
				Command:    []string{"echo", "ok"},
				Namespaces: DefaultNamespaceSpec(),
			},
			CreatedAt: time.Unix(100, 0),
		},
		State: ContainerState{
			Status:    StatusCreated,
			UpdatedAt: time.Unix(100, 0),
		},
	}
}
