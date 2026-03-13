// @title 混合人群营养目标设计系统 API
// @version 1.0.0
// @description 为非均匀性混合人群制定微量营养素摄入目标的Web API服务
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @schemes http https

package main

import (
	"heterogeneous-group-nutrition/internal/handler"
	"heterogeneous-group-nutrition/internal/service"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func main() {
	// 初始化日志
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("无法初始化日志: %v", err)
	}
	defer logger.Sync()

	// 设置Gin模式
	mode := os.Getenv("GIN_MODE")
	if mode == "" {
		mode = gin.DebugMode
	}
	gin.SetMode(mode)

	// 创建Gin引擎
	r := gin.New()

	// 使用中间件
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(corsMiddleware())

	// 初始化服务
	nutritionService := service.NewNutritionService()

	// 初始化处理器
	healthHandler := handler.NewHealthHandler("1.0.0")
	nutritionHandler := handler.NewNutritionHandler(nutritionService, logger)

	// 注册路由
	registerRoutes(r, healthHandler, nutritionHandler)

	// 获取端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("服务器启动",
		zap.String("port", port),
		zap.String("swagger_url", "http://localhost:"+port+"/swagger/index.html"),
	)

	// 启动服务器
	if err := r.Run(":" + port); err != nil {
		logger.Fatal("服务器启动失败", zap.Error(err))
	}
}

// registerRoutes 注册路由
func registerRoutes(
	r *gin.Engine,
	healthHandler *handler.HealthHandler,
	nutritionHandler *handler.NutritionHandler,
) {
	// Swagger文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 健康检查
	r.GET("/health", healthHandler.HealthCheck)
	r.GET("/ready", healthHandler.ReadinessCheck)

	// API v1
	api := r.Group("/api/v1")
	{
		// 营养目标计算
		nutrition := api.Group("/nutrition")
		{
			nutrition.POST("/calculate", nutritionHandler.Calculate)
			nutrition.POST("/batch-calculate", nutritionHandler.BatchCalculate)
		}

		// 营养素列表
		api.GET("/nutrients", nutritionHandler.GetNutrients)
	}

	// 根路径重定向到Swagger
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/swagger/index.html")
	})
}

// corsMiddleware CORS中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
