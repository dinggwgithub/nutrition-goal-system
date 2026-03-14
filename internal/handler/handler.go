package handler

import (
	"net/http"

	"nutrition/internal/model"
	"nutrition/internal/service"

	"github.com/gin-gonic/gin"
)

type NutritionHandler struct{}

func NewNutritionHandler() *NutritionHandler {
	return &NutritionHandler{}
}

// CalculateMerged godoc
// @Summary 计算2-5岁合并营养目标
// @Description 使用营养素密度法和能量加权平均算法计算2-5岁年龄段合并的营养目标
// @Tags 营养目标计算
// @Accept json
// @Produce json
// @Success 200 {object} model.MergedResult
// @Failure 500 {object} map[string]string
// @Router /nutrition/merged [get]
func (h *NutritionHandler) CalculateMerged(c *gin.Context) {
	files := []string{
		"age_2.json",
		"age_3.json",
		"age_4.json",
		"age_5.json",
	}

	var ageGroups []*model.AgeGroupData

	for _, file := range files {
		ag, err := service.LoadAgeGroupData(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "加载数据失败",
				"details": err.Error(),
			})
			return
		}
		ageGroups = append(ageGroups, ag)
	}

	result, err := service.CalculateMergedNutrition(ageGroups)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "计算合并营养目标失败",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
