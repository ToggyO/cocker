package domain

import (
	"regexp"

	"github.com/ToggyO/cocker/internal/domain/errors"
)

const validContainerIDRegexpLiteral = `^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`

var validContainerIDRegexp = regexp.MustCompile(validContainerIDRegexpLiteral)

// ContainerID identifies a container and is safe to use as one filesystem path
// component after validation with NewContainerID.
type ContainerID string

// NewContainerID validates value and returns it as a ContainerID.
//
// Valid IDs start with an ASCII letter or digit and may continue with ASCII
// letters, digits, underscores, dots, and hyphens.
func NewContainerID(value string) (ContainerID, error) {
	id := ContainerID(value)
	if err := id.Validate(); err != nil {
		return "", err
	}

	return id, nil
}

// Validate checks that the container ID is safe to use as a single filesystem
// path component.
func (id ContainerID) Validate() error {
	if !validContainerIDRegexp.MatchString(string(id)) {
		return domainErrors.ErrInvalidID
	}

	return nil
}

// String returns the textual representation of the container ID.
func (id ContainerID) String() string {
	return string(id)
}
