package domain

import (
	"testing"

	domainErrors "github.com/ToggyO/cocker/internal/domain/errors"
	"github.com/stretchr/testify/require"
)

const expected = "container-20261221-a1b2c3d4"

func TestContainerID_CorrectValuePreserves(t *testing.T) {
	actual, err := NewContainerID(expected)
	require.NoError(t, err)
	require.Equal(t, expected, string(actual))
}

func TestContainerID_StringReturnsPreservedValue(t *testing.T) {
	id, err := NewContainerID(expected)
	require.NoError(t, err)

	require.Equal(t, expected, id.String())
}

func TestNewContainerID_ValidValues(t *testing.T) {
	testCases := []struct {
		name  string
		value string
	}{
		{name: "single letter", value: "a"},
		{name: "single digit", value: "1"},
		{name: "letters and digits", value: "container01"},
		{name: "underscore", value: "container_01"},
		{name: "dot", value: "container.01"},
		{name: "hyphen", value: "container-01"},
		{name: "all allowed suffix characters", value: "a1_b.c-2"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := NewContainerID(tc.value)
			require.NoError(t, err)
			require.Equal(t, ContainerID(tc.value), actual)
		})
	}
}

func TestContainerID_ValidateValidValues(t *testing.T) {
	validValues := []string{
		"a",
		"1",
		"container01",
		"container_01",
		"container.01",
		"container-01",
		"a1_b.c-2",
	}

	for _, value := range validValues {
		t.Run(value, func(t *testing.T) {
			err := ContainerID(value).Validate()
			require.NoError(t, err)
		})
	}
}

func TestContainerID_ValidateInvalidValues(t *testing.T) {
	invalidValues := []string{
		"",
		".",
		"..",
		"../other",
		"containers/web",
		"web\\logs",
		"-container",
		"_container",
		".container",
		"container id",
		"container\nid",
		"контейнер",
	}

	for _, value := range invalidValues {
		t.Run(value, func(t *testing.T) {
			err := ContainerID(value).Validate()
			require.ErrorIs(t, err, domainErrors.ErrInvalidID)
		})
	}
}

func TestContainerID_InvalidValues(t *testing.T) {
	testCases := []struct {
		name  string
		value string
	}{
		{
			name:  "empty",
			value: "",
		},
		{
			name:  "invalid value '.'",
			value: ".",
		},
		{
			name:  "invalid value ..",
			value: "..",
		},
		{
			name:  "invalid value '../other'",
			value: "../other",
		},
		{
			name:  "invalid value 'containers/web'",
			value: "containers/web",
		},
		{
			name:  "invalid value 'web\\logs'",
			value: "web\\logs",
		},
		{
			name:  "leading hyphen",
			value: "-container",
		},
		{
			name:  "leading underscore",
			value: "_container",
		},
		{
			name:  "leading dot",
			value: ".container",
		},
		{
			name:  "space",
			value: "container id",
		},
		{
			name:  "newline",
			value: "container\nid",
		},
		{
			name:  "unicode",
			value: "контейнер",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewContainerID(tc.value)
			require.Error(t, err)
			require.ErrorIs(t, err, domainErrors.ErrInvalidID)
		})
	}
}
