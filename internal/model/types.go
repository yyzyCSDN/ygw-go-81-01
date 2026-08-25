package model

type TankID string

type ValveID string

type ZoneID string

type TankState string

const (
	TankPending     TankState = "pending"
	TankInjecting   TankState = "injecting"
	TankTreating    TankState = "treating"
	TankTreated     TankState = "treated"
	TankDischarging TankState = "discharging"
	TankError       TankState = "error"
)

type ProcessPhase string

const (
	PhaseIdle        ProcessPhase = "idle"
	PhaseInjecting   ProcessPhase = "injecting"
	PhaseTreating    ProcessPhase = "treating"
	PhaseDischarging ProcessPhase = "discharging"
)

type FilterState string

const (
	FilterOnline      FilterState = "online"
	FilterClogged     FilterState = "clogged"
	FilterBackwashing FilterState = "backwashing"
)

type ValveState string

const (
	ValveClosed  ValveState = "closed"
	ValveOpening ValveState = "opening"
	ValveOpen    ValveState = "open"
	ValveClosing ValveState = "closing"
)

type ValvePosition string

const (
	PositionClosed ValvePosition = "closed"
	PositionOpen   ValvePosition = "open"
)

type InterlockState string

const (
	InterlockFree     InterlockState = "free"
	InterlockLocked   InterlockState = "locked"
	InterlockReleased InterlockState = "released"
)

type DischargeStandard string

const (
	StandardNearCoast DischargeStandard = "near-coast"
	StandardOpenSea   DischargeStandard = "open-sea"
)
