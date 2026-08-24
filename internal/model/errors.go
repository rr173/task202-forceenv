package model

import "errors"

// 领域错误全集。所有错误通过 httpapi 层映射为稳定 HTTP 语义：
// ErrNotFound → 404，ErrConflict/ErrInvalidState → 409，
// ErrInvalidArgument/ErrDofMismatch/ErrUnknownUnit → 422，其余 → 500。
var (
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrInvalidState        = errors.New("invalid state transition")
	ErrInvalidArgument     = errors.New("invalid argument")
	ErrDofMismatch         = errors.New("joint dimension mismatch")
	ErrTimeRegression      = errors.New("time regression: timestamps must be non-decreasing")
	ErrUnknownUnit         = errors.New("unknown unit")
	ErrPublishedModify     = errors.New("published/active resource cannot be modified directly")
	ErrGapInconclusive     = errors.New("sampling gap exceeds threshold, result inconclusive")
	ErrValidationRunning   = errors.New("a validation task is already running for this trajectory")
	ErrDigestExists        = errors.New("trajectory with same digest already exists")
	ErrRobotInactive       = errors.New("robot must be active before validation")
	ErrEnvelopeNotActive   = errors.New("no active envelope for robot")
	ErrBodyNotFound        = errors.New("envelope body not found")
	ErrTrajectoryNotReady  = errors.New("trajectory not ready for validation")
	ErrNotArchivable       = errors.New("only passed/violated trajectory can be archived")
	ErrAlreadyArchived     = errors.New("trajectory already archived")
	ErrEmptyTrajectory     = errors.New("trajectory has no points")
)
