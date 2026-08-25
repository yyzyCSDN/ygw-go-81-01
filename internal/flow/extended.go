package flow

func (m *Meter) SetMinimum(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.minRequired = value
}




