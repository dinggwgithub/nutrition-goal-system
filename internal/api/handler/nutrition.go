package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"heterogeneous-group-nutrition/internal/model"
	"heterogeneous-group-nutrition/internal/service"
)

type NutritionHandler struct {
	service *service.NutritionService
}

func NewNutritionHandler() *NutritionHandler {
	return &NutritionHandler{
		service: service.NewNutritionService(),
	}
}

// Calculate 混合人群营养目标计算
// @Summary 计算混合人群营养目标
// @Description 根据七步计算法计算混合人群的11种微量营养素摄入目标
// @Tags 营养计算
// @Accept json
// @Produce json
// @Param request body []model.OriginalRequest true "人群数据数组(支持age_X.json格式)"
// @Success 200 {object} model.NutritionResponse
// @Router /nutrition/calculate [post]
func (h *NutritionHandler) Calculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeResponse(w, model.NutritionResponse{
			Code:    1,
			Message: "Failed to read request body",
		})
		return
	}
	defer r.Body.Close()

	var req model.NutritionRequest
	if err := json.Unmarshal(body, &req); err != nil || len(req.Groups) == 0 {
		var originalReqs []model.OriginalRequest
		if err := json.Unmarshal(body, &originalReqs); err != nil || len(originalReqs) == 0 {
			var singleReq model.OriginalRequest
			if err := json.Unmarshal(body, &singleReq); err != nil {
				writeResponse(w, model.NutritionResponse{
					Code:    1,
					Message: "Invalid request format",
				})
				return
			}
			originalReqs = []model.OriginalRequest{singleReq}
		}

		if len(originalReqs) > 0 {
			req = h.convertOriginalRequests(originalReqs)
		}
	}

	if len(req.Groups) == 0 {
		writeResponse(w, model.NutritionResponse{
			Code:    1,
			Message: "No group data provided",
		})
		return
	}

	result := h.service.Calculate(req)
	writeResponse(w, model.NutritionResponse{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

func (h *NutritionHandler) convertOriginalRequests(origReqs []model.OriginalRequest) model.NutritionRequest {
	var req model.NutritionRequest

	for _, orig := range origReqs {
		if len(orig.Data.Subclass) == 0 {
			continue
		}

		subclass := orig.Data.Subclass[0]
		if len(subclass.DsgValue.Crowd) == 0 {
			continue
		}

		crowd := subclass.DsgValue.Crowd[0]

		var nutrients []model.Nutrient
		for _, a := range subclass.Analyze {
			nutrient := model.Nutrient{
				Name: a.Name,
				EAR:  a.EAR,
				EER:  a.EER,
				UL:   a.UL,
				Unit: a.Unit,
			}
			nutrients = append(nutrients, nutrient)
		}

		sg := model.Subgroup{
			Age:       crowd.Age,
			Man:       crowd.Man,
			Female:    crowd.Female,
			Activity:  crowd.Activity,
			EER:       float64(subclass.DsgValue.AvgEnergy),
			Nutrients: nutrients,
		}

		for _, a := range subclass.Analyze {
			if a.Name == "能量" && a.EER > 0 {
				sg.EER = a.EER
				break
			}
		}

		req.Groups = append(req.Groups, sg)
	}

	return req
}

func writeResponse(w http.ResponseWriter, resp model.NutritionResponse) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "JSON encoding error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
