package service

import "heterogeneous-group-nutrition/internal/model/response"

type NutritionService interface {
	Calculate(req interface{}) (*response.CalculationResult, error)
}
