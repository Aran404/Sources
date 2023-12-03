package task

import "github.com/google/uuid"

var (
	// StartAllHandlers starts all the functions in the pool.
	// When a function is finished, it will remove the function from the pool to create more space.
	// This function is non-blocking.
	StartAllHandlers func(*Pool) = (*Pool).StartAllTasks
)

func (p *Pool) createHandler(f func(*Decorator), id string) {
	task := Function{
		FuncSignature: f,
	}

	if err := p.AddHandler(&task, id); err != nil {
		panic(err)
	}
}

func (p *Pool) CreateSignedHandler(f func(*Decorator)) string {
	id := uuid.NewString()

	p.createHandler(f, id)

	return id
}

func (p *Pool) CreateCustomSignedHandler(f func(*Decorator), customID string) {
	p.createHandler(f, customID)
}

func (p *Pool) StartSignedHandler(id string) {
	p.Tasks[id].Start()
}

func (p *Pool) WaitForHandlers() {
	<-p.Ctx.Done()
}

func (p *Pool) StopSignedHandler(id string)
func (p *Pool) StopAllHandlers()
