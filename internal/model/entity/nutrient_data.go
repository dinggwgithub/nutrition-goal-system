package entity

type GenderNutrientData struct {
	EAR float64
	UL  float64
	EER map[int]float64
}

type AgeNutrientData struct {
	Male   *GenderNutrientData
	Female *GenderNutrientData
}

type NutrientData struct {
	Name     string
	Unit     string
	AgeData  map[int]*AgeNutrientData
}

func (n *NutrientData) GetEAR(age int, sex string) float64 {
	ageData, ok := n.AgeData[age]
	if !ok {
		return 0
	}
	
	if sex == "男" && ageData.Male != nil {
		return ageData.Male.EAR
	}
	if sex == "女" && ageData.Female != nil {
		return ageData.Female.EAR
	}
	return 0
}

func (n *NutrientData) GetUL(age int) float64 {
	ageData, ok := n.AgeData[age]
	if !ok {
		return 0
	}
	
	minUL := float64(0)
	if ageData.Male != nil && ageData.Male.UL > 0 {
		minUL = ageData.Male.UL
	}
	if ageData.Female != nil && ageData.Female.UL > 0 {
		if minUL == 0 || ageData.Female.UL < minUL {
			minUL = ageData.Female.UL
		}
	}
	return minUL
}

func (n *NutrientData) GetEER(age int, sex string, activityLevel int) float64 {
	ageData, ok := n.AgeData[age]
	if !ok {
		return 0
	}
	
	var genderData *GenderNutrientData
	if sex == "男" {
		genderData = ageData.Male
	} else {
		genderData = ageData.Female
	}
	
	if genderData == nil || genderData.EER == nil {
		return 0
	}
	
	return genderData.EER[activityLevel]
}
