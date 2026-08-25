package flow

type Sampler struct {
	meter   *Meter
	window  int
	samples []float64
}

func NewSampler(meter *Meter, window int) *Sampler {
	return &Sampler{meter: meter, window: window, samples: make([]float64, 0, window)}
}

func (s *Sampler) Collect() float64 {
	value := s.meter.Current()
	if len(s.samples) == s.window {
		s.samples = s.samples[1:]
	}
	s.samples = append(s.samples, value)
	return s.Smoothed()
}

func (s *Sampler) Smoothed() float64 {
	if len(s.samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, sample := range s.samples {
		sum += sample
	}
	return sum / float64(len(s.samples))
}

func (s *Sampler) Count() int {
	return len(s.samples)
}
