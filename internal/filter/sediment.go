package filter

type SedimentTracker struct {
	buildup float64
	rate    float64
}

func NewSedimentTracker(rate float64) *SedimentTracker {
	return &SedimentTracker{rate: rate}
}

func (t *SedimentTracker) Record(pressure float64) {
	t.buildup += pressure * t.rate
}

func (t *SedimentTracker) Buildup() float64 {
	return t.buildup
}

func (t *SedimentTracker) Reset() {
	t.buildup = 0
}
