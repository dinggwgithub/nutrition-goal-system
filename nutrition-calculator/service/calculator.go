package service

import (
	"fmt"
	"nutrition-calculator/model"
)

// NutritionCalculator 营养计算器
type NutritionCalculator struct{}

// NewNutritionCalculator 创建新的营养计算器
func NewNutritionCalculator() *NutritionCalculator {
	return &NutritionCalculator{}
}

// CalculateEnergyWeightedAverage 按能量加权平均计算合并营养素密度
// 公式: 合并营养素密度 = Σ(各年龄段营养素密度 × 该年龄段能量占比)
// 其中: 能量占比 = 该年龄段能量需求 / 总能量需求
func (nc *NutritionCalculator) CalculateEnergyWeightedAverage(
	ageGroupData []model.AgeGroupNutrientData,
	weights map[string]float64,
) (*model.MergedNutrientResult, error) {
	if len(ageGroupData) == 0 {
		return nil, fmt.Errorf("年龄段数据不能为空")
	}

	// 计算总能量需求
	var totalEnergy float64
	for _, data := range ageGroupData {
		weight, exists := weights[data.AgeGroup.Name]
		if !exists {
			return nil, fmt.Errorf("未找到年龄段 %s 的权重", data.AgeGroup.Name)
		}
		if weight < 0 || weight > 1 {
			return nil, fmt.Errorf("年龄段 %s 的权重 %.2f 无效，必须在0-1之间", data.AgeGroup.Name, weight)
		}
		totalEnergy += data.AgeGroup.EnergyNeed * weight
	}

	if totalEnergy == 0 {
		return nil, fmt.Errorf("总能量需求不能为0")
	}

	// 计算能量加权平均的营养素密度
	var mergedDensity model.NutrientDensity

	for _, data := range ageGroupData {
		weight := weights[data.AgeGroup.Name]
		// 能量占比 = 该年龄段能量需求 / 总能量需求
		energyRatio := (data.AgeGroup.EnergyNeed * weight) / totalEnergy

		// 累加加权营养素密度
		mergedDensity.Protein += data.NutrientDensity.Protein * energyRatio
		mergedDensity.Fat += data.NutrientDensity.Fat * energyRatio
		mergedDensity.Carbohydrate += data.NutrientDensity.Carbohydrate * energyRatio
		mergedDensity.DietaryFiber += data.NutrientDensity.DietaryFiber * energyRatio
		mergedDensity.VitaminA += data.NutrientDensity.VitaminA * energyRatio
		mergedDensity.VitaminD += data.NutrientDensity.VitaminD * energyRatio
		mergedDensity.VitaminE += data.NutrientDensity.VitaminE * energyRatio
		mergedDensity.VitaminK += data.NutrientDensity.VitaminK * energyRatio
		mergedDensity.VitaminB1 += data.NutrientDensity.VitaminB1 * energyRatio
		mergedDensity.VitaminB2 += data.NutrientDensity.VitaminB2 * energyRatio
		mergedDensity.VitaminB6 += data.NutrientDensity.VitaminB6 * energyRatio
		mergedDensity.VitaminB12 += data.NutrientDensity.VitaminB12 * energyRatio
		mergedDensity.Niacin += data.NutrientDensity.Niacin * energyRatio
		mergedDensity.Folate += data.NutrientDensity.Folate * energyRatio
		mergedDensity.VitaminC += data.NutrientDensity.VitaminC * energyRatio
		mergedDensity.Calcium += data.NutrientDensity.Calcium * energyRatio
		mergedDensity.Phosphorus += data.NutrientDensity.Phosphorus * energyRatio
		mergedDensity.Potassium += data.NutrientDensity.Potassium * energyRatio
		mergedDensity.Sodium += data.NutrientDensity.Sodium * energyRatio
		mergedDensity.Magnesium += data.NutrientDensity.Magnesium * energyRatio
		mergedDensity.Iron += data.NutrientDensity.Iron * energyRatio
		mergedDensity.Zinc += data.NutrientDensity.Zinc * energyRatio
		mergedDensity.Iodine += data.NutrientDensity.Iodine * energyRatio
		mergedDensity.Selenium += data.NutrientDensity.Selenium * energyRatio
		mergedDensity.Copper += data.NutrientDensity.Copper * energyRatio
		mergedDensity.Manganese += data.NutrientDensity.Manganese * energyRatio
	}

	return &model.MergedNutrientResult{
		MergedNutrientDensity: mergedDensity,
		TotalEnergyNeed:       totalEnergy,
		CalculationMethod:     "能量加权平均法",
	}, nil
}

