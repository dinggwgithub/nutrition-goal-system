package handler

import (
	"heterogeneous-group-nutrition/internal/domain"
	"heterogeneous-group-nutrition/internal/pkg/constants"
	"heterogeneous-group-nutrition/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NutritionHandler 营养处理器
type NutritionHandler struct {
	service service.NutritionService
	logger  *zap.Logger
}

// NewNutritionHandler 创建营养处理器
func NewNutritionHandler(svc service.NutritionService, logger *zap.Logger) *NutritionHandler {
	return &NutritionHandler{
		service: svc,
		logger:  logger,
	}
}

// Calculate 计算营养目标
// @Summary 计算混合人群营养目标
// @Description 根据人群结构和营养素标准，计算11种微量营养素的摄入目标
// @Tags 营养目标
// @Accept json
// @Produce json
// @Param request body domain.CalculateRequest true "计算请求"
// @Success 200 {object} domain.CalculateResponse
// @Failure 400 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /api/v1/nutrition/calculate [post]
func (h *NutritionHandler) Calculate(c *gin.Context) {
	var req domain.CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("请求参数绑定失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.NewErrorResponse(
			domain.CodeInvalidJSON,
			"JSON解析错误: "+err.Error(),
		))
		return
	}

	// 验证请求
	if err := h.service.ValidateRequest(&req); err != nil {
		h.logger.Warn("请求验证失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.NewErrorResponse(
			domain.CodeValidationError,
			err.Error(),
		))
		return
	}

	// 执行计算
	result, err := h.service.CalculateNutritionTargets(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error("计算失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.NewErrorResponse(
			domain.CodeCalculationError,
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, domain.NewSuccessResponse(result))
}

// BatchCalculate 批量计算营养目标
// @Summary 批量计算混合人群营养目标
// @Description 批量提交多年龄段数据，分别计算营养目标
// @Tags 营养目标
// @Accept json
// @Produce json
// @Param request body domain.BatchCalculateRequest true "批量计算请求"
// @Success 200 {object} domain.BatchCalculateResponse
// @Failure 400 {object} domain.ErrorResponse
// @Failure 500 {object} domain.ErrorResponse
// @Router /api/v1/nutrition/batch-calculate [post]
func (h *NutritionHandler) BatchCalculate(c *gin.Context) {
	var req domain.BatchCalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("请求参数绑定失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.NewErrorResponse(
			domain.CodeInvalidJSON,
			"JSON解析错误: "+err.Error(),
		))
		return
	}

	// 构建单个计算请求
	singleReq := &domain.CalculateRequest{
		CVIntake:     req.CVIntake,
		SupplyFactor: req.SupplyFactor,
		AgeGroups:    req.AgeGroups,
	}

	// 验证请求
	if err := h.service.ValidateRequest(singleReq); err != nil {
		h.logger.Warn("请求验证失败", zap.Error(err))
		c.JSON(http.StatusBadRequest, domain.NewErrorResponse(
			domain.CodeValidationError,
			err.Error(),
		))
		return
	}

	// 执行计算
	result, err := h.service.CalculateNutritionTargets(c.Request.Context(), singleReq)
	if err != nil {
		h.logger.Error("计算失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, domain.NewErrorResponse(
			domain.CodeCalculationError,
			err.Error(),
		))
		return
	}

	c.JSON(http.StatusOK, domain.NewBatchSuccessResponse([]*domain.CalculationResult{result}))
}

// GetNutrients 获取营养素列表
// @Summary 获取支持的营养素列表
// @Description 获取系统支持的11种微量营养素信息
// @Tags 营养目标
// @Produce json
// @Success 200 {object} domain.NutrientsResponse
// @Router /api/v1/nutrients [get]
func (h *NutritionHandler) GetNutrients(c *gin.Context) {
	nutrients := h.service.GetSupportedNutrients()

	var nutrientInfos []domain.NutrientInfo
	for _, name := range nutrients {
		nutrientInfos = append(nutrientInfos, domain.NutrientInfo{
			Name: name,
			Unit: constants.NutrientUnits[name],
		})
	}

	c.JSON(http.StatusOK, domain.NewNutrientsResponse(nutrientInfos))
}
