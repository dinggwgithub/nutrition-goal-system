package service

import (
	"context"
	"heterogeneous-group-nutrition/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNutritionService_CalculateNutritionTargets(t *testing.T) {
	svc := NewNutritionService()
	ctx := context.Background()

	req := &domain.CalculateRequest{
		CVIntake:     0.10,
		SupplyFactor: 1.15,
		AgeGroups: []domain.AgeGroupData{
			{
				Age:           2,
				MaleCount:     100,
				FemaleCount:   100,
				ActivityLevel: 2,
				Nutrients: map[string]domain.NutrientInput{
					"钙":     {EAR: 400, EER: 1050, UL: 1500, Unit: "mg/d"},
					"铁":     {EAR: 7, EER: 1050, UL: 25, Unit: "mg/d"},
					"锌":     {EAR: 3.2, EER: 1050, UL: 9, Unit: "mg/d"},
					"碘":     {EAR: 65, EER: 1050, UL: 200, Unit: "μg/d"},
					"维生素A":  {EAR: 250, EER: 1050, UL: 700, Unit: "μgRAE/d"},
					"维生素C":  {EAR: 35, EER: 1050, UL: 400, Unit: "mg/d"},
					"维生素E":  {EAR: 0, EER: 1050, UL: 150, Unit: "mgα-TE/d"},
					"维生素B1": {EAR: 0.5, EER: 1050, UL: 0, Unit: "mg/d"},
					"维生素B2": {EAR: 0.6, EER: 1050, UL: 0, Unit: "mg/d"},
					"叶酸":    {EAR: 130, EER: 1050, UL: 300, Unit: "μgDFE/d"},
					"尼克酸":   {EAR: 5, EER: 1050, UL: 11, Unit: "mgNE/d"},
				},
			},
		},
	}

	result, err := svc.CalculateNutritionTargets(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 200, result.TotalPopulation)
	assert.Equal(t, 0.10, result.CVIntake)
	assert.Equal(t, 1.15, result.SupplyFactor)
	assert.Len(t, result.Nutrients, 11)
	assert.Len(t, result.Subgroups, 2)

	// 验证钙的计算结果
	var calciumResult *domain.NutrientResult
	for _, n := range result.Nutrients {
		if n.Name == "钙" {
			calciumResult = n
			break
		}
	}
	assert.NotNil(t, calciumResult)
	assert.Equal(t, "mg/d", calciumResult.Unit)
	assert.True(t, calciumResult.TMIPop > 0)
	assert.True(t, calciumResult.NDPop > 0)
	assert.True(t, calciumResult.SupplyTarget > 0)
	assert.NotNil(t, calciumResult.AcceptableRange)
	assert.NotNil(t, calciumResult.SafetyCheck)
}

