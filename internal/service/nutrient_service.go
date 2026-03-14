package service

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"nutrition/internal/model"
)

func LoadAgeGroupData(filePath string) (*model.AgeGroupData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var nutrientData model.NutrientData
	if err := json.Unmarshal(data, &nutrientData); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if len(nutrientData.Data.Subclass) == 0 {
		return nil, fmt.Errorf("no subclass data found")
	}

	subclass := nutrientData.Data.Subclass[0]
	ageGroup := &model.AgeGroupData{
		Age:      subclass.DsgValue.AvgAge,
		Energy:   subclass.DsgValue.AvgEnergy,
		Nutrient: make(map[string]model.NutrientValue),
	}

	for _, analyze := range subclass.Analyze {
		value := parseTargetValue(analyze.Target)
		ageGroup.Nutrient[analyze.Name] = model.NutrientValue{
			Name:   analyze.Name,
			Value:  value,
			EER:    analyze.EER,
			EAR:    analyze.EAR,
			Min:    analyze.Min,
			Max:    analyze.Max,
			Unit:   analyze.Unit,
			UL:     analyze.UL,
			PI:     analyze.PI,
			Target: analyze.Target,
		}
	}

	return ageGroup, nil
}

func parseTargetValue(target string) float64 {
	if strings.Contains(target, "~") {
		parts := strings.Split(target, "~")
		if len(parts) == 2 {
			min, _ := strconv.ParseFloat(parts[0], 64)
			max, _ := strconv.ParseFloat(parts[1], 64)
			return (min + max) / 2
		}
	}
	val, _ := strconv.ParseFloat(target, 64)
	return val
}

func CalculateMergedNutrition(ageGroups []*model.AgeGroupData) (*model.MergedResult, error) {
	if len(ageGroups) == 0 {
		return nil, fmt.Errorf("no age group data provided")
	}

	totalEnergy := 0.0
	for _, ag := range ageGroups {
		totalEnergy += ag.Energy
	}

	energyWeights := make(map[string]float64)
	for _, ag := range ageGroups {
		weight := ag.Energy / totalEnergy
		energyWeights[fmt.Sprintf("%d岁", ag.Age)] = math.Round(weight*10000) / 10000
	}

	nutrientMap := make(map[string][]model.NutrientValue)
	for _, ag := range ageGroups {
		for name, nv := range ag.Nutrient {
			nutrientMap[name] = append(nutrientMap[name], nv)
		}
	}

	nutrientDensity := make(map[string]model.Density)
	var mergedNutrients []model.MergedNutrient

	for name, values := range nutrientMap {
		if name == "能量" {
			continue
		}

		weightedSum := 0.0
		weightedEARSum := 0.0
		hasEAR := false
		unit := ""

		for i, nv := range values {
			if i == 0 {
				unit = nv.Unit
			}
			weight := ageGroups[i].Energy / totalEnergy
			weightedSum += nv.Value * weight
			if nv.EAR > 0 {
				weightedEARSum += nv.EAR * weight
				hasEAR = true
			}
		}

		avgEnergy := totalEnergy / float64(len(ageGroups))
		densityPer1000kcal := (weightedSum / avgEnergy) * 1000

		densityUnit := strings.Replace(unit, "/d", "", 1) + "/1000kcal"

		nutrientDensity[name] = model.Density{
			Per1000kcal: math.Round(densityPer1000kcal*100) / 100,
			Unit:        densityUnit,
		}

		mergedNutrient := model.MergedNutrient{
			Name:            name,
			Unit:            unit,
			MergedValue:     math.Round(weightedSum*100) / 100,
			NutrientDensity: math.Round(densityPer1000kcal*100) / 100,
			DensityUnit:     densityUnit,
		}

		if hasEAR {
			mergedNutrient.MergedEAR = math.Round(weightedEARSum*100) / 100
		}

		mergedNutrients = append(mergedNutrients, mergedNutrient)
	}

	result := &model.MergedResult{
		AgeRange:        "2-5岁",
		TotalEnergy:     totalEnergy / float64(len(ageGroups)),
		EnergyWeights:   energyWeights,
		NutrientDensity: nutrientDensity,
		MergedNutrients: mergedNutrients,
	}

	return result, nil
}
