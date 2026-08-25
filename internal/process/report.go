package process

import "bwt/internal/model"

type SystemReport struct {
	Standard        model.DischargeStandard
	Auto            bool
	Manual          bool
	Tanks           map[model.TankID]model.Tank
	FilterClogged   bool
	FilterPressure  float64
	FilterBackwash  int
	UVIntensity     float64
	UVNeedsLamp     bool
	UVDose          int
	FlowCurrent     float64
	FlowTotal       float64
	FlowAverage     float64
	ValveState      model.ValveState
	ValveOpenCycles int
	ValveTimeouts   int
	LockState       model.InterlockState
	ZoneCount       int
	RecordEntries   int
	QueueSize       int
	SampledFlow     float64
	ValveCount      int
	FilterThreshold float64
	SedimentBuildup float64
	RegulatorTarget float64
	ManifoldDischarge model.ValveState
	UVApplied        int
	PendingCount     int
	FlowPeak         float64
}

func (s *Service) Report() SystemReport {
	snapshot := s.store.Snapshot()
	diagnostics := s.valves.Diagnostics("discharge-main")
	return SystemReport{
		Standard:        s.Standard(),
		Auto:            s.IsAuto(),
		Manual:          s.IsManual(),
		Tanks:           snapshot.Tanks,
		FilterClogged:   s.filter.IsClogged(),
		FilterPressure:  s.filter.DifferentialPressure(),
		FilterBackwash:  s.filter.BackwashCount(),
		UVIntensity:     s.uv.Health().Intensity(),
		UVNeedsLamp:     s.uv.Health().NeedsReplacement(),
		UVDose:          s.uv.CurrentDose(),
		FlowCurrent:     s.flow.Current(),
		FlowTotal:       s.flow.Total(),
		FlowAverage:     s.flow.AverageRate(),
		ValveState:      s.valves.State("discharge-main"),
		ValveOpenCycles: diagnostics.OpenCycles(),
		ValveTimeouts:   diagnostics.Timeouts(),
		LockState:       s.lock.State(),
		ZoneCount:       s.lock.ZoneCount(),
		RecordEntries:   s.record.Count(),
		QueueSize:       s.queue.Size(),
		SampledFlow:     s.sampler.Collect(),
		ValveCount:      s.valves.ValveCount(),
		FilterThreshold: s.filter.ClogThreshold(),
		SedimentBuildup: s.filter.Sediment().Buildup(),
		RegulatorTarget: s.regulator.Target(),
		ManifoldDischarge: s.manifold.DischargeState(),
		UVApplied:         s.uv.Applied(),
		PendingCount:      s.Monitor().PendingCount(),
		FlowPeak:          s.flow.PeakFlow(),
	}
}
