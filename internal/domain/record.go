package domain

// ContainerRecord pairs a container's metadata with its current lifecycle state.
type ContainerRecord struct {
	Metadata ContainerMetadata
	State    ContainerState
}
