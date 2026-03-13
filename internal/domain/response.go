package domain

// ResponseCode 响应码
type ResponseCode int

const (
	CodeSuccess ResponseCode = 0
	CodeError   ResponseCode = 1

	// 参数错误 400xxx
	CodeInvalidParam    ResponseCode = 400001
	CodeInvalidJSON     ResponseCode = 400002
	CodeValidationError ResponseCode = 400003
	CodeInvalidNutrient ResponseCode = 400004

	// 服务器错误 500xxx
	CodeInternalError    ResponseCode = 500001
	CodeCalculationError ResponseCode = 500002
)

// CodeMessage 响应码消息映射
var CodeMessage = map[ResponseCode]string{
	CodeSuccess:          "success",
	CodeError:            "error",
	CodeInvalidParam:     "请求参数错误",
	CodeInvalidJSON:      "JSON解析错误",
	CodeValidationError:  "数据验证失败",
	CodeInvalidNutrient:  "营养素数据不完整",
	CodeInternalError:    "内部服务器错误",
	CodeCalculationError: "计算错误",
}

// GetMessage 获取响应码对应的消息
func (c ResponseCode) GetMessage() string {
	if msg, exists := CodeMessage[c]; exists {
		return msg
	}
	return "未知错误"
}

// CalculateResponse 计算响应
type CalculateResponse struct {
	Code    ResponseCode       `json:"code"`
	Message string             `json:"message"`
	Data    *CalculationResult `json:"data"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data *CalculationResult) *CalculateResponse {
	return &CalculateResponse{
		Code:    CodeSuccess,
		Message: CodeSuccess.GetMessage(),
		Data:    data,
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code ResponseCode, message string) *CalculateResponse {
	if message == "" {
		message = code.GetMessage()
	}
	return &CalculateResponse{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

// ErrorResponse 错误响应（简化版）
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NutrientsResponse 营养素列表响应
type NutrientsResponse struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    *NutrientsData    `json:"data"`
}

// NutrientsData 营养素数据
type NutrientsData struct {
	Nutrients []NutrientInfo `json:"nutrients"`
	Count     int            `json:"count"`
}

// NutrientInfo 营养素信息
type NutrientInfo struct {
	Name string `json:"name"`
	Unit string `json:"unit"`
}

// NewNutrientsResponse 创建营养素列表响应
func NewNutrientsResponse(nutrients []NutrientInfo) *NutrientsResponse {
	return &NutrientsResponse{
		Code:    0,
		Message: "success",
		Data: &NutrientsData{
			Nutrients: nutrients,
			Count:     len(nutrients),
		},
	}
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
	Version   string `json:"version"`
}

// BatchCalculateResponse 批量计算响应
type BatchCalculateResponse struct {
	Code    ResponseCode         `json:"code"`
	Message string               `json:"message"`
	Data    *BatchCalculationResult `json:"data"`
}

// BatchCalculationResult 批量计算结果
type BatchCalculationResult struct {
	Results []*CalculationResult `json:"results"`
	Count   int                  `json:"count"`
}

// NewBatchSuccessResponse 创建批量成功响应
func NewBatchSuccessResponse(results []*CalculationResult) *BatchCalculateResponse {
	return &BatchCalculateResponse{
		Code:    CodeSuccess,
		Message: CodeSuccess.GetMessage(),
		Data: &BatchCalculationResult{
			Results: results,
			Count:   len(results),
		},
	}
}
