package runner

import (
	"sync"
	"sync/atomic"
)

// New creates a new Runner instance. If limit is 0, no buffer will be created.
func New(limit uint64) *Runner {
	var Limiter chan struct{}

	if limit == 0 {
		Limiter = make(chan struct{})
	} else {
		Limiter = make(chan struct{}, limit)
	}

	return &Runner{
		Limit:    limit,
		Limiter:  Limiter,
		Mutex:    new(sync.Mutex),
		Open:     0,
		ReadOnly: int64(StatusRWAvailable),
	}
}

func (r *Runner) MakeChannelReadOnly() {
	atomic.StoreInt64(&r.ReadOnly, int64(StatusReadOnly))
}

func (r *Runner) ReOpen() {
	atomic.StoreInt64(&r.ReadOnly, int64(StatusRWAvailable))
}

func (r *Runner) IsChannelReadOnly() bool {
	return atomic.LoadInt64(&r.ReadOnly) == int64(StatusReadOnly)
}

func (r *Runner) Add(delta uint64) {
	atomic.AddUint64(&r.Open, delta)
}

func (r *Runner) RunningCount() uint64 {
	return atomic.LoadUint64(&r.Open)
}

func (r *Runner) CreateTask() {
	if r.IsChannelReadOnly() {
		panic(ErrorChannelIsReadOnly)
	}

	r.Limiter <- struct{}{}

	r.Add(1)
}

func (r *Runner) Close() {
	if r.IsChannelReadOnly() {
		panic(ErrorChannelIsAlreadyReadOnly)
	}

	r.MakeChannelReadOnly()

	close(r.Limiter)
}

func (r *Runner) Done() {
	if r.RunningCount() <= 0 {
		panic(ErrorDeltaIsSigned)
	}

	<-r.Limiter

	atomic.AddUint64(&r.Open, ^uint64(0))
}

func (r *Runner) Wait() {
	r.Close()

	for {
		count := r.RunningCount()

		if count == 0 {
			break
		}
	}
}
