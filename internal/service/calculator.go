package service

import (
	"heterogeneous-group-nutrition/internal/domain"
	"heterogeneous-group-nutrition/internal/pkg/constants"
	"heterogeneous-group-nutrition/internal/pkg/utils"
	"math"
)

// Calculator 营养计算器接口
type Calculator interface {
	// CalculateSubgroupTMI 计算亚组TMI
	CalculateSubgroupTMI(ear, cv float64) float64

	// CalculateWeightedTMI 计算加权平均TMI
	CalculateWeightedTMI(subgroups []*domain.Subgroup, nutrientName string, cv float64) float64

	// CalculateWeightedEER 计算加权平均EER
	CalculateWeightedEER(subgroups []*domain.Subgroup) float64

	// CalculateNutrientDensity 计算营养素密度
	CalculateNutrientDensity(tmiPop, eerPop float64) float64

	// CalculateSupplyTarget 计算供应目标
	CalculateSupplyTarget(tmiPop, sf float64) float64

	// CalculateAcceptableRange 计算可接受范围
	CalculateAcceptableRange(tmiPop, supplyTarget float64) (min, max float64)

	// CheckSafety 安全性检查
	CheckSafety(supplyTargetMax float64, subgroups []*domain.Subgroup, nutrientName string) *domain.SafetyCheck

	// GetMinUL 获取所有亚组中的最小UL值
	GetMinUL(subgroups []*domain.Subgroup, nutrientName string) float64
}

// calculator 计算器实现
type calculator struct {
	acceptableRangePercent float64
	safetyMarginPercent    float64
}

// NewCalculator 创建计算器实例
func NewCalculator() Calculator {
	return &calculator{
		acceptableRangePercent: constants.AcceptableRangePercent,
		safetyMarginPercent:    constants.SafetyMarginPercent,
	}
}

// NewCalculatorWithParams 创建带参数的计算器实例
func NewCalculatorWithParams(acceptableRangePercent, safetyMarginPercent float64) Calculator {
	return &calculator{
		acceptableRangePercent: acceptableRangePercent,
		safetyMarginPercent:    safetyMarginPercent,
	}
}

// CalculateSubgroupTMI 计算亚组TMI
// TMI = EAR × (1 + 2 × CV)
func (c *calculator) CalculateSubgroupTMI(ear, cv float64) float64 {
	if ear < 0 || cv < 0 {
		return 0
	}
	return ear * (1 + 2*cv)
}

// CalculateWeightedTMI 计算加权平均TMI
func (c *calculator) CalculateWeightedTMI(subgroups []*domain.Subgroup, nutrientName string, cv float64) float64 {
	if len(subgroups) == 0 {
		return 0
	}

	var sumProduct float64
	var totalCount int

	for _, subgroup := range subgroups {
		if subgroup.Count <= 0 {
			continue
		}
		tmi := subgroup.GetNutrientTMI(nutrientName, cv)
		sumProduct += tmi * float64(subgroup.Count)
		totalCount += subgroup.Count
	}

	if totalCount == 0 {
		return 0
	}

	return sumProduct / float64(totalCount)
}

// CalculateWeightedEER 计算加权平均EER
func (c *calculator) CalculateWeightedEER(subgroups []*domain.Subgroup) float64 {
	if len(subgroups) == 0 {
		return 0
	}

	var sumProduct float64
	var totalCount int

	for _, subgroup := range subgroups {
		if subgroup.Count <= 0 {
			continue
		}
		sumProduct += subgroup.EER * float64(subgroup.Count)
		totalCount += subgroup.Count
	}

	if totalCount == 0 {
		return 0
	}

	return sumProduct / float64(totalCount)
}

// CalculateNutrientDensity 计算营养素密度
// ND = (TMI / EER) × 1000
func (c *calculator) CalculateNutrientDensity(tmiPop, eerPop float64) float64 {
	if eerPop == 0 {
		return 0
	}
	return (tmiPop / eerPop) * 1000
}

// CalculateSupplyTarget 计算供应目标
// supplyTarget = TMI × SF
func (c *calculator) CalculateSupplyTarget(tmiPop, sf float64) float64 {
	if sf <= 0 {
		sf = constants.DefaultSupplyFactor
	}
	return tmiPop * sf
}

// CalculateAcceptableRange 计算可接受范围
func (c *calculator) CalculateAcceptableRange(tmiPop, supplyTarget float64) (min, max float64) {
	max = supplyTarget * (1 + c.acceptableRangePercent)
	min = supplyTarget * (1 - c.acceptableRangePercent)

	// 确保下限不低于TMI
	if min < tmiPop {
		min = tmiPop
	}

	return min, max
}