// CalculateNutritionTarget 根据合并营养素密度推导营养目标
// 公式: 每日营养素目标 = 营养素密度 × 能量目标 / 1000
func (nc *NutritionCalculator) CalculateNutritionTarget(
	mergedDensity model.NutrientDensity,
	energyTarget float64,
) (*model.NutritionTarget, error) {
	if energyTarget <= 0 {
		return nil, fmt.Errorf("能量目标必须大于0")
	}

	// 计算每日营养素目标
	factor := energyTarget / 1000.0

	dailyNutrients := model.DailyNutrients{
		Protein:       round(mergedDensity.Protein * factor),
		Fat:           round(mergedDensity.Fat * factor),
		Carbohydrate:  round(mergedDensity.Carbohydrate * factor),
		DietaryFiber:  round(mergedDensity.DietaryFiber * factor),
		VitaminA:      round(mergedDensity.VitaminA * factor),
		VitaminD:      round(mergedDensity.VitaminD * factor),
		VitaminE:      round(mergedDensity.VitaminE * factor),
		VitaminK:      round(mergedDensity.VitaminK * factor),
		VitaminB1:     round(mergedDensity.VitaminB1 * factor),
		VitaminB2:     round(mergedDensity.VitaminB2 * factor),
		VitaminB6:     round(mergedDensity.VitaminB6 * factor),
		VitaminB12:    round(mergedDensity.VitaminB12 * factor),
		Niacin:        round(mergedDensity.Niacin * factor),
		Folate:        round(mergedDensity.Folate * factor),
		VitaminC:      round(mergedDensity.VitaminC * factor),
		Calcium:       round(mergedDensity.Calcium * factor),
		Phosphorus:    round(mergedDensity.Phosphorus * factor),
		Potassium:     round(mergedDensity.Potassium * factor),
		Sodium:        round(mergedDensity.Sodium * factor),
		Magnesium:     round(mergedDensity.Magnesium * factor),
		Iron:          round(mergedDensity.Iron * factor),
		Zinc:          round(mergedDensity.Zinc * factor),
		Iodine:        round(mergedDensity.Iodine * factor),
		Selenium:      round(mergedDensity.Selenium * factor),
		Copper:        round(mergedDensity.Copper * factor),
		Manganese:     round(mergedDensity.Manganese * factor),
	}

	return &model.NutritionTarget{
		AgeGroup:        "2-5岁合并",
		EnergyTarget:    energyTarget,
		NutrientDensity: mergedDensity,
		DailyNutrients:  dailyNutrients,
	}, nil
}

// Calculate25AgeGroupMerged 计算2-5岁合并营养目标（使用默认权重）
// 默认假设2-3岁和4-5岁各占50%
func (nc *NutritionCalculator) Calculate25AgeGroupMerged() (*model.NutritionTarget, error) {
	// 获取标准数据
	standardData := model.GetStandardAgeGroupData()

	// 默认权重：各年龄段各占50%
	weights := map[string]float64{
		"2-3岁": 0.5,
		"4-5岁": 0.5,
	}

	// 计算合并营养素密度
	mergedResult, err := nc.CalculateEnergyWeightedAverage(standardData, weights)
	if err != nil {
		return nil, err
	}

	// 推导营养目标
	target, err := nc.CalculateNutritionTarget(
		mergedResult.MergedNutrientDensity,
		mergedResult.TotalEnergyNeed,
	)
	if err != nil {
		return nil, err
	}

	return target, nil
}

// round 四舍五入到2位小数
func round(value float64) float64 {
	return float64(int(value*100+0.5)) / 100
}
