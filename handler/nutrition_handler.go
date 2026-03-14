package handler

import (
	"net/http"
	"strconv"

	"nutrition-goal-system/models"
	"nutrition-goal-system/service"

	"github.com/gin-gonic/gin"
)

type NutritionHandler struct {
	service *service.NutritionService
}

func NewNutritionHandler(service *service.NutritionService) *NutritionHandler {
	return &NutritionHandler{service: service}
}

type CalculateRequest struct {
	MinAge int `json:"minAge" example:"2"`
	MaxAge int `json:"maxAge" example:"5"`
}

type CalculateResponse struct {
	Code    int                          `json:"code"`
	Message string                       `json:"message"`
	Data    *models.MergedNutritionResponse `json:"data"`
}

// CalculateMergedNutrition godoc
// @Summary 计算2-5岁合并营养目标
// @Description 使用营养素密度法，按能量加权平均计算合并年龄段营养目标
// @Tags 营养目标计算
// @Accept json
// @Produce json
// @Param request body CalculateRequest true "计算参数"
// @Success 200 {object} CalculateResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/calculate [post]
func (h *NutritionHandler) CalculateMergedNutrition(c *gin.Context) {
	var req CalculateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "请求参数错误: " + err.Error(),
		})
		return
	}

	if req.MinAge < 2 || req.MaxAge > 5 || req.MinAge > req.MaxAge {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "年龄范围必须在2-5岁之间，且最小年龄不能大于最大年龄",
		})
		return
	}

	var ages []int
	for age := req.MinAge; age <= req.MaxAge; age++ {
		ages = append(ages, age)
	}

	result, err := h.service.CalculateEnergyWeightedDensity(ages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "计算失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, CalculateResponse{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// GetAgeData godoc
// @Summary 获取单个年龄段营养数据
// @Description 获取指定年龄的营养素数据
// @Tags 营养数据查询
// @Produce json
// @Param age path int true "年龄 (2-5)"
// @Success 200 {object} models.ApiResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /api/v1/age/{age} [get]
func (h *NutritionHandler) GetAgeData(c *gin.Context) {
	ageStr := c.Param("age")
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "年龄参数无效",
		})
		return
	}

	if age < 2 || age > 5 {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "年龄必须在2-5岁之间",
		})
		return
	}

	data, err := h.service.LoadAgeData(age)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "加载数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data":    data,
	})
}

// GetEnergyWeights godoc
// @Summary 获取能量权重分布
// @Description 获取指定年龄段范围内各年龄的能量权重
// @Tags 营养数据查询
// @Produce json
// @Param minAge query int false "最小年龄" default(2)
// @Param maxAge query int false "最大年龄" default(5)
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /api/v1/weights [get]
func (h *NutritionHandler) GetEnergyWeights(c *gin.Context) {
	minAge, _ := strconv.Atoi(c.DefaultQuery("minAge", "2"))
	maxAge, _ := strconv.Atoi(c.DefaultQuery("maxAge", "5"))

	if minAge < 2 || maxAge > 5 || minAge > maxAge {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "年龄范围必须在2-5岁之间",
		})
		return
	}

	var ages []int
	for age := minAge; age <= maxAge; age++ {
		ages = append(ages, age)
	}

	ageDataMap, err := h.service.LoadMultipleAgeData(ages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "加载数据失败: " + err.Error(),
		})
		return
	}

	totalEnergy := 0.0
	energyDetails := make(map[int]map[string]interface{})

	for age, data := range ageDataMap {
		totalEnergy += data.Energy
		energyDetails[age] = map[string]interface{}{
			"energy": data.Energy,
		}
	}

	weights := make(map[int]float64)
	for age, data := range ageDataMap {
		weight := data.Energy / totalEnergy
		weights[age] = weight
		energyDetails[age]["weight"] = weight
	}

	c.JSON(http.StatusOK, gin.H{
		"code":           0,
		"message":        "success",
		"data": map[string]interface{}{
			"ageRange":      strconv.Itoa(minAge) + "-" + strconv.Itoa(maxAge) + "岁",
			"totalEnergy":   totalEnergy,
			"weights":       weights,
			"energyDetails": energyDetails,
		},
	})
}

// HealthCheck godoc
// @Summary 健康检查
// @Description 检查服务是否正常运行
// @Tags 系统
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func (h *NutritionHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "success",
		"data": map[string]interface{}{
			"status":  "healthy",
			"service": "nutrition-goal-system",
		},
	})
}
