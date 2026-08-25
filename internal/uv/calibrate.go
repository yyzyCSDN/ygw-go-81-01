package uv

func (u *Unit) ValidateDose(dose int) bool {
	return dose > 0 && u.CurrentDose() >= dose
}
