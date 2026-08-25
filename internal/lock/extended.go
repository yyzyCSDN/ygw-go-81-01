package lock

import "bwt/internal/model"

func (l *Interlock) Authorized(zone model.ZoneID, flowRate float64, dose int) bool {
	rule, ok := l.zones.Rule(zone)
	if !ok {
		return false
	}
	return rule.Allows(flowRate, dose)
}


