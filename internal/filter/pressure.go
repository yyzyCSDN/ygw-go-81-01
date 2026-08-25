package filter

type PressureHistory struct {
	samples  []float64
	capacity int
	total    float64
}

func NewPressureHistory(capacity int) *PressureHistory {
	return &PressureHistory{capacity: capacity, samples: make([]float64, 0, capacity)}
}

func (h *PressureHistory) Record(value float64) {
	if len(h.samples) == h.capacity {
		h.total -= h.samples[0]
		h.samples = h.samples[1:]
	}
	h.samples = append(h.samples, value)
	h.total += value
}

func (h *PressureHistory) Average() float64 {
	if len(h.samples) == 0 {
		return 0
	}
	return h.total / float64(len(h.samples))
}

func (h *PressureHistory) Max() float64 {
	value := 0.0
	for _, sample := range h.samples {
		if sample > value {
			value = sample
		}
	}
	return value
}

func (h *PressureHistory) Latest() float64 {
	if len(h.samples) == 0 {
		return 0
	}
	return h.samples[len(h.samples)-1]
}

func (h *PressureHistory) Count() int {
	return len(h.samples)
}
