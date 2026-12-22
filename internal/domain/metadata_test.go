package domain

import (
	"testing"
	"time"

	domainErrors "github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

func TestContainerMetadata_ValidateValidMetadata(t *testing.T) {
	metadata := validContainerMetadata()

	require.NoError(t, metadata.Validate())
}

func TestContainerMetadata_ValidateRejectsInvalidID(t *testing.T) {
	metadata := validContainerMetadata()
	metadata.ID = "../job"

	err := metadata.Validate()

	require.ErrorIs(t, err, domainErrors.ErrInvalidID)
}

func TestContainerMetadata_ValidateRejectsInvalidSpec(t *testing.T) {
	metadata := validContainerMetadata()
	metadata.Spec.Command = nil

	err := metadata.Validate()

	var validationErrors *domainErrors.ValidationErrors
	require.ErrorAs(t, err, &validationErrors)
}

func TestContainerMetadata_ValidateRejectsMissingCreationTime(t *testing.T) {
	metadata := validContainerMetadata()
	metadata.CreatedAt = time.Time{}

	err := metadata.Validate()

	require.ErrorIs(t, err, domainErrors.ErrCreationTimeRequired)
}

func validContainerMetadata() ContainerMetadata {
	return ContainerMetadata{
		ID: "job-1",
		Spec: ContainerSpec{
			RootFS:     "/rootfs",
			Command:    []string{"echo", "ok"},
			Namespaces: DefaultNamespaceSpec(),
		},
		CreatedAt: time.Unix(100, 0),
	}
}
