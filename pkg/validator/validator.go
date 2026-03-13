package validator

import (
	"errors"
	"heterogeneous-group-nutrition/internal/model/request"
)

type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

func (v *Validator) ValidateCalculateRequest(req *request.CalculateRequest) error {
	if len(req.Subgroups) == 0 {
		return errors.New("至少需要一个亚组")
	}

	for i, sg := range req.Subgroups {
		if sg.Age < 1 || sg.Age > 80 {
			return errors.New("年龄必须在1-80之间")
		}
		if sg.MaleCount < 0 {
			return errors.New("男性人数不能为负数")
		}
		if sg.FemaleCount < 0 {
			return errors.New("女性人数不能为负数")
		}
		if sg.MaleCount == 0 && sg.FemaleCount == 0 {
			return errors.New("亚组人数不能为零")
		}
		if sg.ActivityLevel < 1 || sg.ActivityLevel > 3 {
			return errors.New("活动水平必须在1-3之间")
		}
		_ = i
	}

	if req.CVIntake != 0 && (req.CVIntake < 0.05 || req.CVIntake > 0.25) {
		return errors.New("摄入量变异系数必须在0.05-0.25之间")
	}

	if req.SupplyFactor != 0 && (req.SupplyFactor < 1.0 || req.SupplyFactor > 1.5) {
		return errors.New("供应系数必须在1.0-1.5之间")
	}

	if req.ElasticityRange != 0 && (req.ElasticityRange < 0.05 || req.ElasticityRange > 0.20) {
		return errors.New("弹性范围必须在0.05-0.20之间")
	}

	return nil
}
