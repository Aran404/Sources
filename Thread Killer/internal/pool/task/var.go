package task

import "errors"

const (
	NoPoolLimit = iota
	StatusKill
	StatusStart
	StatusReadOnly
	StatusRWAvailable
)

var (
	ErrorNoWorkerByID error = errors.New("no worker was found with given ID")
	ErrorWorkerExists error = errors.New("worker with given ID already exists")
	ErrorCtxClosed    error = errors.New("context is already cancelled")
	ErrorPoolIsClosed error = errors.New("the pool is closed and is read only")
)
