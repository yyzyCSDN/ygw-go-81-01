package process

import (
	"fmt"
	"sync"

	"bwt/internal/filter"
	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/model"
	"bwt/internal/record"
	"bwt/internal/uv"
	"bwt/internal/valve"
)

type Options struct {
	Filter *filter.Unit
	UV     *uv.Unit
	Flow   *flow.Meter
	Valves *valve.Controller
	Lock   *lock.Interlock
	Record *record.Journal
	Store  *TankStore
}

type Service struct {
	mu       sync.Mutex
	store    *TankStore
	filter   *filter.Unit
	uv       *uv.Unit
	flow     *flow.Meter
	valves   *valve.Controller
	lock     *lock.Interlock
	record   *record.Journal
	auto     bool
	manual   bool
	standard model.DischargeStandard
	last     model.TankSnapshot
	queue    *lock.DischargeQueue
	watch    *filter.Watch
	sampler  *flow.Sampler
	zones    *model.ZoneRegistry
	regulator *flow.Regulator
	manifold  *valve.Manifold
	monitor   *Monitor
}

func NewService(opts Options) *Service {
	service := &Service{
		store:    opts.Store,
		filter:   opts.Filter,
		uv:       opts.UV,
		flow:     opts.Flow,
		valves:   opts.Valves,
		lock:     opts.Lock,
		record:   opts.Record,
		auto:     true,
		standard: model.StandardNearCoast,
		queue:    lock.NewDischargeQueue(),
		watch:    filter.NewWatch(opts.Filter, 0.5),
		sampler:  flow.NewSampler(opts.Flow, 8),
		zones:    model.NewZoneRegistry(),
		regulator: flow.NewRegulator(opts.Flow, opts.Flow.Minimum(), 5),
		manifold:  valve.NewManifold(opts.Valves, "injection-main", "discharge-main"),
	}
	service.monitor = NewMonitor(service)
	return service
}

func (s *Service) Regulator() *flow.Regulator {
	return s.regulator
}

func (s *Service) Manifold() *valve.Manifold {
	return s.manifold
}

func (s *Service) Monitor() *Monitor {
	return s.monitor
}

func (s *Service) RegisterTank(id model.TankID, volume float64) *model.Tank {
	tank := s.store.Register(id, volume)
	s.last = s.store.Snapshot()
	return tank
}

func (s *Service) TankStatus(id model.TankID) model.TankState {
	tank, err := s.LookupTank(id)
	if err != nil {
		return model.TankPending
	}
	return tank.State
}

func (s *Service) LookupTank(id model.TankID) (*model.Tank, error) {
	tank := s.store.Get(id)
	if tank == nil {
		s.recordFailure(id, model.ErrTankNotFound)
		return nil, model.ErrTankNotFound
	}
	return tank, nil
}

func (s *Service) TankOrEmpty(id model.TankID) *model.Tank {
	tank := s.store.Get(id)
	if tank == nil {
		return &model.Tank{ID: id, State: model.TankPending, Phase: model.PhaseIdle}
	}
	return tank
}

func (s *Service) Phase(id model.TankID) model.ProcessPhase {
	return s.TankOrEmpty(id).Phase
}

func (s *Service) Snapshot() model.TankSnapshot {
	return s.store.Snapshot()
}

func (s *Service) Treat(id model.TankID) error {
	tank := s.store.Get(id)
	if tank == nil {
		return model.ErrTankNotFound
	}
	for attempt := 1; attempt <= 3; attempt++ {
		err := s.startTreatment(tank)
		if err == nil {
			break
		}
		if attempt < 3 {
			continue
		}
		s.store.SetState(id, model.TankError, model.PhaseIdle)
		if lockErr := s.lock.BlockDischarge(id); lockErr != nil {
			return fmt.Errorf("block discharge tank %s: %w", id, lockErr)
		}
		s.recordFailure(id, err)
		return fmt.Errorf("treat tank %s: %w", id, err)
	}
	s.store.SetState(id, model.TankTreated, model.PhaseIdle)
	if err := s.lock.MarkTreated(id); err != nil {
		return fmt.Errorf("mark treated tank %s: %w", id, err)
	}
	s.appendRecord(id, model.PhaseTreating)
	return nil
}

func (s *Service) startTreatment(tank *model.Tank) error {
	if err := s.uv.Start(); err != nil {
		return err
	}
	if s.filter.IsClogged() {
		return model.ErrFilterClogged
	}
	s.uv.Treat(tank.Volume)
	if !s.flow.AtOrAboveMinimum() {
		return model.ErrFlowBelowMinimum
	}
	return nil
}

func (s *Service) Discharge(id model.TankID) error {
	tank, err := s.LookupTank(id)
	if err != nil {
		return err
	}
	if err := s.lock.RequestDischarge(id, contextBackground()); err != nil {
		return err
	}
	if err := s.valves.OpenDischarge(tank, contextBackground()); err != nil {
		return err
	}
	s.store.SetState(id, model.TankDischarging, model.PhaseDischarging)
	s.appendRecord(id, model.PhaseDischarging)
	return nil
}

func (s *Service) recordFailure(id model.TankID, err error) {
	_ = s.record.Append(record.NewEntry(id, model.PhaseIdle))
}

func (s *Service) appendRecord(id model.TankID, phase model.ProcessPhase) {
	_ = s.record.Append(record.NewEntry(id, phase))
}

func (s *Service) IsManual() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.manual
}

func (s *Service) IsAuto() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.auto
}




