package mixer

import "github.com/gravitton/engine/driver"

const (
	// recovery is how many sample frames the limiter gives most of its reduction back over, all but
	// a third: three tenths of a second, slow enough that it does not pump with the wave it holds.
	recovery = driver.SampleRate * 3 / 10
	// released is the reduction taken as none, a ten thousandth of the sound.
	released = 1e-4
)

// limiter holds the mix within its full range: it turns both channels down at once where a frame
// would pass full, by as much as that frame needs, and back up slowly, so a loud mix keeps its
// shape where a clamp would cut its peaks flat. It leaves a mix that stays within its range as it
// is. Its zero value reduces nothing.
type limiter struct {
	reduction float32
}

// gain returns the factor of the next sample frame, whose louder channel is the peak.
func (l *limiter) gain(peak float32) float32 {
	if float32(peak*(1-l.reduction)) > 1 {
		l.reduction = 1 - 1/peak
		return 1 / peak
	}

	gain := 1 - l.reduction
	l.reduction -= l.reduction / recovery
	if l.reduction < released {
		l.reduction = 0
	}

	return gain
}
