package response

type CalculateResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    *CalculationResult `json:"data,omitempty"`
}

type CalculationResult struct {
	TotalPopulation   int                `json:"total_population"`
	WeightedEER       float64            `json:"weighted_eer"`
	CalculationParams CalculationParams   `json:"calculation_params"`
	SubgroupDetails   []SubgroupDetail   `json:"subgroup_details"`
	Nutrients         []NutrientResult   `json:"nutrients"`
}

type CalculationParams struct {
	CVIntake        float64 `json:"cv_intake"`
	SupplyFactor    float64 `json:"supply_factor"`
	ElasticityRange float64 `json:"elasticity_range"`
}

type SubgroupDetail struct {
	Age         int     `json:"age"`
	MaleCount   int     `json:"male_count"`
	FemaleCount int     `json:"female_count"`
	TotalCount  int     `json:"total_count"`
	MaleEER     float64 `json:"male_eer"`
	FemaleEER   float64 `json:"female_eer"`
	WeightedEER float64 `json:"weighted_eer"`
}

type NutrientResult struct {
	Name            string          `json:"name"`
	Unit            string          `json:"unit"`
	WeightedTMI     float64         `json:"weighted_tmi"`
	NutrientDensity float64         `json:"nutrient_density"`
	SupplyTarget    float64         `json:"supply_target"`
	ElasticityMin   float64         `json:"elasticity_min"`
	ElasticityMax   float64         `json:"elasticity_max"`
	MinUL           float64         `json:"min_ul"`
	SafetyCheck     string          `json:"safety_check"`
	SubgroupValues  []SubgroupValue `json:"subgroup_values"`
}

type SubgroupValue struct {
	Age  int     `json:"age"`
	Sex  string  `json:"sex"`
	EAR  float64 `json:"ear"`
	EER  float64 `json:"eer"`
	TMI  float64 `json:"tmi"`
	UL   float64 `json:"ul"`
}

type HealthResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *HealthData `json:"data,omitempty"`
}

type HealthData struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}
