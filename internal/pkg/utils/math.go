package utils

import "math"

// Round 四舍五入到指定小数位
func Round(value float64, decimalPlaces int) float64 {
	multiplier := math.Pow(10, float64(decimalPlaces))
	return math.Round(value*multiplier) / multiplier
}

// RoundToTwo 四舍五入到2位小数
func RoundToTwo(value float64) float64 {
	return Round(value, 2)
}

// CalculateTMI 计算靶平均摄入量
// TMI = EAR × (1 + 2 × CV)
func CalculateTMI(ear, cv float64) float64 {
	return ear * (1 + 2*cv)
}

// CalculateWeightedAverage 计算加权平均值
// weightedAvg = Σ(value_i × weight_i) / Σ(weight_i)
func CalculateWeightedAverage(values []float64, weights []int) float64 {
	if len(values) != len(weights) || len(values) == 0 {
		return 0
	}

	var sumProduct float64
	var sumWeight int

	for i := range values {
		sumProduct += values[i] * float64(weights[i])
		sumWeight += weights[i]
	}

	if sumWeight == 0 {
		return 0
	}

	return sumProduct / float64(sumWeight)
}

// CalculateNutrientDensity 计算营养素密度
// ND = (TMI / EER) × 1000
func CalculateNutrientDensity(tmi, eer float64) float64 {
	if eer == 0 {
		return 0
	}
	return (tmi / eer) * 1000
}

// CalculateSupplyTarget 计算供应目标
// supplyTarget = TMI × SF
func CalculateSupplyTarget(tmi, supplyFactor float64) float64 {
	return tmi * supplyFactor
}

// CalculateAcceptableRange 计算可接受范围
// range = [supplyTarget × (1 - percent), supplyTarget × (1 + percent)]
// 但下限不能低于TMI
func CalculateAcceptableRange(tmi, supplyTarget, percent float64) (min, max float64) {
	max = supplyTarget * (1 + percent)
	min = supplyTarget * (1 - percent)

	// 确保下限不低于TMI
	if min < tmi {
		min = tmi
	}

	return min, max
}

// CheckULSafety 检查UL安全性
// 返回是否超过安全边界，以及安全状态
func CheckULSafety(supplyTargetMax, minUL float64) (violation bool, status string) {
	if minUL <= 0 {
		// 没有UL限制，视为安全
		return false, "safe"
	}

	safetyThreshold := minUL * SafetyMarginPercent

	if supplyTargetMax > minUL {
		return true, "danger"
	}

	if supplyTargetMax > safetyThreshold {
		return false, "warning"
	}

	return false, "safe"
}

// SafetyMarginPercent 安全边界百分比
const SafetyMarginPercent = 0.80
