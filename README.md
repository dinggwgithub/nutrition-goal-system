# 混合人群营养目标设计系统

## 项目简介

本项目是一个基于 Go 语言开发的混合人群营养目标设计系统，用于为非均匀性混合人群（如包含不同年龄、性别、生理阶段的团体）制定科学的营养素摄入目标。系统采用营养素密度法，在保证群体中绝大多数成员（≥97.5%）营养充足的前提下，实现膳食供应的科学性、经济性与可行性。

## 核心功能

- **多年龄段人群支持**：支持输入多个不同年龄段的亚组数据
- **11种微量营养素计算**：钙、铁、锌、碘、维生素A、维生素C、维生素E、维生素B1、维生素B2、叶酸、尼克酸
- **七步法计算流程**：严格按照营养学方法论进行目标设计
- **RESTful API接口**：提供标准化的API接口供外部系统调用
- **Swagger UI集成**：提供交互式API文档和测试界面

## 技术栈

- **语言**：Go 1.21+
- **Web框架**：Gin
- **API文档**：Swagger (swaggo/swag)
- **数据格式**：JSON

## 快速开始

### 环境要求

- Go 1.21 或更高版本
- Make（可选，用于构建）

### 安装依赖

```bash
go mod download
```

### 运行项目

```bash
go run cmd/server/main.go
```

服务启动后访问：
- API服务：http://localhost:8081
- Swagger文档：http://localhost:8081/swagger/index.html

### 使用Swagger测试

1. 打开浏览器访问 http://localhost:8080/swagger/index.html
2. 找到 `/api/v1/nutrition/calculate` 接口
3. 点击 "Try it out" 按钮
4. 输入JSON格式的请求数据
5. 点击 "Execute" 执行计算

## API接口说明

### 计算混合人群营养目标

**请求**
```
POST /api/v1/nutrition/calculate
Content-Type: application/json
```

**请求体示例**
```json
{
  "subgroups": [
    {
      "age": 2,
      "male_count": 100,
      "female_count": 100,
      "activity_level": 2
    },
    {
      "age": 3,
      "male_count": 100,
      "female_count": 100,
      "activity_level": 2
    }
  ],
  "cv_intake": 0.10,
  "supply_factor": 1.15,
  "elasticity_range": 0.10
}
```

**响应示例**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_population": 400,
    "weighted_eer": 1225.0,
    "nutrients": [
      {
        "name": "钙",
        "unit": "mg/d",
        "weighted_tmi": 690.0,
        "nutrient_density": 563.27,
        "supply_target": 793.5,
        "elasticity_min": 714.15,
        "elasticity_max": 872.85,
        "min_ul": 1500,
        "safety_check": "通过"
      }
    ]
  }
}
```

## 计算方法论

系统采用七步法进行营养目标设计：

1. **定义人群结构与收集基础参数**：划分亚组，收集人数、EAR、EER等数据
2. **计算各亚组靶平均摄入量(TMI)**：`TMI = EAR × (1 + 2 × CV)`
3. **计算全人群加权平均TMI**：按人数加权平均
4. **计算全人群加权平均能量需要量(EER)**：按人数加权平均
5. **计算营养素密度目标**：`ND = (TMI_pop / EER_pop) × 1000`
6. **设定食谱供应目标与弹性范围**：考虑供应损耗系数
7. **安全性与合理性校验**：检查UL安全边界

## 项目结构

```
heterogeneous-group-nutrition-1/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── handler/                 # HTTP处理器
│   ├── model/                   # 数据模型
│   ├── service/                 # 业务逻辑
│   └── config/                  # 配置管理
├── docs/                        # Swagger文档
├── pkg/                         # 公共工具包
├── 混合人群营养目标设计的开发需求.md
├── 混合人群营养目标设计的架构设计.md
├── 混合人群营养目标设计的开发顺序规划.md
├── go.mod
├── go.sum
└── README.md
```

## 支持的营养素

| 序号 | 营养素名称 | 单位 |
|------|-----------|------|
| 1 | 钙 | mg/d |
| 2 | 铁 | mg/d |
| 3 | 锌 | mg/d |
| 4 | 碘 | ug/d |
| 5 | 维生素A | ugRAE/d |
| 6 | 维生素C | mg/d |
| 7 | 维生素E | mgα-TE/d |
| 8 | 维生素B1 | mg/d |
| 9 | 维生素B2 | mg/d |
| 10 | 叶酸 | ugDFE/d |
| 11 | 尼克酸 | mgNE/d |

## 适用场景

- 学校、企业、医院、养老院等集体食堂的膳食计划
- 预制餐食、营养配餐产品的研发与标准制定
- 公共卫生项目中针对特定人群的膳食指南编制
- 任何需要为异质性人群提供统一膳食指导的场景

## 许可证

MIT License
