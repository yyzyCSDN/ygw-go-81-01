package process

import "bwt/internal/model"

func (s *Service) SetDischargeStandard(standard model.DischargeStandard) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.standard == standard {
		return model.ErrStandardUnchanged
	}
	s.standard = standard
	// 标准切换后必须立即把新标准对应的剂量序列重新下发给处理单元，
	// 否则 UV 消毒侧读到的仍是旧序列，排放实测不达标。
	s.uv.ApplySequence(model.DoseSequence(standard))
	return nil
}

func (s *Service) Standard() model.DischargeStandard {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.standard
}
