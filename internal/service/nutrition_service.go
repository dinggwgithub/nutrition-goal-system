package service

import (
	"math"

	"heterogeneous-group-nutrition/internal/model"
	"heterogeneous-group-nutrition/internal/util"
)

type NutritionService struct{}

func NewNutritionService() *NutritionService {
	return &NutritionService{}
}

func (s *NutritionService) CalculateTMI(ear float64, cv float64) float64 {
	return ear * (1 + 2*cv)
}

func (s *NutritionService) CalculateWeightedTMI(subgroups []model.Subgroup, nutrientName string, cv float64) float64 {
	var totalWeightedTMI float64
	var totalPeople int

	for _, sg := range subgroups {
		nutrient := s.FindNutrient(sg, nutrientName)
		if nutrient == nil || nutrient.EAR <= 0 {
			continue
		}
		people := sg.Man + sg.Female
		if people <= 0 {
			continue
		}
		tmi := s.CalculateTMI(nutrient.EAR, cv)
		totalWeightedTMI += tmi * float64(people)
		totalPeople += people
	}

	if totalPeople == 0 {
		return 0
	}
	return totalWeightedTMI / float64(totalPeople)
}

func (s *NutritionService) CalculateWeightedEER(subgroups []model.Subgroup) float64 {
	var totalWeightedEER float64
	var totalPeople int

	for _, sg := range subgroups {
		people := sg.Man + sg.Female
		if people <= 0 || sg.EER <= 0 {
			continue
		}
		totalWeightedEER += sg.EER * float64(people)
		totalPeople += people
	}

	if totalPeople == 0 {
		return 0
	}
	return totalWeightedEER / float64(totalPeople)
}

func (s *NutritionService) CalculateNutrientDensity(tmi float64, eer float64) float64 {
	if eer <= 0 {
		return 0
	}
	return (tmi / eer) * 1000
}

func (s *NutritionService) CalculateSupplyTarget(tmi float64, sf float64) float64 {
	return tmi * sf
}

func (s *NutritionService) CalculateElasticRange(target float64, elasticity float64, tmi float64) (min, max float64) {
	minVal := target * (1 - elasticity)
	maxVal := target * (1 + elasticity)
	if minVal < tmi {
		minVal = tmi
	}
	return minVal, maxVal
}

func (s *NutritionService) CheckUL(supplyMax float64, ulValues []float64) (bool, float64) {
	minUL := math.MaxFloat64
	for _, ul := range ulValues {
		if ul > 0 && ul < minUL {
			minUL = ul
		}
	}

	if minUL == math.MaxFloat64 {
		return true, 0
	}

	return supplyMax < minUL, minUL
}

func (s *NutritionService) FindNutrient(subgroup model.Subgroup, name string) *model.Nutrient {
	for i := range subgroup.Nutrients {
		if subgroup.Nutrients[i].Name == name {
			return &subgroup.Nutrients[i]
		}
	}
	return nil
}

func (s *NutritionService) GetTotalPopulation(subgroups []model.Subgroup) int {
	total := 0
	for _, sg := range subgroups {
		total += sg.Man + sg.Female
	}
	return total
}

func (s *NutritionService) GetULValues(subgroups []model.Subgroup, nutrientName string) []float64 {
	var ulValues []float64
	for _, sg := range subgroups {
		nutrient := s.FindNutrient(sg, nutrientName)
		if nutrient != nil && nutrient.UL > 0 {
			ulValues = append(ulValues, nutrient.UL)
		}
	}
	return ulValues
}

func (s *NutritionService) Calculate(req model.NutritionRequest) model.ResponseData {
	cv := req.CV
	if cv <= 0 {
		cv = model.DefaultCV
	}
	sf := req.SF
	if sf <= 0 {
		sf = model.DefaultSF
	}
	elasticity := req.Elasticity
	if elasticity <= 0 {
		elasticity = model.DefaultElasticity
	}

	expandedGroups := s.expandSubgroups(req.Groups)

	eerPop := s.CalculateWeightedEER(expandedGroups)
	eerPop = util.Round2(eerPop)

	var results []model.NutrientResult

	for _, nutrientName := range model.SupportedNutrients {
		tmiPop := s.CalculateWeightedTMI(expandedGroups, nutrientName, cv)
		if tmiPop <= 0 {
			continue
		}
		tmiPop = util.Round2(tmiPop)

		ndPop := s.CalculateNutrientDensity(tmiPop, eerPop)
		ndPop = util.Round2(ndPop)

		supplyTarget := s.CalculateSupplyTarget(tmiPop, sf)
		supplyTarget = util.Round2(supplyTarget)

		elasticMin, elasticMax := s.CalculateElasticRange(supplyTarget, elasticity, tmiPop)
		elasticMin = util.Round2(elasticMin)
		elasticMax = util.Round2(elasticMax)

		ulValues := s.GetULValues(expandedGroups, nutrientName)
		ulCheck, minUL := s.CheckUL(elasticMax, ulValues)
		minUL = util.Round2(minUL)

		var unit string
		if len(expandedGroups) > 0 {
			nutrient := s.FindNutrient(expandedGroups[0], nutrientName)
			if nutrient != nil {
				unit = nutrient.Unit
			}
		}

		result := model.NutrientResult{
			Name:            nutrientName,
			Unit:            unit,
			TMIPop:          tmiPop,
			EERPop:          eerPop,
			NDPop:           ndPop,
			SupplyTarget:    supplyTarget,
			ElasticRangeMin: elasticMin,
			ElasticRangeMax: elasticMax,
			ULCheck:         ulCheck,
			MinUL:           minUL,
		}
		results = append(results, result)
	}

	return model.ResponseData{
		TotalPopulation: s.GetTotalPopulation(expandedGroups),
		Nutrients:       results,
	}
}

func (s *NutritionService) expandSubgroups(groups []model.Subgroup) []model.Subgroup {
	var expanded []model.Subgroup
	for _, g := range groups {
		if g.Man > 0 {
			expanded = append(expanded, model.Subgroup{
				Age:       g.Age,
				Man:       g.Man,
				Female:    0,
				Activity:  g.Activity,
				EER:       g.EER,
				Nutrients: g.Nutrients,
			})
		}
		if g.Female > 0 {
			expanded = append(expanded, model.Subgroup{
				Age:       g.Age,
				Man:       0,
				Female:    g.Female,
				Activity:  g.Activity,
				EER:       g.EER,
				Nutrients: g.Nutrients,
			})
		}
	}
	return expanded
}
