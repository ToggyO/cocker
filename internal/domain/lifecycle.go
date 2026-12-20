package domain

// Lifecycle statuses include two terminal states, StatusStopped and StatusFailed.
const (
	StatusCreated  Status = "created"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusStopped  Status = "stopped"
	StatusFailed   Status = "failed"
)

var allowedTransitions = map[Status]map[Status]struct{}{
	StatusCreated: {
		StatusStarting: {},
	},
	StatusStarting: {
		StatusRunning: {},
		StatusFailed:  {},
	},
	StatusRunning: {
		StatusStopping: {},
		StatusStopped:  {},
		StatusFailed:   {},
	},
	StatusStopping: {
		StatusStopped: {},
		StatusFailed:  {},
	},
	StatusStopped: {},
	StatusFailed:  {},
}

// Status identifies a phase in a container's lifecycle.
type Status string

// IsValid reports whether s is a known lifecycle status.
func (s Status) IsValid() bool {
	_, ok := allowedTransitions[s]
	return ok
}

// CanTransitionTo reports whether the lifecycle permits a direct transition from s to next.
func (s Status) CanTransitionTo(next Status) bool {
	targets, ok := allowedTransitions[s]
	if !ok {
		return false
	}

	_, ok = targets[next]
	return ok
}
