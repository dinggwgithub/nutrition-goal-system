package domain

import "heterogeneous-group-nutrition/internal/pkg/constants"

// Gender 性别类型
type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

// ActivityLevel 活动水平类型
type ActivityLevel int

const (
	ActivityLevelLight  ActivityLevel = 1 // 轻体力活动
	ActivityLevelMedium ActivityLevel = 2 // 中体力活动
	ActivityLevelHeavy  ActivityLevel = 3 // 重体力活动
)

// NutrientStd 营养素标准值
type NutrientStd struct {
	Name string  `json:"name"`
	EAR  float64 `json:"ear"`  // 平均需要量
	UL   float64 `json:"ul"`   // 可耐受最高摄入量
	Unit string  `json:"unit"`
}

// Subgroup 亚组定义（年龄+性别）
type Subgroup struct {
	Age           int                    `json:"age"`
	Gender        Gender                 `json:"gender"`
	Count         int                    `json:"count"`
	ActivityLevel ActivityLevel          `json:"activity_level"`
	EER           float64                `json:"eer"`       // 平均能量需要量
	Nutrients     map[string]*NutrientStd `json:"nutrients"` // 各营养素标准值
}

// GetNutrientTMI 获取指定营养素的TMI值
// TMI = EAR × (1 + 2 × CV)
func (s *Subgroup) GetNutrientTMI(nutrientName string, cv float64) float64 {
	nutrient, exists := s.Nutrients[nutrientName]
	if !exists {
		return 0
	}
	return nutrient.EAR * (1 + 2*cv)
}

// GetNutrientUL 获取指定营养素的UL值
func (s *Subgroup) GetNutrientUL(nutrientName string) float64 {
	nutrient, exists := s.Nutrients[nutrientName]
	if !exists {
		return 0
	}
	return nutrient.UL
}

// Range 范围结构
type Range struct {
	Min float64 `json:"min"`
	Max float64 `json:"max"`
}

// SafetyCheck 安全性检查
type SafetyCheck struct {
	ULViolation  bool   `json:"ul_violation"`
	MinUL        float64 `json:"min_ul"`
	SafetyMargin string `json:"safety_margin"` // "safe", "warning", "danger"
}

// NutrientResult 营养素计算结果
type NutrientResult struct {
	Name            string       `json:"nutrient_name"`
	Unit            string       `json:"unit"`
	TMIPop          float64      `json:"tmi_pop"`          // 加权平均靶摄入量
	EERPop          float64      `json:"eer_pop"`          // 加权平均能量需要量
	NDPop           float64      `json:"nd_pop"`           // 营养素密度
	SupplyTarget    float64      `json:"supply_target"`    // 食谱供应目标
	AcceptableRange *Range       `json:"acceptable_range"` // 可接受范围
	SafetyCheck     *SafetyCheck `json:"safety_check"`     // 安全性检查
}

// SubgroupDetail 亚组详情（用于响应）
type SubgroupDetail struct {
	Age           int             `json:"age"`
	Gender        string          `json:"gender"`
	Count         int             `json:"count"`
	ActivityLevel int             `json:"activity_level"`
	EER           float64         `json:"eer"`
}

// CalculationResult 计算结果
type CalculationResult struct {
	TotalPopulation int               `json:"total_population"`
	EERPop          float64           `json:"eer_pop"`
	CVIntake        float64           `json:"cv_intake"`
	SupplyFactor    float64           `json:"supply_factor"`
	Nutrients       []*NutrientResult `json:"nutrients"`
	Subgroups       []*SubgroupDetail `json:"subgroups"`
}

// ToDetail 将Subgroup转换为SubgroupDetail
func (s *Subgroup) ToDetail() *SubgroupDetail {
	return &SubgroupDetail{
		Age:           s.Age,
		Gender:        string(s.Gender),
		Count:         s.Count,
		ActivityLevel: int(s.ActivityLevel),
		EER:           s.EER,
	}
}

// SafetyStatus 安全状态类型
type SafetyStatus string

const (
	SafetyStatusSafe    SafetyStatus = "safe"
	SafetyStatusWarning SafetyStatus = "warning"
	SafetyStatusDanger  SafetyStatus = "danger"
)

// IsValid 检查安全状态是否有效
func (s SafetyStatus) IsValid() bool {
	switch s {
	case SafetyStatusSafe, SafetyStatusWarning, SafetyStatusDanger:
		return true
	}
	return false
}

// String 返回字符串表示
func (s SafetyStatus) String() string {
	return string(s)
}

// GetSafetyStatus 根据条件返回安全状态
func GetSafetyStatus(violation bool, supplyTargetMax, minUL float64) SafetyStatus {
	if violation {
		return SafetyStatusDanger
	}

	if minUL <= 0 {
		return SafetyStatusSafe
	}

	safetyThreshold := minUL * constants.SafetyMarginPercent
	if supplyTargetMax > safetyThreshold {
		return SafetyStatusWarning
	}

	return SafetyStatusSafe
}
