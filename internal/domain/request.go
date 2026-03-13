package domain

// CalculateRequest 计算请求
type CalculateRequest struct {
	CVIntake     float64        `json:"cv_intake" validate:"gte=0,lte=0.5"`
	SupplyFactor float64        `json:"supply_factor" validate:"gte=1.0,lte=2.0"`
	AgeGroups    []AgeGroupData `json:"age_groups" validate:"required,dive"`
}

// AgeGroupData 年龄段数据
type AgeGroupData struct {
	Age           int                      `json:"age" validate:"required,gte=0,lte=120"`
	MaleCount     int                      `json:"male_count" validate:"gte=0"`
	FemaleCount   int                      `json:"female_count" validate:"gte=0"`
	ActivityLevel int                      `json:"activity_level" validate:"gte=1,lte=3"`
	Nutrients     map[string]NutrientInput `json:"nutrients" validate:"required"`
}

// NutrientInput 营养素输入
type NutrientInput struct {
	EAR  float64 `json:"ear" validate:"gte=0"`
	EER  float64 `json:"eer" validate:"gte=0"`
	UL   float64 `json:"ul" validate:"gte=0"`
	Unit string  `json:"unit" validate:"required"`
}

// Validate 验证请求数据
func (r *CalculateRequest) Validate() error {
	// 设置默认值
	if r.CVIntake == 0 {
		r.CVIntake = 0.10
	}
	if r.SupplyFactor == 0 {
		r.SupplyFactor = 1.15
	}

	// 验证至少有一个年龄段
	if len(r.AgeGroups) == 0 {
		return &ValidationError{Field: "age_groups", Message: "至少需要一个年龄段数据"}
	}

	// 验证每个年龄段
	for i, group := range r.AgeGroups {
		if group.MaleCount == 0 && group.FemaleCount == 0 {
			return &ValidationError{Field: "age_groups", Message: "第" + string(rune(i)) + "个年龄段男女人数不能同时为0"}
		}
		if len(group.Nutrients) == 0 {
			return &ValidationError{Field: "nutrients", Message: "第" + string(rune(i)) + "个年龄段营养素数据不能为空"}
		}
	}

	return nil
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error 实现error接口
func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// BatchCalculateRequest 批量计算请求
type BatchCalculateRequest struct {
	CVIntake     float64        `json:"cv_intake" validate:"gte=0,lte=0.5"`
	SupplyFactor float64        `json:"supply_factor" validate:"gte=1.0,lte=2.0"`
	AgeGroups    []AgeGroupData `json:"age_groups" validate:"required,dive,min=1"`
}

// Validate 验证批量请求
func (r *BatchCalculateRequest) Validate() error {
	// 设置默认值
	if r.CVIntake == 0 {
		r.CVIntake = 0.10
	}
	if r.SupplyFactor == 0 {
		r.SupplyFactor = 1.15
	}

	if len(r.AgeGroups) == 0 {
		return &ValidationError{Field: "age_groups", Message: "至少需要一个年龄段数据"}
	}

	return nil
}
