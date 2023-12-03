package task

import (
	"context"
	"sync"

	runner "github.com/go-task-pool/internal/handlers"
)

type Handler interface {
	// CreateSignedHandler creates a handler and assigns it a random UUID.
	// The handler will get pushed to the pool if theres space.
	CreateSignedHandler(func(*Decorator)) string

	// CreateCustomSignedHandler is equivelent to CreateSignedHandler in all ways except the ID can be predetermined.
	// If the id corresponds to one in the pool, it will run after that task by the ID is done.
	CreateCustomSignedHandler(func(*Decorator), string)

	// StartSignedHandler starts the function from the pool that correlates to the ID.
	// If the ID is not present, a panic will occur.
	StartSignedHandler(string)

	// WaitForHandlers will wait for all the handlers in the pool to finish.
	// When this function is called, the pool is made read only.
	WaitForHandlers()

	// StopSignedHandler will gracefully shutdown the goroutine by ID.
	// All memory stored for the goroutine will be unallocated.
	StopSignedHandler(string)

	// StopAllHandlers will gracefully shutdown all goroutines in the pool.
	// All memory taken by the pool will be unallocated.
	StopAllHandlers()
}

type FunctionMethods interface {
	// Start waits for a spot in the pool and starts the goroutine.
	Start()

	// Merges Tasks With same custom id's
	Merge()

	// Kill kills the goroutine running.
	Kill()
}

type Function struct {
	FunctionMethods

	FuncSignature func(*Decorator)
	Ctx           context.Context
	CancelFunc context.CancelFunc
}

type Pool struct {
	*sync.Mutex

	// Map provides faster search. O(1)
	Tasks map[string]*Function

	// Set the error callback.
	ErrorRule func(error)

	// Pooler functionaility flag.
	R int64

	Ctx        context.Context
	CancelFunc context.CancelFunc
}

type Decorator struct {
	*runner.Runner
}
