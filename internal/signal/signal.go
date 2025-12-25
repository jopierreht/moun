package signal

import "errors"

// Common errors
var (
	ErrNoPreKeys     = errors.New("no pre-keys available")
	ErrInvalidBundle = errors.New("invalid key bundle")
)
