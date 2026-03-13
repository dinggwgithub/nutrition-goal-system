package service

import (
	"heterogeneous-group-nutrition/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculator_CalculateSubgroupTMI(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name     string
		ear      float64
		cv       float64
		expected float64
	}{
		{"正常计算", 500, 0.10, 600},
		{"EAR为0", 0, 0.10, 0},
		{"CV为0", 500, 0, 500},
		{"不同CV", 400, 0.15, 520},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CalculateSubgroupTMI(tt.ear, tt.cv)
			assert.InDelta(t, tt.expected, result, 0.01)
		})
	}
}

func TestCalculator_CalculateWeightedTMI(t *testing.T) {
	calc := NewCalculator()

	// 创建测试亚组
	subgroups := []*domain.Subgroup{
		{
			Age:    2,
			Gender: domain.GenderMale,
			Count:  100,
			Nutrients: map[string]*domain.NutrientStd{
				"钙": {Name: "钙", EAR: 500, UL: 1500, Unit: "mg/d"},
			},
		},
		{
			Age:    2,
			Gender: domain.GenderFemale,
			Count:  100,
			Nutrients: map[string]*domain.NutrientStd{
				"钙": {Name: "钙", EAR: 500, UL: 1500, Unit: "mg/d"},
			},
		},
	}

	result := calc.CalculateWeightedTMI(subgroups, "钙", 0.10)

	// TMI = 500 * 1.2 = 600
	// 加权平均 = (600*100 + 600*100) / 200 = 600
	assert.InDelta(t, 600, result, 0.01)
}

func TestCalculator_CalculateWeightedEER(t *testing.T) {
	calc := NewCalculator()

	subgroups := []*domain.Subgroup{
		{
			Count: 100,
			EER:   1100,
		},
		{
			Count: 100,
			EER:   1000,
		},
	}

	result := calc.CalculateWeightedEER(subgroups)

	// (1100*100 + 1000*100) / 200 = 1050
	assert.InDelta(t, 1050, result, 0.01)
}

func TestCalculator_CalculateNutrientDensity(t *testing.T) {
	calc := NewCalculator()

	tests := []struct {
		name     string
		tmi      float64
		eer      float64
		expected float64
	}{
		{"正常计算", 600, 1050, 571.43},
		{"EER为0", 600, 0, 0},
		{"文档案例", 690, 1225, 563.27},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CalculateNutrientDensity(tt.tmi, tt.eer)
			assert.InDelta(t, tt.expected, result, 0.5)
		})
	}
}

func TestCalculator_CalculateSupplyTarget(t *testing.T) {
	calc := NewCalculator()

	tmi := 690.0
	sf := 1.15

	result := calc.CalculateSupplyTarget(tmi, sf)

	// 690 * 1.15 = 793.5
	assert.InDelta(t, 793.5, result, 0.01)
}

func TestCalculator_CalculateAcceptableRange(t *testing.T) {
	calc := NewCalculator()

	tmi := 690.0
	supplyTarget := 793.5

	min, max := calc.CalculateAcceptableRange(tmi, supplyTarget)

	// min = 793.5 * 0.9 = 714.15, 但应该 >= tmi (690), 所以是 714.15
	// max = 793.5 * 1.1 = 872.85
	assert.InDelta(t, 714.15, min, 0.5)
	assert.InDelta(t, 872.85, max, 0.5)
}

func TestCalculator_CheckSafety(t *testing.T) {
	calc := NewCalculator()

	subgroups := []*domain.Subgroup{
		{
			Nutrients: map[string]*domain.NutrientStd{
				"钙": {Name: "钙", EAR: 500, UL: 1500, Unit: "mg/d"},
			},
		},
	}

	tests := []struct {
		name           string
		supplyTargetMax float64
		expectedViolation bool
		expectedStatus    string
	}{
		{"安全", 800, false, "safe"},
		{"警告", 1300, false, "warning"},
		{"危险", 1600, true, "danger"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calc.CheckSafety(tt.supplyTargetMax, subgroups, "钙")
			assert.Equal(t, tt.expectedViolation, result.ULViolation)
			assert.Equal(t, tt.expectedStatus, result.SafetyMargin)
		})
	}
}

func TestCalculator_GetMinUL(t *testing.T) {
	calc := NewCalculator()

	subgroups := []*domain.Subgroup{
		{
			Nutrients: map[string]*domain.NutrientStd{
				"钙": {Name: "钙", EAR: 500, UL: 1500, Unit: "mg/d"},
			},
		},
		{
			Nutrients: map[string]*domain.NutrientStd{
				"钙": {Name: "钙", EAR: 500, UL: 2000, Unit: "mg/d"},
			},
		},
	}

	result := calc.GetMinUL(subgroups, "钙")
	assert.Equal(t, 1500.0, result)
}

// TestDocumentExample 验证文档中的案例
func TestDocumentExample(t *testing.T) {
	calc := NewCalculator()
	cv := 0.10

	// 文档案例：2-5岁混合儿童人群钙摄入目标设计
	// 8个亚组，每组100人
	subgroups := []*domain.Subgroup{
		{Age: 2, Gender: domain.GenderMale, Count: 100, EER: 1100, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 500, UL: 1500}}},
		{Age: 3, Gender: domain.GenderMale, Count: 100, EER: 1250, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 500, UL: 1500}}},
		{Age: 4, Gender: domain.GenderMale, Count: 100, EER: 1300, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 650, UL: 2000}}},
		{Age: 5, Gender: domain.GenderMale, Count: 100, EER: 1400, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 650, UL: 2000}}},
		{Age: 2, Gender: domain.GenderFemale, Count: 100, EER: 1000, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 500, UL: 1500}}},
		{Age: 3, Gender: domain.GenderFemale, Count: 100, EER: 1200, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 500, UL: 1500}}},
		{Age: 4, Gender: domain.GenderFemale, Count: 100, EER: 1250, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 650, UL: 2000}}},
		{Age: 5, Gender: domain.GenderFemale, Count: 100, EER: 1300, Nutrients: map[string]*domain.NutrientStd{"钙": {EAR: 650, UL: 2000}}},
	}

	// 计算TMI
	tmiPop := calc.CalculateWeightedTMI(subgroups, "钙", cv)
	// 文档预期：690 mg/d
	assert.InDelta(t, 690, tmiPop, 1)

	// 计算EER
	eerPop := calc.CalculateWeightedEER(subgroups)
	// 文档预期：1225 kcal/d
	assert.InDelta(t, 1225, eerPop, 1)

	// 计算营养素密度
	ndPop := calc.CalculateNutrientDensity(tmiPop, eerPop)
	// 文档预期：563 mg/1000kcal
	assert.InDelta(t, 563, ndPop, 2)

	// 计算供应目标
	supplyTarget := calc.CalculateSupplyTarget(tmiPop, 1.15)
	// 文档预期：794 mg/d
	assert.InDelta(t, 794, supplyTarget, 1)

	// 计算可接受范围
	min, max := calc.CalculateAcceptableRange(tmiPop, supplyTarget)
	// 文档预期：715 - 873 mg/d
	assert.InDelta(t, 715, min, 5)
	assert.InDelta(t, 873, max, 5)
}
