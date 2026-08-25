package model

type ZoneRegistry struct {
	zones map[ZoneID]Zone
}

func NewZoneRegistry() *ZoneRegistry {
	return &ZoneRegistry{zones: make(map[ZoneID]Zone)}
}

func (r *ZoneRegistry) Add(zone Zone) {
	r.zones[zone.ID] = zone
}

func (r *ZoneRegistry) Get(id ZoneID) (Zone, bool) {
	zone, ok := r.zones[id]
	return zone, ok
}

func (r *ZoneRegistry) List() []Zone {
	list := make([]Zone, 0, len(r.zones))
	for _, zone := range r.zones {
		list = append(list, zone)
	}
	return list
}

func (r *ZoneRegistry) Count() int {
	return len(r.zones)
}
