package core

import "errors"

var (
	ErrBadArguments   = errors.New("arguments are not acceptable")
	ErrAlreadyExists  = errors.New("resource or task already exists")
	ErrNotFound       = errors.New("resource is not found")
	ErrAlreadyRunning = errors.New("request is already running")
	ErrInternalError  = errors.New("internal error")

	ErrXKCDNotAvailable = errors.New("XKCD not available")
	ErrFetchComics      = errors.New("failed to fetch comics")
)
