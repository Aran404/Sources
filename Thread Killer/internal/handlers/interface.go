package runner

import (
	"errors"
	"sync"
)

type Status int64

const (
	StatusDone Status = iota
	StatusPending
	StatusRWAvailable
	StatusReadOnly
)

var (
	ErrorChannelIsReadOnly        error = errors.New("channel is read only")
	ErrorChannelIsAlreadyReadOnly error = errors.New("channel is already in read only mode")
	ErrorDeltaIsSigned            error = errors.New("Done() was called on an empty channel")
)

// Inspired by GoCCM, the main difference is that when Wait() is called, we end write functionality.

type Task interface {
	// Close Closes the channel and makes it read only.
	Close()

	// Reopen Reopens the channel and allows write operations.
	ReOpen()

	// Done Releases a buffer.
	Done()

	// CreateTask Adds to the buffer, this is inherently blocking.
	CreateTask()

	// Wait Waits for all the goroutines to finish. When this is called, if any write functions is called; the package will panic.
	Wait()

	// RunningCount Gets the amount of goroutines active.
	RunningCount() uint64
}

type Runner struct {
	*sync.WaitGroup
	*sync.Mutex

	// Amount of open goroutines running
	Open uint64

	// Goroutine limit
	Limit uint64

	// Buffer
	Limiter chan struct{}

	// Iota constant for the ReadOnly status
	ReadOnly int64
}