func TestNutritionService_ValidateRequest(t *testing.T) {
	svc := NewNutritionService()

	tests := []struct {
		name    string
		req     *domain.CalculateRequest
		wantErr bool
	}{
		{
			name: "有效请求",
			req: &domain.CalculateRequest{
				CVIntake:     0.10,
				SupplyFactor: 1.15,
				AgeGroups: []domain.AgeGroupData{
					{
						Age:           2,
						MaleCount:     100,
						FemaleCount:   100,
						ActivityLevel: 2,
						Nutrients:     createValidNutrients(),
					},
				},
			},
			wantErr: false,
		},
		{
			name: "CV超出范围",
			req: &domain.CalculateRequest{
				CVIntake:     0.6,
				SupplyFactor: 1.15,
				AgeGroups: []domain.AgeGroupData{
					{
						Age:           2,
						MaleCount:     100,
						FemaleCount:   100,
						ActivityLevel: 2,
						Nutrients:     createValidNutrients(),
					},
				},
			},
			wantErr: true,
		},
		{
			name: "供应系数超出范围",
			req: &domain.CalculateRequest{
				CVIntake:     0.10,
				SupplyFactor: 2.5,
				AgeGroups: []domain.AgeGroupData{
					{
						Age:           2,
						MaleCount:     100,
						FemaleCount:   100,
						ActivityLevel: 2,
						Nutrients:     createValidNutrients(),
					},
				},
			},
			wantErr: true,
		},
		{
			name: "人数为0",
			req: &domain.CalculateRequest{
				CVIntake:     0.10,
				SupplyFactor: 1.15,
				AgeGroups: []domain.AgeGroupData{
					{
						Age:           2,
						MaleCount:     0,
						FemaleCount:   0,
						ActivityLevel: 2,
						Nutrients:     createValidNutrients(),
					},
				},
			},
			wantErr: true,
		},
		{
			name: "缺少营养素",
			req: &domain.CalculateRequest{
				CVIntake:     0.10,
				SupplyFactor: 1.15,
				AgeGroups: []domain.AgeGroupData{
					{
						Age:           2,
						MaleCount:     100,
						FemaleCount:   100,
						ActivityLevel: 2,
						Nutrients: map[string]domain.NutrientInput{
							"钙": {EAR: 400, EER: 1050, UL: 1500, Unit: "mg/d"},
						},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.ValidateRequest(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNutritionService_GetSupportedNutrients(t *testing.T) {
	svc := NewNutritionService()
	nutrients := svc.GetSupportedNutrients()

	assert.Len(t, nutrients, 11)
	assert.Contains(t, nutrients, "钙")
	assert.Contains(t, nutrients, "铁")
	assert.Contains(t, nutrients, "维生素A")
}

// TestFullCalculation 完整计算测试 - 使用文档案例数据
func TestFullCalculation(t *testing.T) {
	svc := NewNutritionService()
	ctx := context.Background()

	// 使用文档案例中的数据：2-5岁混合儿童人群
	// 文档案例中的基础数据表：
	// 男生2岁：100人，钙EAR=500，EER=1100
	// 男生3岁：100人，钙EAR=500，EER=1250
	// 男生4岁：100人，钙EAR=650，EER=1300
	// 男生5岁：100人，钙EAR=650，EER=1400
	// 女生2岁：100人，钙EAR=500，EER=1000
	// 女生3岁：100人，钙EAR=500，EER=1200
	// 女生4岁：100人，钙EAR=650，EER=1250
	// 女生5岁：100人，钙EAR=650，EER=1300
	req := &domain.CalculateRequest{
		CVIntake:     0.10,
		SupplyFactor: 1.15,
		AgeGroups: []domain.AgeGroupData{
			{
				Age:           2,
				MaleCount:     100,
				FemaleCount:   100,
				ActivityLevel: 2,
				Nutrients:     createDocumentAge2Nutrients(),
			},
			{
				Age:           3,
				MaleCount:     100,
				FemaleCount:   100,
				ActivityLevel: 2,
				Nutrients:     createDocumentAge3Nutrients(),
			},
			{
				Age:           4,
				MaleCount:     100,
				FemaleCount:   100,
				ActivityLevel: 2,
				Nutrients:     createDocumentAge4Nutrients(),
			},
			{
				Age:           5,
				MaleCount:     100,
				FemaleCount:   100,
				ActivityLevel: 2,
				Nutrients:     createDocumentAge5Nutrients(),
			},
		},
	}

	result, err := svc.CalculateNutritionTargets(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 800, result.TotalPopulation)
	assert.Len(t, result.Nutrients, 11)
	assert.Len(t, result.Subgroups, 8)

	// 验证钙的计算结果与文档案例一致
	var calciumResult *domain.NutrientResult
	for _, n := range result.Nutrients {
		if n.Name == "钙" {
			calciumResult = n
			break
		}
	}

	assert.NotNil(t, calciumResult)
	// 文档案例预期值：
	// TMI = 690 mg/d
	// ND = 563 mg/1000kcal
	// SupplyTarget = 794 mg/d
	// Range = 715 - 873 mg/d
	assert.InDelta(t, 690, calciumResult.TMIPop, 5)
	assert.InDelta(t, 563, calciumResult.NDPop, 5)
	assert.InDelta(t, 794, calciumResult.SupplyTarget, 5)
	assert.InDelta(t, 715, calciumResult.AcceptableRange.Min, 10)
	assert.InDelta(t, 873, calciumResult.AcceptableRange.Max, 10)
	assert.False(t, calciumResult.SafetyCheck.ULViolation)
}

// 辅助函数 - 标准营养素数据
func createValidNutrients() map[string]domain.NutrientInput {
	return map[string]domain.NutrientInput{
		"钙":     {EAR: 400, EER: 1050, UL: 1500, Unit: "mg/d"},
		"铁":     {EAR: 7, EER: 1050, UL: 25, Unit: "mg/d"},
		"锌":     {EAR: 3.2, EER: 1050, UL: 9, Unit: "mg/d"},
		"碘":     {EAR: 65, EER: 1050, UL: 200, Unit: "μg/d"},
		"维生素A":  {EAR: 250, EER: 1050, UL: 700, Unit: "μgRAE/d"},
		"维生素C":  {EAR: 35, EER: 1050, UL: 400, Unit: "mg/d"},
		"维生素E":  {EAR: 0, EER: 1050, UL: 150, Unit: "mgα-TE/d"},
		"维生素B1": {EAR: 0.5, EER: 1050, UL: 0, Unit: "mg/d"},
		"维生素B2": {EAR: 0.6, EER: 1050, UL: 0, Unit: "mg/d"},
		"叶酸":    {EAR: 130, EER: 1050, UL: 300, Unit: "μgDFE/d"},
		"尼克酸":   {EAR: 5, EER: 1050, UL: 11, Unit: "mgNE/d"},
	}
}

// 文档案例数据 - 2岁
func createDocumentAge2Nutrients() map[string]domain.NutrientInput {
	return map[string]domain.NutrientInput{
		"钙":     {EAR: 500, EER: 1050, UL: 1500, Unit: "mg/d"}, // 男生EER=1100, 女生EER=1000, 平均=1050
		"铁":     {EAR: 7, EER: 1050, UL: 25, Unit: "mg/d"},
		"锌":     {EAR: 3.2, EER: 1050, UL: 9, Unit: "mg/d"},
		"碘":     {EAR: 65, EER: 1050, UL: 200, Unit: "μg/d"},
		"维生素A":  {EAR: 250, EER: 1050, UL: 700, Unit: "μgRAE/d"},
		"维生素C":  {EAR: 35, EER: 1050, UL: 400, Unit: "mg/d"},
		"维生素E":  {EAR: 0, EER: 1050, UL: 150, Unit: "mgα-TE/d"},
		"维生素B1": {EAR: 0.5, EER: 1050, UL: 0, Unit: "mg/d"},
		"维生素B2": {EAR: 0.6, EER: 1050, UL: 0, Unit: "mg/d"},
		"叶酸":    {EAR: 130, EER: 1050, UL: 300, Unit: "μgDFE/d"},
		"尼克酸":   {EAR: 5, EER: 1050, UL: 11, Unit: "mgNE/d"},
	}
}

// 文档案例数据 - 3岁
func createDocumentAge3Nutrients() map[string]domain.NutrientInput {
	return map[string]domain.NutrientInput{
		"钙":     {EAR: 500, EER: 1225, UL: 1500, Unit: "mg/d"}, // 男生EER=1250, 女生EER=1200, 平均=1225
		"铁":     {EAR: 7, EER: 1225, UL: 25, Unit: "mg/d"},
		"锌":     {EAR: 3.2, EER: 1225, UL: 9, Unit: "mg/d"},
		"碘":     {EAR: 65, EER: 1225, UL: 200, Unit: "μg/d"},
		"维生素A":  {EAR: 250, EER: 1225, UL: 700, Unit: "μgRAE/d"},
		"维生素C":  {EAR: 35, EER: 1225, UL: 400, Unit: "mg/d"},
		"维生素E":  {EAR: 0, EER: 1225, UL: 150, Unit: "mgα-TE/d"},
		"维生素B1": {EAR: 0.5, EER: 1225, UL: 0, Unit: "mg/d"},
		"维生素B2": {EAR: 0.6, EER: 1225, UL: 0, Unit: "mg/d"},
		"叶酸":    {EAR: 130, EER: 1225, UL: 300, Unit: "μgDFE/d"},
		"尼克酸":   {EAR: 5, EER: 1225, UL: 11, Unit: "mgNE/d"},
	}
}

// 文档案例数据 - 4岁
func createDocumentAge4Nutrients() map[string]domain.NutrientInput {
	return map[string]domain.NutrientInput{
		"钙":     {EAR: 650, EER: 1275, UL: 2000, Unit: "mg/d"}, // 男生EER=1300, 女生EER=1250, 平均=1275
		"铁":     {EAR: 7, EER: 1275, UL: 30, Unit: "mg/d"},
		"锌":     {EAR: 4.6, EER: 1275, UL: 13, Unit: "mg/d"},
		"碘":     {EAR: 65, EER: 1275, UL: 200, Unit: "μg/d"},
		"维生素A":  {EAR: 280, EER: 1275, UL: 1000, Unit: "μgRAE/d"},
		"维生素C":  {EAR: 40, EER: 1275, UL: 600, Unit: "mg/d"},
		"维生素E":  {EAR: 0, EER: 1275, UL: 200, Unit: "mgα-TE/d"},
		"维生素B1": {EAR: 0.7, EER: 1275, UL: 0, Unit: "mg/d"},
		"维生素B2": {EAR: 0.7, EER: 1275, UL: 0, Unit: "mg/d"},
		"叶酸":    {EAR: 160, EER: 1275, UL: 400, Unit: "μgDFE/d"},
		"尼克酸":   {EAR: 6, EER: 1275, UL: 15, Unit: "mgNE/d"},
	}
}

// 文档案例数据 - 5岁
func createDocumentAge5Nutrients() map[string]domain.NutrientInput {
	return map[string]domain.NutrientInput{
		"钙":     {EAR: 650, EER: 1350, UL: 2000, Unit: "mg/d"}, // 男生EER=1400, 女生EER=1300, 平均=1350
		"铁":     {EAR: 7, EER: 1350, UL: 30, Unit: "mg/d"},
		"锌":     {EAR: 4.6, EER: 1350, UL: 13, Unit: "mg/d"},
		"碘":     {EAR: 65, EER: 1350, UL: 200, Unit: "μg/d"},
		"维生素A":  {EAR: 280, EER: 1350, UL: 1000, Unit: "μgRAE/d"},
		"维生素C":  {EAR: 40, EER: 1350, UL: 600, Unit: "mg/d"},
		"维生素E":  {EAR: 0, EER: 1350, UL: 200, Unit: "mgα-TE/d"},
		"维生素B1": {EAR: 0.7, EER: 1350, UL: 0, Unit: "mg/d"},
		"维生素B2": {EAR: 0.7, EER: 1350, UL: 0, Unit: "mg/d"},
		"叶酸":    {EAR: 160, EER: 1350, UL: 400, Unit: "μgDFE/d"},
		"尼克酸":   {EAR: 6, EER: 1350, UL: 15, Unit: "mgNE/d"},
	}
}
