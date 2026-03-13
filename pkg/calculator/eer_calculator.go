package calculator

type SubgroupEER struct {
	Count int
	EER   float64
}

type EERCalculator interface {
	CalculateWeightedEER(subgroups []SubgroupEER) float64
}

type EERCalculatorImpl struct{}

func NewEERCalculator() *EERCalculatorImpl {
	return &EERCalculatorImpl{}
}

func (c *EERCalculatorImpl) CalculateWeightedEER(subgroups []SubgroupEER) float64 {
	if len(subgroups) == 0 {
		return 0
	}

	var totalWeightedEER float64
	var totalCount int

	for _, sg := range subgroups {
		totalWeightedEER += float64(sg.Count) * sg.EER
		totalCount += sg.Count
	}

	if totalCount == 0 {
		return 0
	}

	return totalWeightedEER / float64(totalCount)
}
