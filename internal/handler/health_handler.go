package handler

import (
	"heterogeneous-group-nutrition/internal/model/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health godoc
// @Summary 健康检查
// @Description 检查服务运行状态
// @Tags 系统
// @Produce json
// @Success 200 {object} response.HealthResponse
// @Router /api/v1/health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, response.HealthResponse{
		Code:    0,
		Message: "success",
		Data: &response.HealthData{
			Status:  "healthy",
			Version: "1.0.0",
		},
	})
}
