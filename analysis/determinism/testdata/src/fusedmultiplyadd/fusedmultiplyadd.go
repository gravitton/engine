//engine:simulation

package fusedmultiplyadd

type meters float64

var scale = 2.0
var area = scale * scale

const fixed = 2.0*3.0 + 1.0

func tick(position, velocity, dt float64, length meters, small float32, count int) float64 {
	position += velocity * dt   // want "product added without being rounded.*write float64\\(a\\*b\\)"
	position -= (velocity * dt) // want "product added without being rounded"
	position += float64(velocity * dt)
	sum := velocity*dt + position // want "product added without being rounded"
	sum = position - dt*dt        // want "product added without being rounded"
	length = length*length + 1    // want "product added without being rounded.*write meters\\(a\\*b\\)"
	small = small*small - 1       // want "product added without being rounded.*write float32\\(a\\*b\\)"
	sum += float64(velocity*dt) + float64(dt*dt)
	sum = -(velocity * dt) + position // want "product added without being rounded"
	sum = position - -(dt * dt)       // want "product added without being rounded"
	sum += -float64(velocity * dt)
	negated := -(velocity * dt)
	sum += negated            // want "negated holds a product not rounded"
	sum += -negated           // want "negated holds a product not rounded"
	sum = -(-(dt * dt)) + sum // want "product added without being rounded"
	sum = -dt*dt + sum        // want "product added without being rounded"
	whole := count*2 + 1
	sum += fixed + 2*3.0

	held := velocity * dt
	sum += held            // want "held holds a product not rounded"
	held = position + held // want "held holds a product not rounded"
	rounded := float64(velocity * dt)
	sum += rounded
	scaled := velocity
	scaled *= dt
	scaled += 1 // want "scaled holds a product not rounded"
	var declared, plain = velocity * dt, velocity
	sum += declared - plain // want "declared holds a product not rounded"
	sum += area             // want "area holds a product not rounded"
	counted := count * count
	counted += 1
	_, both := velocity*dt, dt*dt
	sum += both // want "both holds a product not rounded"
	first, second := pair()
	sum += first + second
	values := []float64{0}
	values[0] = velocity * dt
	sum += values[0]
	values[0] *= dt

	return sum + float64(length) + float64(small) + float64(whole+counted)
}

func pair() (float64, float64) {
	return 1, 2
}
