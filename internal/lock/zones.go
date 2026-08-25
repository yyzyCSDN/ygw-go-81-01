package lock

import "bwt/internal/model"

type ZoneTable struct {
	rules []model.ZoneRule
}

func NewZoneTable() *ZoneTable {
	return &ZoneTable{rules: make([]model.ZoneRule, 0)}
}

func (t *ZoneTable) Add(rule model.ZoneRule) {
	t.rules = append(t.rules, rule)
}

func (t *ZoneTable) Rule(zone model.ZoneID) (model.ZoneRule, bool) {
	for _, rule := range t.rules {
		if rule.Zone == zone {
			return rule, true
		}
	}
	return model.ZoneRule{}, false
}

func (t *ZoneTable) Standard(zone model.ZoneID) (model.DischargeStandard, bool) {
	return model.StandardForZone(t.rules, zone)
}

func (t *ZoneTable) Count() int {
	return len(t.rules)
}
