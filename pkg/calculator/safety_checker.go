package calculator

type SafetyCheckResult struct {
	Passed  bool
	Message string
}

type SafetyChecker interface {
	Check(supplyMax float64, ul float64) SafetyCheckResult
}

type SafetyCheckerImpl struct{}

func NewSafetyChecker() *SafetyCheckerImpl {
	return &SafetyCheckerImpl{}
}

func (c *SafetyCheckerImpl) Check(supplyMax float64, ul float64) SafetyCheckResult {
	if ul == 0 {
		return SafetyCheckResult{
			Passed:  true,
			Message: "通过（无UL数据）",
		}
	}

	if supplyMax < ul*0.8 {
		return SafetyCheckResult{
			Passed:  true,
			Message: "通过",
		}
	}

	if supplyMax < ul {
		return SafetyCheckResult{
			Passed:  true,
			Message: "通过（接近UL上限，建议关注）",
		}
	}

	return SafetyCheckResult{
		Passed:  false,
		Message: "警告：超过UL上限",
	}
}
