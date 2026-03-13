package constants

// SupportedNutrients 支持的微量营养素列表
var SupportedNutrients = []string{
	"钙",
	"铁",
	"锌",
	"碘",
	"维生素A",
	"维生素C",
	"维生素E",
	"维生素B1",
	"维生素B2",
	"叶酸",
	"尼克酸",
}

// NutrientUnits 营养素单位映射
var NutrientUnits = map[string]string{
	"钙":      "mg/d",
	"铁":      "mg/d",
	"锌":      "mg/d",
	"碘":      "μg/d",
	"维生素A":  "μgRAE/d",
	"维生素C":  "mg/d",
	"维生素E":  "mgα-TE/d",
	"维生素B1": "mg/d",
	"维生素B2": "mg/d",
	"叶酸":    "μgDFE/d",
	"尼克酸":  "mgNE/d",
}

// DefaultCV 默认变异系数
const DefaultCV = 0.10

// DefaultSupplyFactor 默认供应系数
const DefaultSupplyFactor = 1.15

// AcceptableRangePercent 可接受范围百分比
const AcceptableRangePercent = 0.10

// SafetyMarginPercent 安全边界百分比
const SafetyMarginPercent = 0.80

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

// SafetyStatus 安全状态
type SafetyStatus string

const (
	SafetyStatusSafe    SafetyStatus = "safe"
	SafetyStatusWarning SafetyStatus = "warning"
	SafetyStatusDanger  SafetyStatus = "danger"
)
