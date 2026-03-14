package main

import (
	"nutrition-calculator/handler"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "nutrition-calculator/docs"
)

// @title 混合人群营养目标设计系统 API
// @version 1.0
// @description 基于营养素密度法的2-5岁年龄段合并营养目标计算系统
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8888
// @BasePath /

// @schemes http
func main() {
	r := gin.Default()

	// 创建处理器
	nutritionHandler := handler.NewNutritionHandler()

	// API路由组
	api := r.Group("/api/v1")
	{
		// 营养数据相关接口
		nutrition := api.Group("/nutrition")
		{
			// 获取标准数据
			nutrition.GET("/standard", nutritionHandler.GetStandardData)

			// 计算接口
			nutrition.POST("/calculate/weighted", nutritionHandler.CalculateWeightedNutrients)
			nutrition.POST("/calculate/target", nutritionHandler.CalculateNutritionTarget)
			nutrition.GET("/calculate/25-merged", nutritionHandler.Calculate25AgeGroupMerged)
			nutrition.POST("/calculate/custom-merged", nutritionHandler.CalculateCustomMerged)
		}
	}

	// Swagger文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 根路径重定向到Swagger
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/swagger/index.html")
	})

	// 启动服务器
	r.Run(":8888")
}
