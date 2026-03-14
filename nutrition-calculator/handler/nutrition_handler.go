package handler

import (
	"net/http"
	"nutrition-calculator/model"
	"nutrition-calculator/service"

	"github.com/gin-gonic/gin"
)

// NutritionHandler 营养处理器
type NutritionHandler struct {
	calculator *service.NutritionCalculator
}

// NewNutritionHandler 创建新的营养处理器
func NewNutritionHandler() *NutritionHandler {
	return &NutritionHandler{
		calculator: service.NewNutritionCalculator(),
	}
}

// GetStandardData 获取标准营养素数据
// @Summary 获取2-5岁各年龄段标准营养素数据
// @Description 获取2-3岁和4-5岁两个年龄段的标准营养素密度数据
// @Tags 营养数据
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "标准营养素数据"
// @Router /api/v1/nutrition/standard [get]
func (h *NutritionHandler) GetStandardData(c *gin.Context) {
	data := model.GetStandardAgeGroupData()
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "获取成功",
		"data":    data,
	})
}

// CalculateWeightedNutrients 计算加权营养素密度
// @Summary 按能量加权平均计算合并营养素密度
// @Description 根据各年龄段的权重，使用能量加权平均法计算合并营养素密度
// @Tags 营养计算
// @Accept json
// @Produce json
// @Param request body model.WeightedNutrientRequest true "加权计算请求参数"
// @Success 200 {object} map[string]interface{} "合并营养素密度结果"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Router /api/v1/nutrition/calculate/weighted [post]
func (h *NutritionHandler) CalculateWeightedNutrients(c *gin.Context) {
	var req model.WeightedNutrientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建权重map
	weights := make(map[string]float64)
	for _, agw := range req.AgeGroups {
		weights[agw.AgeGroup.Name] = agw.Weight
	}

	// 获取标准数据
	standardData := model.GetStandardAgeGroupData()

	// 计算加权营养素密度
	result, err := h.calculator.CalculateEnergyWeightedAverage(standardData, weights)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "计算成功",
		"data":    result,
	})
}

// CalculateNutritionTarget 计算营养目标
// @Summary 根据合并营养素密度推导营养目标
// @Description 根据合并营养素密度和能量目标，计算每日营养素摄入量目标
// @Tags 营养计算
// @Accept json
// @Produce json
// @Param request body model.CalculateTargetRequest true "计算营养目标请求参数"
// @Success 200 {object} map[string]interface{} "营养目标结果"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Router /api/v1/nutrition/calculate/target [post]
func (h *NutritionHandler) CalculateNutritionTarget(c *gin.Context) {
	var req model.CalculateTargetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 计算营养目标
	target, err := h.calculator.CalculateNutritionTarget(req.MergedNutrientDensity, req.EnergyTarget)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "计算成功",
		"data":    target,
	})
}

// Calculate25AgeGroupMerged 计算2-5岁合并营养目标（默认权重）
// @Summary 计算2-5岁合并营养目标
// @Description 使用默认权重（各年龄段各占50%）计算2-5岁合并营养目标
// @Tags 营养计算
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "2-5岁合并营养目标"
// @Failure 400 {object} map[string]interface{} "计算失败"
// @Router /api/v1/nutrition/calculate/25-merged [get]
func (h *NutritionHandler) Calculate25AgeGroupMerged(c *gin.Context) {
	target, err := h.calculator.Calculate25AgeGroupMerged()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "计算成功",
		"data":    target,
	})
}

// CalculateCustomMerged 自定义计算2-5岁合并营养目标
// @Summary 自定义权重计算2-5岁合并营养目标
// @Description 根据自定义权重计算2-5岁合并营养目标
// @Tags 营养计算
// @Accept json
// @Produce json
// @Param request body model.WeightedNutrientRequest true "自定义权重请求参数"
// @Success 200 {object} map[string]interface{} "2-5岁合并营养目标"
// @Failure 400 {object} map[string]interface{} "请求参数错误"
// @Router /api/v1/nutrition/calculate/custom-merged [post]
func (h *NutritionHandler) CalculateCustomMerged(c *gin.Context) {
	var req model.WeightedNutrientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	// 构建权重map
	weights := make(map[string]float64)
	for _, agw := range req.AgeGroups {
		weights[agw.AgeGroup.Name] = agw.Weight
	}

	// 获取标准数据
	standardData := model.GetStandardAgeGroupData()

	// 计算合并营养素密度
	mergedResult, err := h.calculator.CalculateEnergyWeightedAverage(standardData, weights)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	// 推导营养目标
	target, err := h.calculator.CalculateNutritionTarget(
		mergedResult.MergedNutrientDensity,
		mergedResult.TotalEnergyNeed,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "计算成功",
		"data":    target,
	})
}
