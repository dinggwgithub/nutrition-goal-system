package models

type NutrientAnalyze struct {
	Name    string   `json:"name"`
	Ear     *float64 `json:"ear,omitempty"`
	Eer     *float64 `json:"eer,omitempty"`
	Target  string   `json:"target"`
	Min     float64  `json:"min"`
	Max     float64  `json:"max"`
	Unit    string   `json:"unit"`
	Ul      *float64 `json:"ul,omitempty"`
	Pi      *float64 `json:"pi,omitempty"`
}

type CrowdInfo struct {
	Age     int `json:"age"`
	Man     int `json:"man"`
	Female  int `json:"female"`
	Activity int `json:"activity"`
}

type DsgValue struct {
	AvgAge       int          `json:"avgAge"`
	AveActivity  string       `json:"aveActivity"`
	Sex          string       `json:"sex"`
	AvgEnergy    float64      `json:"avgEnergy"`
	Crowd        []CrowdInfo  `json:"crowd"`
}

type Subclass struct {
	Sn       string            `json:"sn"`
	Id       int               `json:"id"`
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	DsgValue DsgValue          `json:"dsgValue"`
	Tag      []string          `json:"tag"`
	Analyze  []NutrientAnalyze `json:"analyze"`
}

type NutritionData struct {
	Id       int         `json:"id"`
	Name     string      `json:"name"`
	Subclass []Subclass  `json:"subclass"`
}

type ApiResponse struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    NutritionData  `json:"data"`
}

type AgeNutritionData struct {
	Age         int
	Energy      float64
	Nutrients   []NutrientAnalyze
}

type MergedNutrientResult struct {
	Name              string  `json:"name"`
	Unit              string  `json:"unit"`
	MergedTarget      float64 `json:"mergedTarget"`
	MergedEar         *float64 `json:"mergedEar,omitempty"`
	MergedUl          *float64 `json:"mergedUl,omitempty"`
	MergedPi          *float64 `json:"mergedPi,omitempty"`
	EnergyWeightedDensity float64 `json:"energyWeightedDensity"`
	CalculationDetail string  `json:"calculationDetail"`
}

type MergedNutritionResponse struct {
	AgeRange          string                 `json:"ageRange"`
	TotalEnergy       float64                `json:"totalEnergy"`
	MergedEnergy      float64                `json:"mergedEnergy"`
	EnergyWeights     map[int]float64        `json:"energyWeights"`
	MergedNutrients   []MergedNutrientResult `json:"mergedNutrients"`
}
