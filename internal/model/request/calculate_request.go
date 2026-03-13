package request

type SubgroupInput struct {
	Age           int `json:"age" binding:"required,min=1,max=80"`
	MaleCount     int `json:"male_count" binding:"required,min=0"`
	FemaleCount   int `json:"female_count" binding:"required,min=0"`
	ActivityLevel int `json:"activity_level" binding:"required,min=1,max=3"`
}

type CalculateRequest struct {
	Subgroups       []SubgroupInput `json:"subgroups" binding:"required,dive"`
	CVIntake        float64         `json:"cv_intake"`
	SupplyFactor    float64         `json:"supply_factor"`
	ElasticityRange float64         `json:"elasticity_range"`
}
