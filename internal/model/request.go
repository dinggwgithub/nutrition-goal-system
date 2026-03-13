package model

type Subgroup struct {
	Age      int        `json:"age"`
	Man      int        `json:"man"`
	Female   int        `json:"female"`
	Activity int        `json:"activity"`
	EER      float64    `json:"eer"`
	Nutrients []Nutrient `json:"nutrients"`
}

type Nutrient struct {
	Name string  `json:"name"`
	EAR  float64 `json:"ear"`
	EER  float64 `json:"eer,omitempty"`
	UL   float64 `json:"ul,omitempty"`
	Unit string  `json:"unit"`
}

type NutritionRequest struct {
	Groups     []Subgroup `json:"groups"`
	CV         float64    `json:"cv,omitempty"`
	SF         float64    `json:"sf,omitempty"`
	Elasticity float64    `json:"elasticity,omitempty"`
}

type OriginalRequest struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Subclass []struct {
			SN       string `json:"sn"`
			ID       int    `json:"id"`
			Title    string `json:"title"`
			Subtitle string `json:"subtitle"`
			DsgValue struct {
				AvgAge      int    `json:"avgAge"`
				AveActivity string `json:"aveActivity"`
				Sex         string `json:"sex"`
				AvgEnergy   int    `json:"avgEnergy"`
				Crowd       []struct {
					Age      int `json:"age"`
					Man      int `json:"man"`
					Female   int `json:"female"`
					Activity int `json:"activity"`
				} `json:"crowd"`
			} `json:"dsgValue"`
			Tag     []string `json:"tag"`
			Analyze []struct {
				Name   string  `json:"name"`
				EER    float64 `json:"eer,omitempty"`
				Target string  `json:"target"`
				Min    float64 `json:"min"`
				Max    float64 `json:"max"`
				Unit   string  `json:"unit"`
				EAR    float64 `json:"ear,omitempty"`
				UL     float64 `json:"ul,omitempty"`
			} `json:"analyze"`
		} `json:"subclass"`
	} `json:"data"`
}
