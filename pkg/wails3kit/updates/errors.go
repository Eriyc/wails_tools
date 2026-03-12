package updates

import "errors"

var (
	ErrBusy             = errors.New("update operation already in progress")
	ErrNoUpdate         = errors.New("no update available")
	ErrNoStagedUpdate   = errors.New("no staged update available")
	ErrInvalidConfig    = errors.New("invalid update configuration")
	ErrInvalidVersion   = errors.New("invalid semantic version")
	ErrInvalidArtifact  = errors.New("invalid artifact")
	ErrChecksumMismatch = errors.New("artifact checksum mismatch")
)
