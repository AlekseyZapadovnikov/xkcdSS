package core

import "errors"

var (
	ErrBadArguments     = errors.New("bad arguments")
	ErrAlreadyRunning   = errors.New("already running")
	ErrUpstreamCanceled = errors.New("upstream canceled")
	ErrUpstreamTimeout  = errors.New("upstream timeout")
	ErrInternal         = errors.New("internal error")
)
