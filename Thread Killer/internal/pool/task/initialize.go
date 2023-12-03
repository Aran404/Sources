package task

import (
	"context"
	"sync"

	"github.com/charmbracelet/log"
)

func NewPool() Handler {
	ctx, cancel := context.WithCancel(context.Background())

	pool := &Pool{
		Tasks:      make(map[string]*Function),
		Mutex:      &sync.Mutex{},
		Ctx:        ctx,
		CancelFunc: cancel,
	}

	go pool.StartSignalListener()

	return pool
}

// SetErrorRule will set the error rule to follow. If no rule is set, the default rule will be used.
func (p *Pool) SetErrorRule(rule func(error)) {
	p.ErrorRule = rule
}

func (p *Pool) SetDefaultErrorRule(err error) {
	p.ErrorRule = func(err error) {
		log.Error(err)
	}
}
