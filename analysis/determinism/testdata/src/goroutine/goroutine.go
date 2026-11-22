//engine:simulation

package goroutine

func tick(done chan bool) {
	go func() { done <- true }() // want "go statement in simulation"
	go close(done)               // want "go statement in simulation"
	defer close(done)
}
