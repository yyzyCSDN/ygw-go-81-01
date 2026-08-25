package model

import "errors"

var (
	ErrTankNotFound      = errors.New("tank not found")
	ErrTreatmentFailed   = errors.New("ballast water treatment failed")
	ErrFilterClogged     = errors.New("filter clogged")
	ErrFilterNotClogged  = errors.New("filter is not clogged")
	ErrValveTimeout      = errors.New("valve confirmation timeout")
	ErrValveNotOpen      = errors.New("valve is not open")
	ErrValveNotClosed    = errors.New("valve is not closed")
	ErrFlowBelowMinimum  = errors.New("flow below minimum")
	ErrFlowUnstable      = errors.New("flow never reached a stable minimum")
	ErrDischargeBlocked  = errors.New("discharge is interlocked")
	ErrRecordWrite       = errors.New("treatment record write failed")
	ErrAlreadyManual     = errors.New("service is already in manual mode")
	ErrManualOverride    = errors.New("manual mode overrides automatic operation")
	ErrStandardUnchanged = errors.New("discharge standard is unchanged")
)
