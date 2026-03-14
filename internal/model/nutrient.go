package model

type NutrientData struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID       int        `json:"id"`
		Name     string     `json:"name"`
		Subclass []Subclass `json:"subclass"`
	} `json:"data"`
}

type Subclass struct {
	SN       string    `json:"sn"`
	ID       int       `json:"id"`
	Title    string    `json:"title"`
	Subtitle string    `json:"subtitle"`
	DsgValue DsgValue  `json:"dsgValue"`
	Tag      []string  `json:"tag"`
	Analyze  []Analyze `json:"analyze"`
}

type DsgValue struct {
	AvgAge      int     `json:"avgAge"`
	AveActivity string  `json:"aveActivity"`
	Sex         string  `json:"sex"`
	AvgEnergy   float64 `json:"avgEnergy"`
	Crowd       []Crowd `json:"crowd"`
}

type Crowd struct {
	Age      int `json:"age"`
	Man      int `json:"man"`
	Female   int `json:"female"`
	Activity int `json:"activity"`
}

type Analyze struct {
	Name   string  `json:"name"`
	EER    float64 `json:"eer,omitempty"`
	EAR    float64 `json:"ear,omitempty"`
	Target string  `json:"target"`
	Min    float64 `json:"min,omitempty"`
	Max    float64 `json:"max,omitempty"`
	Unit   string  `json:"unit"`
	UL     float64 `json:"ul,omitempty"`
	PI     float64 `json:"pi,omitempty"`
}

type AgeGroupData struct {
	Age      int
	Energy   float64
	Nutrient map[string]NutrientValue
}

type NutrientValue struct {
	Name     string
	Value    float64
	EER      float64
	EAR      float64
	Min      float64
	Max      float64
	Unit     string
	UL       float64
	PI       float64
	Target   string
}

type MergedResult struct {
	AgeRange         string                `json:"age_range"`
	TotalEnergy      float64               `json:"total_energy"`
	EnergyWeights    map[string]float64    `json:"energy_weights"`
	NutrientDensity  map[string]Density    `json:"nutrient_density"`
	MergedNutrients  []MergedNutrient      `json:"merged_nutrients"`
}

type Density struct {
	Per1000kcal float64 `json:"per_1000kcal"`
	Unit        string  `json:"unit"`
}

type MergedNutrient struct {
	Name           string  `json:"name"`
	Unit           string  `json:"unit"`
	MergedValue    float64 `json:"merged_value"`
	MergedEAR      float64 `json:"merged_ear,omitempty"`
	MergedUL       float64 `json:"merged_ul,omitempty"`
	NutrientDensity float64 `json:"nutrient_density"`
	DensityUnit    string  `json:"density_unit"`
}
