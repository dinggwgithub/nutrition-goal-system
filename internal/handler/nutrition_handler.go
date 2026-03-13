package handler

import (
	"heterogeneous-group-nutrition/internal/model/request"
	"heterogeneous-group-nutrition/internal/model/response"
	"heterogeneous-group-nutrition/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NutritionHandler struct {
	service service.NutritionService
}

func NewNutritionHandler(service service.NutritionService) *NutritionHandler {
	return &NutritionHandler{
		service: service,
	}
}

// Calculate godoc
// @Summary 计算混合人群营养目标
// @Description 根据输入的人群结构数据，计算11种微量营养素的混合人群营养目标
// @Tags 营养计算
// @Accept json
// @Produce json
// @Param request body request.CalculateRequest true "计算请求参数"
// @Success 200 {object} response.CalculateResponse
// @Failure 400 {object} response.CalculateResponse
// @Failure 500 {object} response.CalculateResponse
// @Router /api/v1/nutrition/calculate [post]
func (h *NutritionHandler) Calculate(c *gin.Context) {
	var req request.CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.CalculateResponse{
			Code:    1001,
			Message: "参数解析失败: " + err.Error(),
		})
		return
	}

	result, err := h.service.Calculate(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, response.CalculateResponse{
			Code:    1001,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.CalculateResponse{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}
