package calculator

type SubgroupTMI struct {
	Count int
	TMI   float64
}

type TMICalculator interface {
	CalculateSubgroupTMI(ear float64, cv float64) float64
	CalculateWeightedTMI(subgroups []SubgroupTMI) float64
}

type TMICalculatorImpl struct{}

func NewTMICalculator() *TMICalculatorImpl {
	return &TMICalculatorImpl{}
}

func (c *TMICalculatorImpl) CalculateSubgroupTMI(ear float64, cv float64) float64 {
	return ear * (1 + 2*cv)
}

func (c *TMICalculatorImpl) CalculateWeightedTMI(subgroups []SubgroupTMI) float64 {
	if len(subgroups) == 0 {
		return 0
	}

	var totalWeightedTMI float64
	var totalCount int

	for _, sg := range subgroups {
		totalWeightedTMI += float64(sg.Count) * sg.TMI
		totalCount += sg.Count
	}

	if totalCount == 0 {
		return 0
	}

	return totalWeightedTMI / float64(totalCount)
}
