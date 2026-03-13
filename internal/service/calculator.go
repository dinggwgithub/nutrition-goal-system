package service

import "heterogeneous-group-nutrition/internal/model"

type Calculator interface {
	CalculateTMI(ear float64, cv float64) float64
	CalculateWeightedTMI(subgroups []model.Subgroup, nutrientName string) float64
	CalculateWeightedEER(subgroups []model.Subgroup) float64
	CalculateNutrientDensity(tmi float64, eer float64) float64
	CalculateSupplyTarget(tmi float64, sf float64) float64
	CalculateElasticRange(target float64, elasticity float64) (min, max float64)
	CheckUL(supplyMax float64, ulValues []float64) (bool, float64)
	FindNutrient(subgroup model.Subgroup, name string) *model.Nutrient
	GetTotalPopulation(subgroups []model.Subgroup) int
}
