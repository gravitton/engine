package debug

// task is work a debug tool runs off the loop, each on a goroutine of its own, so no frame waits on
// the disk or the tree, its answers taken by later frames as they finish. The zero value runs none.
type task[T any] struct {
	answers chan T
	running int
}

// run runs the work on a goroutine of its own.
func (t *task[T]) run(work func() T) {
	if t.answers == nil {
		t.answers = make(chan T, 1)
	}
	t.running++
	go func() {
		t.answers <- work()
	}()
}

// take returns the answer of a work that has finished, and true; false while none has.
func (t *task[T]) take() (T, bool) {
	select {
	case answer := <-t.answers:
		t.running--

		return answer, true
	default:
		var none T

		return none, false
	}
}

// isRunning reports whether work runs whose answer has not been taken.
func (t *task[T]) isRunning() bool {
	return t.running > 0
}
