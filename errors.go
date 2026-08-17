package permitpool

import "errors"

var (
	ErrInvalidRequest   = errors.New("invalid download request")
	ErrHostDenied       = errors.New("download host denied")
	ErrTooLarge         = errors.New("download size exceeds policy")
	ErrAlreadyActive    = errors.New("download already active")
	ErrTransferNotFound = errors.New("transfer not found")
)
