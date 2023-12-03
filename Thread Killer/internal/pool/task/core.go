package task

import "context"

func (p *Pool) IsCtxCanceled() bool {
	return p.Ctx.Err() == context.Canceled
}

// DeleteHandler deletes the handler by Key Value.
// This is only called when the handler is finished its job.
func (p *Pool) DeleteHandler(id string) error {
	p.Lock()
	defer p.Unlock()

	if !p.IsWorkInPool(id) {
		return ErrorNoWorkerByID
	}

	delete(p.Tasks, id)

	return nil
}

// AddHandler will add the *Function to the map.
func (p *Pool) AddHandler(f *Function, id string) error {
	p.Lock()
	defer p.Unlock()

	if p.IsWorkInPool(id) {
		return ErrorWorkerExists
	}

	if p.IsCtxCanceled() {
		return ErrorPoolIsClosed
	}

	p.Tasks[id] = f

	return nil
}

// KillAllTasks is a wrapper for Function.Kill().
func (p *Pool) KillAllTasks() {
	p.Lock()
	defer p.Unlock()

	for _, task := range p.Tasks {
		task.Kill()
	}
}

// StartAllTasks is a wrapper for Function.Start()
func (p *Pool) StartAllTasks() {
	p.Lock()
	defer p.Unlock()

	for _, task := range p.Tasks {
		go task.Start()
	}
}

// Close will signal done and cancel the context.
func (p *Pool) Close() {
	p.CancelFunc()
}

// StartSignalListener will wait for the context to finish.
// All tasks in the queue will be unallocated.
// All running tasks will finish before the function returns.
func (p *Pool) StartSignalListener() {
	<-p.Ctx.Done()

	for id := range p.Tasks {
		p.DeleteHandler(id)
	}
}

func (p *Pool) IsWorkInPool(id string) bool {
	_, ok := p.Tasks[id]

	return ok
}