// CheckSafety 安全性检查
func (c *calculator) CheckSafety(supplyTargetMax float64, subgroups []*domain.Subgroup, nutrientName string) *domain.SafetyCheck {
	minUL := c.GetMinUL(subgroups, nutrientName)

	if minUL <= 0 {
		// 没有UL限制，视为安全
		return &domain.SafetyCheck{
			ULViolation:  false,
			MinUL:        0,
			SafetyMargin: "safe",
		}
	}

	violation := supplyTargetMax > minUL
	status := "safe"

	if violation {
		status = "danger"
	} else {
		safetyThreshold := minUL * c.safetyMarginPercent
		if supplyTargetMax > safetyThreshold {
			status = "warning"
		}
	}

	return &domain.SafetyCheck{
		ULViolation:  violation,
		MinUL:        minUL,
		SafetyMargin: status,
	}
}

// GetMinUL 获取所有亚组中的最小UL值
func (c *calculator) GetMinUL(subgroups []*domain.Subgroup, nutrientName string) float64 {
	if len(subgroups) == 0 {
		return 0
	}

	minUL := math.MaxFloat64
	hasValidUL := false

	for _, subgroup := range subgroups {
		ul := subgroup.GetNutrientUL(nutrientName)
		if ul > 0 {
			hasValidUL = true
			if ul < minUL {
				minUL = ul
			}
		}
	}

	if !hasValidUL {
		return 0
	}

	return minUL
}

// CalculateTotalPopulation 计算总人口数
func CalculateTotalPopulation(subgroups []*domain.Subgroup) int {
	total := 0
	for _, sg := range subgroups {
		total += sg.Count
	}
	return total
}

// BuildSubgroups 从请求数据构建亚组列表
func BuildSubgroups(req *domain.CalculateRequest) []*domain.Subgroup {
	var subgroups []*domain.Subgroup

	for _, ageGroup := range req.AgeGroups {
		// 男性亚组
		if ageGroup.MaleCount > 0 {
			maleSubgroup := &domain.Subgroup{
				Age:           ageGroup.Age,
				Gender:        domain.GenderMale,
				Count:         ageGroup.MaleCount,
				ActivityLevel: domain.ActivityLevel(ageGroup.ActivityLevel),
				Nutrients:     make(map[string]*domain.NutrientStd),
			}

			// 设置营养素数据
			for name, input := range ageGroup.Nutrients {
				maleSubgroup.Nutrients[name] = &domain.NutrientStd{
					Name: name,
					EAR:  input.EAR,
					UL:   input.UL,
					Unit: input.Unit,
				}
				// 使用第一个营养素的EER作为该亚组的EER
				if maleSubgroup.EER == 0 && input.EER > 0 {
					maleSubgroup.EER = input.EER
				}
			}

			subgroups = append(subgroups, maleSubgroup)
		}

		// 女性亚组
		if ageGroup.FemaleCount > 0 {
			femaleSubgroup := &domain.Subgroup{
				Age:           ageGroup.Age,
				Gender:        domain.GenderFemale,
				Count:         ageGroup.FemaleCount,
				ActivityLevel: domain.ActivityLevel(ageGroup.ActivityLevel),
				Nutrients:     make(map[string]*domain.NutrientStd),
			}

			// 设置营养素数据
			for name, input := range ageGroup.Nutrients {
				femaleSubgroup.Nutrients[name] = &domain.NutrientStd{
					Name: name,
					EAR:  input.EAR,
					UL:   input.UL,
					Unit: input.Unit,
				}
				// 使用第一个营养素的EER作为该亚组的EER
				if femaleSubgroup.EER == 0 && input.EER > 0 {
					femaleSubgroup.EER = input.EER
				}
			}

			subgroups = append(subgroups, femaleSubgroup)
		}
	}

	return subgroups
}

// RoundResults 对计算结果进行四舍五入
func RoundResults(result *domain.CalculationResult) {
	result.EERPop = utils.RoundToTwo(result.EERPop)

	for _, nutrient := range result.Nutrients {
		nutrient.TMIPop = utils.RoundToTwo(nutrient.TMIPop)
		nutrient.NDPop = utils.RoundToTwo(nutrient.NDPop)
		nutrient.SupplyTarget = utils.RoundToTwo(nutrient.SupplyTarget)
		nutrient.AcceptableRange.Min = utils.RoundToTwo(nutrient.AcceptableRange.Min)
		nutrient.AcceptableRange.Max = utils.RoundToTwo(nutrient.AcceptableRange.Max)
	}
}
