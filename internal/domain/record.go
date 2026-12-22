package domain

// ContainerRecord pairs a container's metadata with its current lifecycle state.
type ContainerRecord struct {
	Metadata ContainerMetadata
	State    ContainerState
}

// Validate checks that the record is a consistent domain snapshot.
func (r ContainerRecord) Validate() error {
	if err := r.Metadata.Validate(); err != nil {
		return err
	}

	return r.State.Validate()
}
