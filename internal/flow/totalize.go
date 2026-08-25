package flow

type Totalizer struct {
	total   float64
	samples int64
	sum     float64
}

func (t *Totalizer) Add(value float64) {
	t.total += value
	t.samples++
	t.sum += value
}

func (t *Totalizer) Total() float64 {
	return t.total
}

func (t *Totalizer) Average() float64 {
	if t.samples == 0 {
		return 0
	}
	return t.sum / float64(t.samples)
}

func (t *Totalizer) Samples() int64 {
	return t.samples
}
