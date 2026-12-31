package hermes

import "errors"

// Errors from invalid search parameters.
var (
	errInvalidKey   error = errors.New("invalid key")
	errInvalidQuery error = errors.New("invalid query")
	errInvalidLimit error = errors.New("invalid limit")
)

// Errors from using the full-text index before it was initialized. The messages are
// all slightly different, and stay that way because clients could be checking them.
var (
	errSearchNotInitialized  error = errors.New("full-text not initialized")
	errInfoNotInitialized    error = errors.New("full-text is not initialized")
	errStorageNotInitialized error = errors.New("full text is not initialized")
	errLimitsNotInitialized  error = errors.New("full text not initialized")
)

// Errors from initializing the full-text index more than once.
var (
	errAlreadyInitialized      error = errors.New("full-text already initialized")
	errCacheAlreadyInitialized error = errors.New("full-text cache already initialized")
)

// errStorageTooBig is returned if a new limit is lower than what's already stored.
var errStorageTooBig error = errors.New("the current size of the full-text storage is greater than the new max size")
