package main

import (
	"log"
	"os"

	"nutrition-goal-system/docs"
	"nutrition-goal-system/handler"
	"nutrition-goal-system/service"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "."
	}

	nutritionService := service.NewNutritionService(dataDir)
	nutritionHandler := handler.NewNutritionHandler(nutritionService)

	r := gin.Default()

	r.Use(corsMiddleware())

	docs.SwaggerInfo.Title = "营养目标设计系统 API"
	docs.SwaggerInfo.Description = "基于营养素密度法的混合人群营养目标设计系统，支持2-5岁年龄段合并营养目标计算"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http"}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/health", nutritionHandler.HealthCheck)

	api := r.Group("/api/v1")
	{
		api.POST("/calculate", nutritionHandler.CalculateMergedNutrition)
		api.GET("/age/:age", nutritionHandler.GetAgeData)
		api.GET("/weights", nutritionHandler.GetEnergyWeights)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("服务器启动在 http://localhost:%s", port)
	log.Printf("Swagger UI 地址: http://localhost:%s/swagger/index.html", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
