package main

import (
	"fmt"
	"heterogeneous-group-nutrition/internal/config"
	"heterogeneous-group-nutrition/internal/router"
	"log"

	_ "heterogeneous-group-nutrition/docs"
)

// @title 混合人群营养目标设计系统
// @version 1.0
// @description 基于Go语言的混合人群营养目标设计系统，用于为非均匀性混合人群制定科学的营养素摄入目标。
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @accept json
// @produce json
func main() {
	cfg := config.Load()

	r := router.SetupRouter(cfg)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("服务器启动在 http://localhost%s", addr)
	log.Printf("Swagger文档地址 http://localhost%s/swagger/index.html", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
