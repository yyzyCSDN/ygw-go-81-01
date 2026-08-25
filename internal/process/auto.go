package process


func (s *Service) AutoTick() error {
	return s.dispatchPending()
}
