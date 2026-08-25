package flow

import (
	"sync"
)

type Meter struct {
	mu            sync.Mutex
	current       float64
	minRequired   float64
	filterClogged bool
	filterProbe   func() bool
	totalizer     *Totalizer
	history       *FlowHistory
}

func NewMeter(minRequired float64) *Meter {
	return &Meter{
		minRequired: minRequired,
		totalizer:   &Totalizer{},
		history:     NewFlowHistory(64),
	}
}

func (m *Meter) SetFlow(value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current = value
	m.totalizer.Add(value)
	m.history.Record(value)
}

func (m *Meter) Current() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

func (m *Meter) Minimum() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.minRequired
}

func (m *Meter) BindFilterProbe(probe func() bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.filterProbe = probe
	m.filterClogged = probe()
}

func (m *Meter) IsFilterClogged() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.filterClogged
}

func (m *Meter) InvalidateFilterState() {
	m.refreshFilterState()
}

func (m *Meter) refreshFilterState() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.filterProbe != nil {
		m.filterClogged = m.filterProbe()
	}
}

func (m *Meter) SetFilterClogged(clogged bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.filterClogged = clogged
}

func (m *Meter) FilterClogged() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.filterClogged
}

func (m *Meter) AtOrAboveMinimum() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current >= m.minRequired
}





func (m *Meter) Total() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.totalizer.Total()
}

func (m *Meter) AverageRate() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.totalizer.Average()
}

func (m *Meter) Samples() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.totalizer.Samples()
}



func (m *Meter) PeakFlow() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.history.Peak()
}
