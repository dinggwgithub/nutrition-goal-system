package model

// AgeGroup 年龄段定义
type AgeGroup struct {
	Name       string  `json:"name" example:"2-3岁"`
	MinAge     int     `json:"min_age" example:"2"`
	MaxAge     int     `json:"max_age" example:"3"`
	EnergyNeed float64 `json:"energy_need" example:"1100"` // 能量需求量 (kcal/day)
}

// NutrientDensity 营养素密度 (每1000kcal的含量)
type NutrientDensity struct {
	Protein          float64 `json:"protein" example:"30"`           // 蛋白质 (g/1000kcal)
	Fat              float64 `json:"fat" example:"35"`               // 脂肪 (g/1000kcal)
	Carbohydrate     float64 `json:"carbohydrate" example:"130"`     // 碳水化合物 (g/1000kcal)
	DietaryFiber     float64 `json:"dietary_fiber" example:"14"`     // 膳食纤维 (g/1000kcal)
	VitaminA         float64 `json:"vitamin_a" example:"300"`        // 维生素A (μg RAE/1000kcal)
	VitaminD         float64 `json:"vitamin_d" example:"10"`         // 维生素D (μg/1000kcal)
	VitaminE         float64 `json:"vitamin_e" example:"5"`          // 维生素E (mg α-TE/1000kcal)
	VitaminK         float64 `json:"vitamin_k" example:"30"`         // 维生素K (μg/1000kcal)
	VitaminB1        float64 `json:"vitamin_b1" example:"0.6"`       // 维生素B1 (mg/1000kcal)
	VitaminB2        float64 `json:"vitamin_b2" example:"0.6"`       // 维生素B2 (mg/1000kcal)
	VitaminB6        float64 `json:"vitamin_b6" example:"0.6"`       // 维生素B6 (mg/1000kcal)
	VitaminB12       float64 `json:"vitamin_b12" example:"1.2"`      // 维生素B12 (μg/1000kcal)
	Niacin           float64 `json:"niacin" example:"6"`             // 烟酸 (mg NE/1000kcal)
	Folate           float64 `json:"folate" example:"160"`           // 叶酸 (μg DFE/1000kcal)
	VitaminC         float64 `json:"vitamin_c" example:"40"`         // 维生素C (mg/1000kcal)
	Calcium          float64 `json:"calcium" example:"600"`          // 钙 (mg/1000kcal)
	Phosphorus       float64 `json:"phosphorus" example:"450"`       // 磷 (mg/1000kcal)
	Potassium        float64 `json:"potassium" example:"2000"`       // 钾 (mg/1000kcal)
	Sodium           float64 `json:"sodium" example:"700"`           // 钠 (mg/1000kcal)
	Magnesium        float64 `json:"magnesium" example:"140"`        // 镁 (mg/1000kcal)
	Iron             float64 `json:"iron" example:"9"`               // 铁 (mg/1000kcal)
	Zinc             float64 `json:"zinc" example:"4"`               // 锌 (mg/1000kcal)
	Iodine           float64 `json:"iodine" example:"90"`            // 碘 (μg/1000kcal)
	Selenium         float64 `json:"selenium" example:"25"`          // 硒 (μg/1000kcal)
	Copper           float64 `json:"copper" example:"0.4"`           // 铜 (mg/1000kcal)
	Manganese        float64 `json:"manganese" example:"1.2"`        // 锰 (mg/1000kcal)
}

// AgeGroupNutrientData 年龄段营养素数据
type AgeGroupNutrientData struct {
	AgeGroup        AgeGroup        `json:"age_group"`
	NutrientDensity NutrientDensity `json:"nutrient_density"`
}

// WeightedNutrientRequest 加权计算请求
type WeightedNutrientRequest struct {
	AgeGroups []AgeGroupWeight `json:"age_groups" binding:"required"`
}

// AgeGroupWeight 年龄段权重
type AgeGroupWeight struct {
	AgeGroup AgeGroup `json:"age_group" binding:"required"`
	Weight   float64  `json:"weight" example:"0.4"` // 该年龄段在混合人群中的占比 (0-1)
}

// MergedNutrientResult 合并营养素结果
type MergedNutrientResult struct {
	MergedNutrientDensity NutrientDensity `json:"merged_nutrient_density"`
	TotalEnergyNeed       float64         `json:"total_energy_need" example:"1450"` // 总能量需求 (kcal/day)
	CalculationMethod     string          `json:"calculation_method" example:"能量加权平均法"`
}

