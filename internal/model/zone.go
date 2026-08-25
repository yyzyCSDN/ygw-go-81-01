package model

type Zone struct {
	ID   ZoneID
	Name string
}

type ZoneRule struct {
	Zone     ZoneID
	Standard DischargeStandard
	MinFlow  float64
	MinDose  int
}

func (r ZoneRule) Allows(flow float64, dose int) bool {
	return flow >= r.MinFlow && dose >= r.MinDose
}

func StandardForZone(rules []ZoneRule, id ZoneID) (DischargeStandard, bool) {
	for _, rule := range rules {
		if rule.Zone == id {
			return rule.Standard, true
		}
	}
	return "", false
}
