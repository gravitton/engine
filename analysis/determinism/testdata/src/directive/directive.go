package directive

//engine:simulation // want "marks nothing here"

// Tick advances the scene.
//
//engine:simulation
func Tick() {
	//engine:simulation // want "marks nothing here"
	tick()
}

// scene is a type, which no directive marks.
//
//engine:simulation // want "marks nothing here"
type scene struct{}

//engine:simulations // want "//engine:simulations is no directive of the engine"
func (scene) Draw() {}

// engine:simulation is prose, not a directive.
func draw() {}
