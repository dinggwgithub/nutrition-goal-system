package service

import (
	"heterogeneous-group-nutrition/data"
	"heterogeneous-group-nutrition/internal/config"
	"heterogeneous-group-nutrition/internal/model/entity"
	"heterogeneous-group-nutrition/internal/model/request"
	"heterogeneous-group-nutrition/internal/model/response"
	"heterogeneous-group-nutrition/pkg/calculator"
	"heterogeneous-group-nutrition/pkg/validator"
	"math"
)

type NutritionServiceImpl struct {
	config       *config.Config
	tmiCalc      *calculator.TMICalculatorImpl
	eerCalc      *calculator.EERCalculatorImpl
	ndCalc       *calculator.NDCalculatorImpl
	safetyCheck  *calculator.SafetyCheckerImpl
	validator    *validator.Validator
	nutrientData []*entity.NutrientData
}

func NewNutritionService(cfg *config.Config) *NutritionServiceImpl {
	return &NutritionServiceImpl{
		config:       cfg,
		tmiCalc:      calculator.NewTMICalculator(),
		eerCalc:      calculator.NewEERCalculator(),
		ndCalc:       calculator.NewNDCalculator(),
		safetyCheck:  calculator.NewSafetyChecker(),
		validator:    validator.NewValidator(),
		nutrientData: data.GetAllNutrientData(),
	}
}

func (s *NutritionServiceImpl) Calculate(req interface{}) (*response.CalculationResult, error) {
	calcReq, ok := req.(*request.CalculateRequest)
	if !ok {
		return nil, nil
	}

	if err := s.validator.ValidateCalculateRequest(calcReq); err != nil {
		return nil, err
	}

	cv := calcReq.CVIntake
	if cv == 0 {
		cv = s.config.Business.DefaultCVIntake
	}

	sf := calcReq.SupplyFactor
	if sf == 0 {
		sf = s.config.Business.DefaultSupplyFactor
	}

	elasticity := calcReq.ElasticityRange
	if elasticity == 0 {
		elasticity = s.config.Business.DefaultElasticityRange
	}

	totalPopulation := 0
	for _, sg := range calcReq.Subgroups {
		totalPopulation += sg.MaleCount + sg.FemaleCount
	}

	subgroupDetails := s.buildSubgroupDetails(calcReq.Subgroups)

	eerSubgroups := s.buildEERSubgroups(calcReq.Subgroups)
	weightedEER := s.eerCalc.CalculateWeightedEER(eerSubgroups)

	nutrientResults := s.calculateAllNutrients(calcReq.Subgroups, cv, sf, elasticity)

	return &response.CalculationResult{
		TotalPopulation: totalPopulation,
		WeightedEER:     round2(weightedEER),
		CalculationParams: response.CalculationParams{
			CVIntake:        cv,
			SupplyFactor:    sf,
			ElasticityRange: elasticity,
		},
		SubgroupDetails: subgroupDetails,
		Nutrients:       nutrientResults,
	}, nil
}

func (s *NutritionServiceImpl) buildSubgroupDetails(subgroups []request.SubgroupInput) []response.SubgroupDetail {
	details := make([]response.SubgroupDetail, 0, len(subgroups))
	
	for _, sg := range subgroups {
		maleEER := s.getEER(sg.Age, "男", sg.ActivityLevel)
		femaleEER := s.getEER(sg.Age, "女", sg.ActivityLevel)
		totalCount := sg.MaleCount + sg.FemaleCount
		
		var weightedEER float64
		if totalCount > 0 {
			weightedEER = (float64(sg.MaleCount)*maleEER + float64(sg.FemaleCount)*femaleEER) / float64(totalCount)
		}
		
		details = append(details, response.SubgroupDetail{
			Age:         sg.Age,
			MaleCount:   sg.MaleCount,
			FemaleCount: sg.FemaleCount,
			TotalCount:  totalCount,
			MaleEER:     maleEER,
			FemaleEER:   femaleEER,
			WeightedEER: round2(weightedEER),
		})
	}
	
	return details
}

