package domainErrors

import "errors"

var (
	// ErrInvalidStatus indicates that state contains an unknown lifecycle status.
	ErrInvalidStatus = errors.New("invalid container status")

	// ErrUpdateTimeRequired indicates that state has no update time.
	ErrUpdateTimeRequired = errors.New("container state update time is required")

	// ErrExitCodeAndSignalMutuallyExclusive indicates that both process results are present.
	ErrExitCodeAndSignalMutuallyExclusive = errors.New(
		"exit code and signal are mutually exclusive",
	)

	// ErrExitCodeOrSignalRequired indicates that a stopped container has no process result.
	ErrExitCodeOrSignalRequired = errors.New(
		"either exit code or signal is required",
	)

	// ErrFailureDiagnosticsRequired indicates that failed state has no primary error.
	ErrFailureDiagnosticsRequired = errors.New(
		"failure diagnostics are required",
	)
)
