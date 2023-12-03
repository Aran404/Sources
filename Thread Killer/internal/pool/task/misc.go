package task

import "time"

// ScheduleSignedHandler will push the Function's handler to the pool and start after a specified time period.
// It is not pushed to the pool until the channel is open.
// No extra memory is allocated when this is called.
func (p *Pool) ScheduleSignedHandler(id string, t time.Time) {
	if p.IsCtxCanceled() {
		panic(ErrorCtxClosed)
	}

	end := time.Until(t)

	select {
	case <-time.After(end):
		p.Tasks[id].Start()
	case <-p.Ctx.Done():
	}
}

// ScheduleAllHandlers is similar to ScheduleSignedHandler but will use all the functions in the pool to do so.
func (p *Pool) ScheduleAllHandler(t time.Time) {
	if p.IsCtxCanceled() {
		panic(ErrorCtxClosed)
	}

	end := time.Until(t)

	select {
	case <-time.After(end):
		p.StartAllTasks()
	case <-p.Ctx.Done():
	}
}

// ScheduleAutoClose will automatically close the entire pool after a specified time period.
func (p *Pool) ScheduleAutoClose(t time.Time) {
	if p.IsCtxCanceled() {
		panic(ErrorCtxClosed)
	}

	end := time.Until(t)

	select {
	case <-time.After(end):
		p.Close()
	case <-p.Ctx.Done():
	}
}