func (s *NutritionServiceImpl) buildEERSubgroups(subgroups []request.SubgroupInput) []calculator.SubgroupEER {
	result := make([]calculator.SubgroupEER, 0)
	
	for _, sg := range subgroups {
		maleEER := s.getEER(sg.Age, "男", sg.ActivityLevel)
		femaleEER := s.getEER(sg.Age, "女", sg.ActivityLevel)
		
		if sg.MaleCount > 0 {
			result = append(result, calculator.SubgroupEER{
				Count: sg.MaleCount,
				EER:   maleEER,
			})
		}
		if sg.FemaleCount > 0 {
			result = append(result, calculator.SubgroupEER{
				Count: sg.FemaleCount,
				EER:   femaleEER,
			})
		}
	}
	
	return result
}

func (s *NutritionServiceImpl) calculateAllNutrients(subgroups []request.SubgroupInput, cv, sf, elasticity float64) []response.NutrientResult {
	results := make([]response.NutrientResult, 0, len(s.nutrientData))
	
	for _, nutrient := range s.nutrientData {
		result := s.calculateNutrient(nutrient, subgroups, cv, sf, elasticity)
		results = append(results, result)
	}
	
	return results
}

func (s *NutritionServiceImpl) calculateNutrient(nutrient *entity.NutrientData, subgroups []request.SubgroupInput, cv, sf, elasticity float64) response.NutrientResult {
	tmiSubgroups := make([]calculator.SubgroupTMI, 0)
	subgroupValues := make([]response.SubgroupValue, 0)
	minUL := float64(0)
	
	for _, sg := range subgroups {
		if sg.MaleCount > 0 {
			ear := nutrient.GetEAR(sg.Age, "男")
			eer := nutrient.GetEER(sg.Age, "男", sg.ActivityLevel)
			ul := nutrient.GetUL(sg.Age)
			tmi := s.tmiCalc.CalculateSubgroupTMI(ear, cv)
			
			tmiSubgroups = append(tmiSubgroups, calculator.SubgroupTMI{
				Count: sg.MaleCount,
				TMI:   tmi,
			})
			
			subgroupValues = append(subgroupValues, response.SubgroupValue{
				Age: sg.Age,
				Sex: "男",
				EAR: ear,
				EER: eer,
				TMI: round2(tmi),
				UL:  ul,
			})
			
			if ul > 0 && (minUL == 0 || ul < minUL) {
				minUL = ul
			}
		}
		
		if sg.FemaleCount > 0 {
			ear := nutrient.GetEAR(sg.Age, "女")
			eer := nutrient.GetEER(sg.Age, "女", sg.ActivityLevel)
			ul := nutrient.GetUL(sg.Age)
			tmi := s.tmiCalc.CalculateSubgroupTMI(ear, cv)
			
			tmiSubgroups = append(tmiSubgroups, calculator.SubgroupTMI{
				Count: sg.FemaleCount,
				TMI:   tmi,
			})
			
			subgroupValues = append(subgroupValues, response.SubgroupValue{
				Age: sg.Age,
				Sex: "女",
				EAR: ear,
				EER: eer,
				TMI: round2(tmi),
				UL:  ul,
			})
			
			if ul > 0 && (minUL == 0 || ul < minUL) {
				minUL = ul
			}
		}
	}
	
	weightedTMI := s.tmiCalc.CalculateWeightedTMI(tmiSubgroups)
	
	eerSubgroups := s.buildEERSubgroups(subgroups)
	weightedEER := s.eerCalc.CalculateWeightedEER(eerSubgroups)
	
	nutrientDensity := s.ndCalc.Calculate(weightedTMI, weightedEER)
	
	supplyTarget := weightedTMI * sf
	elasticityMin := supplyTarget * (1 - elasticity)
	elasticityMax := supplyTarget * (1 + elasticity)
	
	safetyResult := s.safetyCheck.Check(elasticityMax, minUL)
	
	return response.NutrientResult{
		Name:            nutrient.Name,
		Unit:            nutrient.Unit,
		WeightedTMI:     round2(weightedTMI),
		NutrientDensity: round2(nutrientDensity),
		SupplyTarget:    round2(supplyTarget),
		ElasticityMin:   round2(elasticityMin),
		ElasticityMax:   round2(elasticityMax),
		MinUL:           minUL,
		SafetyCheck:     safetyResult.Message,
		SubgroupValues:  subgroupValues,
	}
}

func (s *NutritionServiceImpl) getEER(age int, sex string, activityLevel int) float64 {
	for _, nutrient := range s.nutrientData {
		eer := nutrient.GetEER(age, sex, activityLevel)
		if eer > 0 {
			return eer
		}
	}
	return 0
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}
