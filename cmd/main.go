package main

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "nutrition/docs"
	"nutrition/internal/handler"
)

// @title 混合人群营养目标设计系统 API
// @version 1.0
// @description 基于Go语言的混合人群营养目标设计系统，实现2-5岁年龄段合并营养目标的计算
// @host localhost:8080
// @BasePath /api
func main() {
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	nutritionHandler := handler.NewNutritionHandler()

	api := r.Group("/api")
	{
		nutrition := api.Group("/nutrition")
		{
			nutrition.GET("/merged", nutritionHandler.CalculateMerged)
		}
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	log.Println("服务器启动在 http://localhost:8080")
	log.Println("Swagger UI 地址: http://localhost:8080/swagger/index.html")
	r.Run(":8080")
}