// NutritionTarget 营养目标
type NutritionTarget struct {
	AgeGroup         string          `json:"age_group" example:"2-5岁合并"`
	EnergyTarget     float64         `json:"energy_target" example:"1450"`     // 能量目标 (kcal/day)
	NutrientDensity  NutrientDensity `json:"nutrient_density"`                  // 营养素密度目标
	DailyNutrients   DailyNutrients  `json:"daily_nutrients"`                   // 每日营养素目标
}

// DailyNutrients 每日营养素摄入量
type DailyNutrients struct {
	Protein          float64 `json:"protein" example:"43.5"`
	Fat              float64 `json:"fat" example:"50.75"`
	Carbohydrate     float64 `json:"carbohydrate" example:"188.5"`
	DietaryFiber     float64 `json:"dietary_fiber" example:"20.3"`
	VitaminA         float64 `json:"vitamin_a" example:"435"`
	VitaminD         float64 `json:"vitamin_d" example:"14.5"`
	VitaminE         float64 `json:"vitamin_e" example:"7.25"`
	VitaminK         float64 `json:"vitamin_k" example:"43.5"`
	VitaminB1        float64 `json:"vitamin_b1" example:"0.87"`
	VitaminB2        float64 `json:"vitamin_b2" example:"0.87"`
	VitaminB6        float64 `json:"vitamin_b6" example:"0.87"`
	VitaminB12       float64 `json:"vitamin_b12" example:"1.74"`
	Niacin           float64 `json:"niacin" example:"8.7"`
	Folate           float64 `json:"folate" example:"232"`
	VitaminC         float64 `json:"vitamin_c" example:"58"`
	Calcium          float64 `json:"calcium" example:"870"`
	Phosphorus       float64 `json:"phosphorus" example:"652.5"`
	Potassium        float64 `json:"potassium" example:"2900"`
	Sodium           float64 `json:"sodium" example:"1015"`
	Magnesium        float64 `json:"magnesium" example:"203"`
	Iron             float64 `json:"iron" example:"13.05"`
	Zinc             float64 `json:"zinc" example:"5.8"`
	Iodine           float64 `json:"iodine" example:"130.5"`
	Selenium         float64 `json:"selenium" example:"36.25"`
	Copper           float64 `json:"copper" example:"0.58"`
	Manganese        float64 `json:"manganese" example:"1.74"`
}

// CalculateTargetRequest 计算营养目标请求
type CalculateTargetRequest struct {
	MergedNutrientDensity NutrientDensity `json:"merged_nutrient_density" binding:"required"`
	EnergyTarget          float64         `json:"energy_target" example:"1450" binding:"required"`
}

// CalculateTargetResponse 计算营养目标响应
type CalculateTargetResponse struct {
	NutritionTarget NutritionTarget `json:"nutrition_target"`
}

// StandardData 标准营养素数据 (2-5岁各年龄段)
func GetStandardAgeGroupData() []AgeGroupNutrientData {
	return []AgeGroupNutrientData{
		{
			AgeGroup: AgeGroup{
				Name:       "2-3岁",
				MinAge:     2,
				MaxAge:     3,
				EnergyNeed: 1100,
			},
			NutrientDensity: NutrientDensity{
				Protein:      25,
				Fat:          35,
				Carbohydrate: 130,
				DietaryFiber: 14,
				VitaminA:     310,
				VitaminD:     10,
				VitaminE:     4,
				VitaminK:     30,
				VitaminB1:    0.6,
				VitaminB2:    0.6,
				VitaminB6:    0.6,
				VitaminB12:   1.2,
				Niacin:       6,
				Folate:       160,
				VitaminC:     40,
				Calcium:      600,
				Phosphorus:   450,
				Potassium:    2000,
				Sodium:       700,
				Magnesium:    140,
				Iron:         9,
				Zinc:         4,
				Iodine:       90,
				Selenium:     25,
				Copper:       0.4,
				Manganese:    1.2,
			},
		},
		{
			AgeGroup: AgeGroup{
				Name:       "4-5岁",
				MinAge:     4,
				MaxAge:     5,
				EnergyNeed: 1300,
			},
			NutrientDensity: NutrientDensity{
				Protein:      25,
				Fat:          35,
				Carbohydrate: 130,
				DietaryFiber: 14,
				VitaminA:     360,
				VitaminD:     10,
				VitaminE:     5,
				VitaminK:     35,
				VitaminB1:    0.7,
				VitaminB2:    0.7,
				VitaminB6:    0.7,
				VitaminB12:   1.2,
				Niacin:       7,
				Folate:       190,
				VitaminC:     50,
				Calcium:      800,
				Phosphorus:   500,
				Potassium:    2200,
				Sodium:       900,
				Magnesium:    160,
				Iron:         10,
				Zinc:         5.5,
				Iodine:       90,
				Selenium:     30,
				Copper:       0.5,
				Manganese:    1.5,
			},
		},
	}
}
