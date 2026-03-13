package model

type NutritionResponse struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Data    ResponseData `json:"data,omitempty"`
}

type ResponseData struct {
	TotalPopulation int              `json:"total_population"`
	Nutrients       []NutrientResult `json:"nutrients"`
}

type NutrientResult struct {
	Name            string  `json:"name"`
	Unit            string  `json:"unit"`
	TMIPop          float64 `json:"tmi_pop"`
	EERPop          float64 `json:"eer_pop"`
	NDPop           float64 `json:"nd_pop"`
	SupplyTarget    float64 `json:"supply_target"`
	ElasticRangeMin float64 `json:"elastic_range_min"`
	ElasticRangeMax float64 `json:"elastic_range_max"`
	ULCheck         bool    `json:"ul_check"`
	MinUL           float64 `json:"min_ul"`
}
