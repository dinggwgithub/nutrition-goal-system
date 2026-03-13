package calculator

type NDCalculator interface {
	Calculate(tmi float64, eer float64) float64
}

type NDCalculatorImpl struct{}

func NewNDCalculator() *NDCalculatorImpl {
	return &NDCalculatorImpl{}
}

func (c *NDCalculatorImpl) Calculate(tmi float64, eer float64) float64 {
	if eer == 0 {
		return 0
	}
	return (tmi / eer) * 1000
}
