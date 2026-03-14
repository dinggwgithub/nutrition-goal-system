package docs

import "github.com/swaggo/swag"

const docTemplate = `{
    "schemes": {{ marshal .Schemes }},
    "swagger": "2.0",
    "info": {
        "description": "基于营养素密度法的混合人群营养目标设计系统，支持2-5岁年龄段合并营养目标计算",
        "title": "营养目标设计系统 API",
        "contact": {},
        "version": "1.0"
    },
    "host": "{{.Host}}",
    "basePath": "{{.BasePath}}",
    "paths": {
        "/api/v1/calculate": {
            "post": {
                "description": "使用营养素密度法，按能量加权平均计算合并年龄段营养目标",
                "consumes": [
                    "application/json"
                ],
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "营养目标计算"
                ],
                "summary": "计算2-5岁合并营养目标",
                "parameters": [
                    {
                        "description": "计算参数",
                        "name": "request",
                        "in": "body",
                        "required": true,
                        "schema": {
                            "$ref": "#/definitions/handler.CalculateRequest"
                        }
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "$ref": "#/definitions/handler.CalculateResponse"
                        }
                    },
                    "400": {
                        "description": "Bad Request",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    },
                    "500": {
                        "description": "Internal Server Error",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    }
                }
            }
        },
        "/api/v1/age/{age}": {
            "get": {
                "description": "获取指定年龄的营养素数据",
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "营养数据查询"
                ],
                "summary": "获取单个年龄段营养数据",
                "parameters": [
                    {
                        "type": "integer",
                        "description": "年龄 (2-5)",
                        "name": "age",
                        "in": "path",
                        "required": true
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "$ref": "#/definitions/models.ApiResponse"
                        }
                    },
                    "400": {
                        "description": "Bad Request",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    },
                    "500": {
                        "description": "Internal Server Error",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    }
                }
            }
        },
        "/api/v1/weights": {
            "get": {
                "description": "获取指定年龄段范围内各年龄的能量权重",
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "营养数据查询"
                ],
                "summary": "获取能量权重分布",
                "parameters": [
                    {
                        "type": "integer",
                        "default": 2,
                        "description": "最小年龄",
                        "name": "minAge",
                        "in": "query"
                    },
                    {
                        "type": "integer",
                        "default": 5,
                        "description": "最大年龄",
                        "name": "maxAge",
                        "in": "query"
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    },
                    "400": {
                        "description": "Bad Request",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    }
                }
            }
        },
        "/health": {
            "get": {
                "description": "检查服务是否正常运行",
                "produces": [
                    "application/json"
                ],
                "tags": [
                    "系统"
                ],
                "summary": "健康检查",
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "type": "object",
                            "additionalProperties": true
                        }
                    }
                }
            }
        }
    },
    "definitions": {
        "handler.CalculateRequest": {
            "type": "object",
            "required": [
                "maxAge",
                "minAge"
            ],
            "properties": {
                "maxAge": {
                    "type": "integer",
                    "example": 5
                },
                "minAge": {
                    "type": "integer",
                    "example": 2
                }
            }
        },
        "handler.CalculateResponse": {
            "type": "object",
            "properties": {
                "code": {
                    "type": "integer"
                },
                "data": {
                    "$ref": "#/definitions/models.MergedNutritionResponse"
                },
                "message": {
                    "type": "string"
                }
            }
        },
        "models.ApiResponse": {
            "type": "object",
            "properties": {
                "code": {
                    "type": "integer"
                },
                "data": {
                    "$ref": "#/definitions/models.NutritionData"
                },
                "message": {
                    "type": "string"
                }
            }
        },
        "models.MergedNutrientResult": {
            "type": "object",
            "properties": {
                "calculationDetail": {
                    "type": "string"
                },
                "energyWeightedDensity": {
                    "type": "number"
                },
                "mergedEar": {
                    "type": "number"
                },
                "mergedPi": {
                    "type": "number"
                },
                "mergedTarget": {
                    "type": "number"
                },
                "mergedUl": {
                    "type": "number"
                },
                "name": {
                    "type": "string"
                },
                "unit": {
                    "type": "string"
                }
            }
        },
        "models.MergedNutritionResponse": {
            "type": "object",
            "properties": {
                "ageRange": {
                    "type": "string"
                },
                "energyWeights": {
                    "type": "object",
                    "additionalProperties": {
                        "type": "number"
                    }
                },
                "mergedEnergy": {
                    "type": "number"
                },
                "mergedNutrients": {
                    "type": "array",
                    "items": {
                        "$ref": "#/definitions/models.MergedNutrientResult"
                    }
                },
                "totalEnergy": {
                    "type": "number"
                }
            }
        },
        "models.NutritionData": {
            "type": "object",
            "properties": {
                "id": {
                    "type": "integer"
                },
                "name": {
                    "type": "string"
                },
                "subclass": {
                    "type": "array",
                    "items": {
                        "$ref": "#/definitions/models.Subclass"
                    }
                }
            }
        },
        "models.Subclass": {
            "type": "object",
            "properties": {
                "analyze": {
                    "type": "array",
                    "items": {
                        "$ref": "#/definitions/models.NutrientAnalyze"
                    }
                },
                "dsgValue": {
                    "$ref": "#/definitions/models.DsgValue"
                },
                "id": {
                    "type": "integer"
                },
                "sn": {
                    "type": "string"
                },
                "subtitle": {
                    "type": "string"
                },
                "tag": {
                    "type": "array",
                    "items": {
                        "type": "string"
                    }
                },
                "title": {
                    "type": "string"
                }
            }
        },
        "models.NutrientAnalyze": {
            "type": "object",
            "properties": {
                "ear": {
                    "type": "number"
                },
                "eer": {
                    "type": "number"
                },
                "max": {
                    "type": "number"
                },
                "min": {
                    "type": "number"
                },
                "name": {
                    "type": "string"
                },
                "pi": {
                    "type": "number"
                },
                "target": {
                    "type": "string"
                },
                "ul": {
                    "type": "number"
                },
                "unit": {
                    "type": "string"
                }
            }
        },
        "models.DsgValue": {
            "type": "object",
            "properties": {
                "avgAge": {
                    "type": "integer"
                },
                "avgEnergy": {
                    "type": "number"
                },
                "aveActivity": {
                    "type": "string"
                },
                "crowd": {
                    "type": "array",
                    "items": {
                        "$ref": "#/definitions/models.CrowdInfo"
                    }
                },
                "sex": {
                    "type": "string"
                }
            }
        },
        "models.CrowdInfo": {
            "type": "object",
            "properties": {
                "activity": {
                    "type": "integer"
                },
                "age": {
                    "type": "integer"
                },
                "female": {
                    "type": "integer"
                },
                "man": {
                    "type": "integer"
                }
            }
        }
    }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "",
	BasePath:         "",
	Schemes:          []string{},
	Title:            "营养目标设计系统 API",
	Description:      "基于营养素密度法的混合人群营养目标设计系统，支持2-5岁年龄段合并营养目标计算",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
	LeftDelim:        "{{",
	RightDelim:       "}}",
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
