package model

type DoseStep struct {
	Index int
	Power int
}

func DoseSequence(standard DischargeStandard) []DoseStep {
	if standard == StandardOpenSea {
		return []DoseStep{
			{Index: 0, Power: 40},
			{Index: 1, Power: 60},
			{Index: 2, Power: 80},
		}
	}
	return []DoseStep{
		{Index: 0, Power: 80},
		{Index: 1, Power: 90},
		{Index: 2, Power: 100},
	}
}

func TotalDose(sequence []DoseStep) int {
	total := 0
	for _, step := range sequence {
		total += step.Power
	}
	return total
}
