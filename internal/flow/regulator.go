package flow

type Regulator struct {
	meter     *Meter
	target    float64
	tolerance float64
}

func NewRegulator(meter *Meter, target, tolerance float64) *Regulator {
	return &Regulator{meter: meter, target: target, tolerance: tolerance}
}

func (r *Regulator) Target() float64 {
	return r.target
}

