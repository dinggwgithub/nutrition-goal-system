package service

import (
	"context"
	"heterogeneous-group-nutrition/internal/domain"
	"heterogeneous-group-nutrition/internal/pkg/constants"
	"sync"
)

// NutritionService 营养服务接口
type NutritionService interface {
	// CalculateNutritionTargets 计算营养目标
	CalculateNutritionTargets(ctx context.Context, req *domain.CalculateRequest) (*domain.CalculationResult, error)

	// GetSupportedNutrients 获取支持的营养素列表
	GetSupportedNutrients() []string

	// ValidateRequest 验证请求
	ValidateRequest(req *domain.CalculateRequest) error
}

// nutritionService 营养服务实现
type nutritionService struct {
	calculator Calculator
	nutrients  []string
}

// NewNutritionService 创建营养服务实例
func NewNutritionService() NutritionService {
	return &nutritionService{
		calculator: NewCalculator(),
		nutrients:  constants.SupportedNutrients,
	}
}

// NewNutritionServiceWithCalculator 创建带自定义计算器的营养服务实例
func NewNutritionServiceWithCalculator(calc Calculator) NutritionService {
	return &nutritionService{
		calculator: calc,
		nutrients:  constants.SupportedNutrients,
	}
}

// CalculateNutritionTargets 计算营养目标
func (s *nutritionService) CalculateNutritionTargets(ctx context.Context, req *domain.CalculateRequest) (*domain.CalculationResult, error) {
	// 验证请求
	if err := s.ValidateRequest(req); err != nil {
		return nil, err
	}

	// 设置默认值
	cv := req.CVIntake
	if cv == 0 {
		cv = constants.DefaultCV
	}

	sf := req.SupplyFactor
	if sf == 0 {
		sf = constants.DefaultSupplyFactor
	}

	// 构建亚组列表
	subgroups := BuildSubgroups(req)

	// 计算总人口
	totalPopulation := CalculateTotalPopulation(subgroups)

	// 计算加权平均EER
	eerPop := s.calculator.CalculateWeightedEER(subgroups)

	// 并发计算所有营养素
	nutrientResults := s.calculateAllNutrients(subgroups, eerPop, cv, sf)

	// 构建亚组详情
	subgroupDetails := make([]*domain.SubgroupDetail, len(subgroups))
	for i, sg := range subgroups {
		subgroupDetails[i] = sg.ToDetail()
	}

	// 构建结果
	result := &domain.CalculationResult{
		TotalPopulation: totalPopulation,
		EERPop:          eerPop,
		CVIntake:        cv,
		SupplyFactor:    sf,
		Nutrients:       nutrientResults,
		Subgroups:       subgroupDetails,
	}

	// 四舍五入
	RoundResults(result)

	return result, nil
}

// calculateAllNutrients 计算所有营养素的结果
func (s *nutritionService) calculateAllNutrients(
	subgroups []*domain.Subgroup,
	eerPop float64,
	cv, sf float64,
) []*domain.NutrientResult {
	nutrients := s.nutrients
	results := make([]*domain.NutrientResult, len(nutrients))

	var wg sync.WaitGroup
	for i, nutrient := range nutrients {
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			results[idx] = s.calculateSingleNutrient(
				subgroups, name, eerPop, cv, sf,
			)
		}(i, nutrient)
	}
	wg.Wait()

	return results
}

// calculateSingleNutrient 计算单个营养素的结果
func (s *nutritionService) calculateSingleNutrient(
	subgroups []*domain.Subgroup,
	nutrientName string,
	eerPop float64,
	cv, sf float64,
) *domain.NutrientResult {
	// 计算加权平均TMI
	tmiPop := s.calculator.CalculateWeightedTMI(subgroups, nutrientName, cv)

	// 计算营养素密度
	ndPop := s.calculator.CalculateNutrientDensity(tmiPop, eerPop)

	// 计算供应目标
	supplyTarget := s.calculator.CalculateSupplyTarget(tmiPop, sf)

	// 计算可接受范围
	min, max := s.calculator.CalculateAcceptableRange(tmiPop, supplyTarget)

	// 安全性检查
	safetyCheck := s.calculator.CheckSafety(max, subgroups, nutrientName)

	// 获取单位
	unit := constants.NutrientUnits[nutrientName]

	return &domain.NutrientResult{
		Name:            nutrientName,
		Unit:            unit,
		TMIPop:          tmiPop,
		EERPop:          eerPop,
		NDPop:           ndPop,
		SupplyTarget:    supplyTarget,
		AcceptableRange: &domain.Range{Min: min, Max: max},
		SafetyCheck:     safetyCheck,
	}
}

// GetSupportedNutrients 获取支持的营养素列表
func (s *nutritionService) GetSupportedNutrients() []string {
	return s.nutrients
}

// ValidateRequest 验证请求
func (s *nutritionService) ValidateRequest(req *domain.CalculateRequest) error {
	if req == nil {
		return &domain.ValidationError{Field: "request", Message: "请求不能为空"}
	}

	// 验证CV范围
	if req.CVIntake < 0 || req.CVIntake > 0.5 {
		return &domain.ValidationError{Field: "cv_intake", Message: "CV必须在0-0.5之间"}
	}

	// 验证供应系数范围
	if req.SupplyFactor < 1.0 || req.SupplyFactor > 2.0 {
		return &domain.ValidationError{Field: "supply_factor", Message: "供应系数必须在1.0-2.0之间"}
	}

	// 验证年龄段
	if len(req.AgeGroups) == 0 {
		return &domain.ValidationError{Field: "age_groups", Message: "至少需要一个年龄段数据"}
	}

	for i, group := range req.AgeGroups {
		// 验证年龄
		if group.Age < 0 || group.Age > 120 {
			return &domain.ValidationError{Field: "age", Message: "年龄必须在0-120之间"}
		}

		// 验证人数
		if group.MaleCount < 0 || group.FemaleCount < 0 {
			return &domain.ValidationError{Field: "count", Message: "人数不能为负数"}
		}

		if group.MaleCount == 0 && group.FemaleCount == 0 {
			return &domain.ValidationError{Field: "count", Message: "第" + string(rune('0'+i)) + "个年龄段男女人数不能同时为0"}
		}

		// 验证活动水平
		if group.ActivityLevel < 1 || group.ActivityLevel > 3 {
			return &domain.ValidationError{Field: "activity_level", Message: "活动水平必须在1-3之间"}
		}

		// 验证营养素数据
		if len(group.Nutrients) == 0 {
			return &domain.ValidationError{Field: "nutrients", Message: "营养素数据不能为空"}
		}

		// 验证必需的营养素
		for _, nutrient := range s.nutrients {
			if _, exists := group.Nutrients[nutrient]; !exists {
				return &domain.ValidationError{Field: "nutrients", Message: "缺少必需营养素: " + nutrient}
			}
		}
	}

	return nil
}
