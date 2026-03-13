// @title 混合人群营养目标设计系统 API
// @version 1.0
// @description 混合人群营养目标设计系统 - 基于七步计算法设计混合人群的营养摄入目标
// @host localhost:8080
// @BasePath /api/v1
package main

import (
	"fmt"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "heterogeneous-group-nutrition/docs"
	"heterogeneous-group-nutrition/internal/api/handler"
)

func main() {
	nutritionHandler := handler.NewNutritionHandler()

	http.HandleFunc("/api/v1/nutrition/calculate", nutritionHandler.Calculate)
	http.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	fmt.Println("Server starting on :8080...")
	fmt.Println("Swagger UI: http://localhost:8080/swagger/")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
