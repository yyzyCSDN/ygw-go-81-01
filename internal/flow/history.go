package flow

type FlowHistory struct {
	samples  []float64
	capacity int
}

func NewFlowHistory(capacity int) *FlowHistory {
	return &FlowHistory{capacity: capacity, samples: make([]float64, 0, capacity)}
}

func (h *FlowHistory) Record(value float64) {
	if len(h.samples) == h.capacity {
		h.samples = h.samples[1:]
	}
	h.samples = append(h.samples, value)
}



func (h *FlowHistory) Peak() float64 {
	peak := 0.0
	for _, sample := range h.samples {
		if sample > peak {
			peak = sample
		}
	}
	return peak
}

func (h *FlowHistory) Count() int {
	return len(h.samples)
}
