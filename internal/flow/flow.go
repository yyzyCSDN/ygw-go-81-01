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
	cacheValid    bool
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
	m.cacheValid = true
}

// refreshFilterState re-probes the live filter state when the cache is stale
// (e.g. after a backwash invalidation) so readers always observe the most
// recently written filter state instead of a stale "clogged" value.
func (m *Meter) refreshFilterState() {
	if m.cacheValid {
		return
	}
	if m.filterProbe != nil {
		m.filterClogged = m.filterProbe()
	}
	m.cacheValid = true
}

func (m *Meter) IsFilterClogged() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshFilterState()
	return m.filterClogged
}

// InvalidateFilterState marks the cached filter state as stale so the next
// read re-probes the live filter unit. Backwash completion calls this so the
// flow side can no longer read the pre-backwash "clogged" value.
func (m *Meter) InvalidateFilterState() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cacheValid = false
}



func (m *Meter) SetFilterClogged(clogged bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.filterClogged = clogged
	m.cacheValid = true
}

func (m *Meter) FilterClogged() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshFilterState()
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
