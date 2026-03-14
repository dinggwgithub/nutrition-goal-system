package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"nutrition-goal-system/models"
)

type NutritionService struct {
	dataDir string
}

func NewNutritionService(dataDir string) *NutritionService {
	return &NutritionService{dataDir: dataDir}
}

func (s *NutritionService) LoadAgeData(age int) (*models.AgeNutritionData, error) {
	filename := fmt.Sprintf("age_%d.json", age)
	filePath := filepath.Join(s.dataDir, filename)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件 %s: %v", filePath, err)
	}

	var response models.ApiResponse
	if err := json.Unmarshal(data, &response); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	if len(response.Data.Subclass) == 0 {
		return nil, fmt.Errorf("数据格式错误: 缺少subclass")
	}

	subclass := response.Data.Subclass[0]

	return &models.AgeNutritionData{
		Age:       age,
		Energy:    subclass.DsgValue.AvgEnergy,
		Nutrients: subclass.Analyze,
	}, nil
}

func (s *NutritionService) LoadMultipleAgeData(ages []int) (map[int]*models.AgeNutritionData, error) {
	result := make(map[int]*models.AgeNutritionData)
	for _, age := range ages {
		data, err := s.LoadAgeData(age)
		if err != nil {
			return nil, fmt.Errorf("加载年龄%d数据失败: %v", age, err)
		}
		result[age] = data
	}
	return result, nil
}

func (s *NutritionService) CalculateEnergyWeightedDensity(ages []int) (*models.MergedNutritionResponse, error) {
	ageDataMap, err := s.LoadMultipleAgeData(ages)
	if err != nil {
		return nil, err
	}

	totalEnergy := 0.0
	for _, data := range ageDataMap {
		totalEnergy += data.Energy
	}

	energyWeights := make(map[int]float64)
	for age, data := range ageDataMap {
		energyWeights[age] = data.Energy / totalEnergy
	}

	nutrientMap := make(map[string][]struct {
		age      int
		nutrient models.NutrientAnalyze
		energy   float64
	})

	for age, data := range ageDataMap {
		for _, nutrient := range data.Nutrients {
			nutrientMap[nutrient.Name] = append(nutrientMap[nutrient.Name], struct {
				age      int
				nutrient models.NutrientAnalyze
				energy   float64
			}{
				age:      age,
				nutrient: nutrient,
				energy:   data.Energy,
			})
		}
	}

	var mergedNutrients []models.MergedNutrientResult

	for name, nutrientList := range nutrientMap {
		if name == "能量" {
			mergedEnergy := 0.0
			for _, item := range nutrientList {
				weight := energyWeights[item.age]
				if item.nutrient.Eer != nil {
					mergedEnergy += *item.nutrient.Eer * weight
				}
			}
			mergedNutrients = append(mergedNutrients, models.MergedNutrientResult{
				Name:                  name,
				Unit:                  "kcal/d",
				MergedTarget:          mergedEnergy,
				EnergyWeightedDensity: mergedEnergy / totalEnergy * 1000,
				CalculationDetail:     s.buildEnergyCalcDetail(nutrientList, energyWeights),
			})
			continue
		}

		if strings.Contains(name, "亚油酸") || strings.Contains(name, "α-亚麻酸") {
			mergedTarget := 0.0
			unit := ""
			for _, item := range nutrientList {
				weight := energyWeights[item.age]
				var targetValue float64
				fmt.Sscanf(item.nutrient.Target, "%f", &targetValue)
				mergedTarget += targetValue * weight
				unit = item.nutrient.Unit
			}
			mergedNutrients = append(mergedNutrients, models.MergedNutrientResult{
				Name:                  name,
				Unit:                  unit,
				MergedTarget:          mergedTarget,
				EnergyWeightedDensity: mergedTarget,
				CalculationDetail:     s.buildPercentCalcDetail(name, nutrientList, energyWeights),
			})
			continue
		}

		mergedTarget, mergedEar, mergedUl, mergedPi, density, unit := s.calculateNutrientByDensity(nutrientList, energyWeights, totalEnergy)

		calcDetail := s.buildDensityCalcDetail(name, nutrientList, energyWeights, totalEnergy, mergedTarget, density)

		mergedNutrients = append(mergedNutrients, models.MergedNutrientResult{
			Name:                  name,
			Unit:                  unit,
			MergedTarget:          mergedTarget,
			MergedEar:             mergedEar,
			MergedUl:              mergedUl,
			MergedPi:              mergedPi,
			EnergyWeightedDensity: density,
			CalculationDetail:     calcDetail,
		})
	}

	sort.Slice(mergedNutrients, func(i, j int) bool {
		return mergedNutrients[i].Name < mergedNutrients[j].Name
	})

	ageRange := fmt.Sprintf("%d-%d岁", ages[0], ages[len(ages)-1])

	return &models.MergedNutritionResponse{
		AgeRange:        ageRange,
		TotalEnergy:     totalEnergy,
		MergedEnergy:    totalEnergy / float64(len(ages)),
		EnergyWeights:   energyWeights,
		MergedNutrients: mergedNutrients,
	}, nil
}

