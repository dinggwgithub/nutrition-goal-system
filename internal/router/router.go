package router

import (
	"heterogeneous-group-nutrition/internal/config"
	"heterogeneous-group-nutrition/internal/handler"
	"heterogeneous-group-nutrition/internal/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	nutritionService := service.NewNutritionService(cfg)
	nutritionHandler := handler.NewNutritionHandler(nutritionService)
	healthHandler := handler.NewHealthHandler()

	api := r.Group("/api/v1")
	{
		api.POST("/nutrition/calculate", nutritionHandler.Calculate)
		api.GET("/health", healthHandler.Health)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
