package file_storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ToggyO/cocker/internal/domain"
	domainErrors "github.com/ToggyO/cocker/internal/domain/errors"
)

const (
	containersDirName = "containers"
	recordFileName    = "record.json"

	operationCreate = "create"
	operationGet    = "get"
)

// Repository persists container records in a configured state directory.
type Repository struct {
	containersDir string
}

// NewRepository opens a file repository and creates its required directories when absent.
func NewRepository(stateDir string) (*Repository, error) {
	err := ensureDirectory(stateDir, AllowedDirMode)
	if err != nil {
		return nil, domainErrors.NewStorageError("create repository", err)
	}

	containersDir := filepath.Join(stateDir, containersDirName)
	err = ensureDirectory(containersDir, AllowedDirMode)
	if err != nil {
		return nil, domainErrors.NewStorageError("create repository", err)
	}

	return &Repository{containersDir: containersDir}, nil
}

func (r *Repository) Create(
	ctx context.Context,
	record domain.ContainerRecord,
) error {
	if err := ctx.Err(); err != nil {
		return domainErrors.NewStorageError(containerErrorMessage(operationCreate, err), err)
	}

	if err := record.Validate(); err != nil {
		return domainErrors.NewStorageError(containerErrorMessage(operationCreate, err), err)
	}

	data, err := json.Marshal(envelopeFromDomain(record))
	if err != nil {
		return domainErrors.NewStorageError("encode container record", err)
	}

	containerDirPath := filepath.Join(r.containersDir, record.Metadata.ID.String())
	if err := os.Mkdir(containerDirPath, AllowedDirMode); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return domainErrors.ErrAlreadyExists
		}

		return domainErrors.NewStorageError(containerErrorMessage(operationCreate, err), err)
	}

	file, err := os.OpenFile(
		filepath.Join(containerDirPath, recordFileName),
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		AllowedFileMode,
	)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return domainErrors.ErrAlreadyExists
		}

		return domainErrors.NewStorageError(fmt.Sprintf("create record file: %v", err), err)
	}

	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return domainErrors.NewStorageError("write container record", err)
	}

	return nil
}

func (r *Repository) Get(
	ctx context.Context,
	id domain.ContainerID,
) (domain.ContainerRecord, error) {
	if err := ctx.Err(); err != nil {
		return domain.ContainerRecord{}, domainErrors.NewStorageError(
			containerErrorMessage(operationGet, err),
			err,
		)
	}

	if err := id.Validate(); err != nil {
		return domain.ContainerRecord{}, domainErrors.NewStorageError(
			containerErrorMessage(operationGet, err),
			err,
		)
	}

	file, err := os.OpenInRoot(
		r.containersDir,
		filepath.Join(id.String(), recordFileName),
	)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return domain.ContainerRecord{}, domainErrors.ErrNotFound
		}

		return domain.ContainerRecord{}, domainErrors.NewStorageError(
			fmt.Sprintf("get record file: %v", err),
			err,
		)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return domain.ContainerRecord{}, domainErrors.NewStorageError("get record data", err)
	}

	record, err := decodeRecord(data, id)
	if err != nil {
		return domain.ContainerRecord{}, domainErrors.NewStorageError("decode container record", err)
	}

	return record, nil
}

func decodeRecord(data []byte, id domain.ContainerID) (domain.ContainerRecord, error) {
	// Check the version before interpreting any version-specific fields.
	var header struct {
		Version *int `json:"schema_version"`
	}

	if err := json.Unmarshal(data, &header); err != nil {
		return domain.ContainerRecord{}, fmt.Errorf("%w: %w", domainErrors.ErrCorruptRecord, err)
	}

	if header.Version == nil {
		return domain.ContainerRecord{}, fmt.Errorf("%w: missing schema_version", domainErrors.ErrCorruptRecord)
	}

	if *header.Version != currentSchemaVersion {
		return domain.ContainerRecord{}, fmt.Errorf("%w: %d", domainErrors.ErrUnknownSchema, *header.Version)
	}

	var envelope recordEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return domain.ContainerRecord{}, fmt.Errorf("%w: %w", domainErrors.ErrCorruptRecord, err)
	}

	record, err := envelope.toDomain()
	if err != nil {
		return domain.ContainerRecord{}, fmt.Errorf("%w: %w", domainErrors.ErrCorruptRecord, err)
	}

	if err = record.Validate(); err != nil {
		return domain.ContainerRecord{}, fmt.Errorf("%w: %w", domainErrors.ErrCorruptRecord, err)
	}

	if record.Metadata.ID != id {
		return domain.ContainerRecord{}, fmt.Errorf("%w: record ID does not match directory", domainErrors.ErrCorruptRecord)
	}

	return record, nil
}

func containerErrorMessage(operation string, err error) string {
	return fmt.Sprintf("%s container record: %v", operation, err)
}

func ensureDirectory(path string, mode fs.FileMode) error {
	info, err := os.Lstat(path)

	switch {
	case err == nil:
		if info.Mode().Type() == os.ModeSymlink {
			return fmt.Errorf("path is a symbolic link: %s", path)
		}

		if !info.IsDir() {
			return fmt.Errorf("%q is not a directory", path)
		}

		return nil
	case errors.Is(err, fs.ErrNotExist):
		if err = os.Mkdir(path, mode); err != nil {
			// Another process may create the path between Lstat and Mkdir.
			// Recheck that the existing path is a directory.
			if errors.Is(err, fs.ErrExist) {
				return ensureDirectory(path, mode)
			}

			return fmt.Errorf("create directory %q: %w", path, err)
		}

		return nil
	default:
		return fmt.Errorf("inspect directory %q: %w", path, err)
	}
}