func (s *NutritionService) calculateNutrientByDensity(
	nutrientList []struct {
		age      int
		nutrient models.NutrientAnalyze
		energy   float64
	},
	energyWeights map[int]float64,
	totalEnergy float64,
) (float64, *float64, *float64, *float64, float64, string) {

	weightedDensity := 0.0
	unit := ""
	var mergedEar, mergedUl, mergedPi *float64

	for _, item := range nutrientList {
		weight := energyWeights[item.age]
		var targetValue float64
		fmt.Sscanf(item.nutrient.Target, "%f", &targetValue)

		density := targetValue / item.energy * 1000
		weightedDensity += density * weight

		unit = item.nutrient.Unit
	}

	mergedTarget := weightedDensity * totalEnergy / float64(len(nutrientList)) / 1000

	if len(nutrientList) > 0 {
		var earSum, ulSum, piSum float64
		var earCount, ulCount, piCount int

		for _, item := range nutrientList {
			if item.nutrient.Ear != nil {
				earSum += *item.nutrient.Ear * energyWeights[item.age]
				earCount++
			}
			if item.nutrient.Ul != nil {
				ulSum += *item.nutrient.Ul * energyWeights[item.age]
				ulCount++
			}
			if item.nutrient.Pi != nil {
				piSum += *item.nutrient.Pi * energyWeights[item.age]
				piCount++
			}
		}

		if earCount > 0 {
			earVal := earSum
			mergedEar = &earVal
		}
		if ulCount > 0 {
			ulVal := ulSum
			mergedUl = &ulVal
		}
		if piCount > 0 {
			piVal := piSum
			mergedPi = &piVal
		}
	}

	return mergedTarget, mergedEar, mergedUl, mergedPi, weightedDensity, unit
}

func (s *NutritionService) buildEnergyCalcDetail(
	nutrientList []struct {
		age      int
		nutrient models.NutrientAnalyze
		energy   float64
	},
	energyWeights map[int]float64,
) string {
	var details []string
	details = append(details, "能量加权平均计算:")
	for _, item := range nutrientList {
		weight := energyWeights[item.age]
		if item.nutrient.Eer != nil {
			details = append(details, fmt.Sprintf("  %d岁: %.0f kcal × 权重%.4f = %.2f",
				item.age, *item.nutrient.Eer, weight, *item.nutrient.Eer*weight))
		}
	}
	return strings.Join(details, "\n")
}

func (s *NutritionService) buildDensityCalcDetail(
	name string,
	nutrientList []struct {
		age      int
		nutrient models.NutrientAnalyze
		energy   float64
	},
	energyWeights map[int]float64,
	totalEnergy float64,
	mergedTarget float64,
	density float64,
) string {
	var details []string
	details = append(details, fmt.Sprintf("【%s】营养素密度法计算:", name))
	details = append(details, "")
	details = append(details, "步骤1: 计算各年龄段的营养素密度 (营养素量/能量×1000)")

	for _, item := range nutrientList {
		var targetValue float64
		fmt.Sscanf(item.nutrient.Target, "%f", &targetValue)
		ageDensity := targetValue / item.energy * 1000
		details = append(details, fmt.Sprintf("  %d岁: %s / %.0f × 1000 = %.4f %s/1000kcal",
			item.age, item.nutrient.Target, item.energy, ageDensity, item.nutrient.Unit))
	}

	details = append(details, "")
	details = append(details, "步骤2: 能量加权平均营养素密度")

	for _, item := range nutrientList {
		weight := energyWeights[item.age]
		var targetValue float64
		fmt.Sscanf(item.nutrient.Target, "%f", &targetValue)
		ageDensity := targetValue / item.energy * 1000
		details = append(details, fmt.Sprintf("  %d岁: %.4f × %.4f = %.4f",
			item.age, ageDensity, weight, ageDensity*weight))
	}

	details = append(details, fmt.Sprintf("  合并营养素密度: %.4f %s/1000kcal", density, nutrientList[0].nutrient.Unit))
	details = append(details, "")
	details = append(details, fmt.Sprintf("步骤3: 计算合并营养目标"))
	details = append(details, fmt.Sprintf("  合并目标 = %.4f × %.0f / 1000 = %.2f %s",
		density, totalEnergy/float64(len(nutrientList)), mergedTarget, nutrientList[0].nutrient.Unit))

	return strings.Join(details, "\n")
}

func (s *NutritionService) buildPercentCalcDetail(
	name string,
	nutrientList []struct {
		age      int
		nutrient models.NutrientAnalyze
		energy   float64
	},
	energyWeights map[int]float64,
) string {
	var details []string
	details = append(details, fmt.Sprintf("【%s】能量占比加权计算:", name))
	for _, item := range nutrientList {
		weight := energyWeights[item.age]
		var targetValue float64
		fmt.Sscanf(item.nutrient.Target, "%f", &targetValue)
		details = append(details, fmt.Sprintf("  %d岁: %.2f%%E × %.4f = %.4f%%E",
			item.age, targetValue, weight, targetValue*weight))
	}
	return strings.Join(details, "\n")
}
