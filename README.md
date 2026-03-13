# 混合人群营养目标设计系统

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![Gin Framework](https://img.shields.io/badge/Gin-1.9+-blue.svg)](https://gin-gonic.com)
[![Swagger](https://img.shields.io/badge/Swagger-OpenAPI%202.0-green.svg)](https://swagger.io)

一个基于Go语言的混合人群营养目标设计系统，用于为非均匀性混合人群（包含不同年龄、性别、活动水平的团体）制定11种微量营养素的摄入目标，并生成统一的营养素密度标准。

## 核心功能

- **科学计算方法**：基于营养学"七步法"计算流程，确保群体中绝大多数成员（≥97.5%）营养充足
- **11种微量营养素**：支持钙、铁、锌、碘、维生素A、维生素C、维生素E、维生素B1、维生素B2、叶酸、尼克酸的混合人群目标计算
- **营养素密度标准**：生成适用于目标人群的统一营养素密度标准（mg/1000kcal或μg/1000kcal）
- **安全边界检查**：自动检查营养目标是否超过各亚组的可耐受最高摄入量（UL）
- **Swagger UI集成**：提供在线API文档和测试界面

## 快速开始

### 环境要求

- Go 1.21 或更高版本
- Git

### 安装

```bash
# 克隆项目
git clone https://github.com/yourusername/heterogeneous-group-nutrition.git
cd heterogeneous-group-nutrition

# 安装依赖
go mod tidy

# 安装Swagger工具
go install github.com/swaggo/swag/cmd/swag@latest

# 生成Swagger文档
swag init -g cmd/server/main.go

# 运行服务
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动。

### 访问Swagger UI

打开浏览器访问：
```
http://localhost:8080/swagger/index.html
```

## API使用示例

### 计算营养目标

**请求：**
```bash
curl -X POST http://localhost:8080/api/v1/nutrition/calculate \
  -H "Content-Type: application/json" \
  -d '{
    "cv_intake": 0.10,
    "supply_factor": 1.15,
    "age_groups": [
      {
        "age": 2,
        "male_count": 100,
        "female_count": 100,
        "activity_level": 2,
        "nutrients": {
          "钙": {"ear": 400, "eer": 1050, "ul": 1500, "unit": "mg/d"},
          "铁": {"ear": 7, "eer": 1050, "ul": 25, "unit": "mg/d"},
          "锌": {"ear": 3.2, "eer": 1050, "ul": 9, "unit": "mg/d"},
          "碘": {"ear": 65, "eer": 1050, "ul": 200, "unit": "μg/d"},
          "维生素A": {"ear": 250, "eer": 1050, "ul": 700, "unit": "μgRAE/d"},
          "维生素C": {"ear": 35, "eer": 1050, "ul": 400, "unit": "mg/d"},
          "维生素E": {"ear": 0, "eer": 1050, "ul": 150, "unit": "mgα-TE/d"},
          "维生素B1": {"ear": 0.5, "eer": 1050, "ul": 0, "unit": "mg/d"},
          "维生素B2": {"ear": 0.6, "eer": 1050, "ul": 0, "unit": "mg/d"},
          "叶酸": {"ear": 130, "eer": 1050, "ul": 300, "unit": "μgDFE/d"},
          "尼克酸": {"ear": 5, "eer": 1050, "ul": 11, "unit": "mgNE/d"}
        }
      }
    ]
  }'
```

**响应：**
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_population": 200,
    "eer_pop": 1050.0,
    "cv_intake": 0.10,
    "supply_factor": 1.15,
    "nutrients": [
      {
        "nutrient_name": "钙",
        "unit": "mg/d",
        "tmi_pop": 480.0,
        "nd_pop": 457.14,
        "supply_target": 552.0,
        "acceptable_range": {
          "min": 480.0,
          "max": 607.2
        },
        "safety_check": {
          "ul_violation": false,
          "min_ul": 1500,
          "safety_margin": "safe"
        }
      }
    ],
    "subgroups": [
      {
        "age": 2,
        "gender": "male",
        "count": 100,
        "activity_level": 2,
        "eer": 1050
      }
    ]
  }
}
```

## 计算方法

系统采用营养学"七步法"计算流程：

### 步骤一：定义人群结构与收集基础参数
- 划分亚组（年龄、性别、活动水平）
- 收集各亚组人数、EAR、EER、UL

### 步骤二：计算各亚组的靶平均摄入量（TMIᵢ）
```
TMIᵢ = EARᵢ × (1 + 2 × CV)
```
- CV（变异系数）默认值为10%
- 保证率97.5%

### 步骤三：计算全人群加权平均靶摄入量（TMIₚₒₚ）
```
TMIₚₒₚ = Σ(Ni × TMIᵢ) / ΣNi
```

### 步骤四：计算全人群加权平均能量需要量（EERₚₒₚ）
```
EERₚₒₚ = Σ(Ni × EERᵢ) / ΣNi
```

### 步骤五：计算全人群营养素密度目标（NDₚₒₚ）
```
NDₚₒₚ = (TMIₚₒₚ / EERₚₒₚ) × 1000
```
单位：mg/1000kcal 或 μg/1000kcal

### 步骤六：设定食谱供应目标与操作弹性范围
```
食谱设计供应目标 = TMIₚₒₚ × SF
操作弹性范围 = 供应目标 × (1 ± 10%)
```
- SF（供应系数）默认1.15，范围1.1-1.2

### 步骤七：安全性与合理性校验
- 检查供应目标上限是否低于最敏感亚组的UL
- 确保留有安全余地

## 项目结构

```
heterogeneous-group-nutrition/
├── api/                    # API相关
│   └── swagger/            # Swagger文档
├── cmd/                    # 应用程序入口
│   └── server/
│       └── main.go         # 主程序入口
├── configs/                # 配置文件
│   ├── config.yaml         # 应用配置
│   └── nutrients.yaml      # 营养素标准配置
├── docs/                   # 文档目录
│   ├── 混合人群营养目标设计.md
│   ├── 混合人群营养目标设计的开发需求.md
│   ├── 混合人群营养目标设计的架构设计.md
│   └── 混合人群营养目标设计的开发顺序规划.md
├── internal/               # 内部代码
│   ├── config/             # 配置管理
│   ├── domain/             # 领域层（模型定义）
│   ├── handler/            # HTTP处理器层
│   ├── service/            # 业务逻辑层
│   └── pkg/                # 内部工具包
│       ├── constants/      # 常量定义
│       ├── utils/          # 工具函数
│       └── validator/      # 验证器
├── testdata/               # 测试数据
├── web/                    # 静态文件
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## 支持的微量营养素

| 营养素 | 单位 | 说明 |
|--------|------|------|
| 钙 | mg/d | 骨骼发育必需 |
| 铁 | mg/d | 血红蛋白合成 |
| 锌 | mg/d | 免疫功能和生长 |
| 碘 | μg/d | 甲状腺功能 |
| 维生素A | μgRAE/d | 视力和免疫功能 |
| 维生素C | mg/d | 抗氧化和免疫 |
| 维生素E | mgα-TE/d | 抗氧化 |
| 维生素B1 | mg/d | 能量代谢 |
| 维生素B2 | mg/d | 能量代谢 |
| 叶酸 | μgDFE/d | DNA合成 |
| 尼克酸 | mgNE/d | 能量代谢 |

## API接口列表

| 接口 | 方法 | 路径 | 说明 |
|------|------|------|------|
| 计算营养目标 | POST | /api/v1/nutrition/calculate | 核心计算接口 |
| 批量计算 | POST | /api/v1/nutrition/batch-calculate | 批量提交多年龄段数据 |
| 获取营养素列表 | GET | /api/v1/nutrients | 获取支持的11种营养素信息 |
| 健康检查 | GET | /health | 服务健康状态检查 |
| Swagger文档 | GET | /swagger/index.html | API文档和测试界面 |

## 测试

```bash
# 运行所有测试
go test ./... -v

# 运行测试并生成覆盖率报告
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# 运行基准测试
go test -bench=. ./...
```

## 配置

### 应用配置（configs/config.yaml）

```yaml
server:
  port: 8080
  mode: "debug"  # debug/release

log:
  level: "info"
  format: "json"

calculation:
  default_cv: 0.10              # 默认变异系数
  default_supply_factor: 1.15   # 默认供应系数
  acceptable_range_percent: 0.10 # 弹性范围百分比
  safety_margin_percent: 0.80   # 安全边界百分比
```

## 部署

### Docker部署

```bash
# 构建镜像
docker build -t heterogeneous-nutrition:latest .

# 运行容器
docker run -d -p 8080:8080 heterogeneous-nutrition:latest
```

### 二进制部署

```bash
# 构建二进制文件
make build

# 运行
./server
```

## 技术栈

- **Web框架**: [Gin](https://gin-gonic.com/) - 高性能Go Web框架
- **API文档**: [Swagger](https://swagger.io/) - OpenAPI规范
- **配置管理**: [Viper](https://github.com/spf13/viper) - 支持多格式配置
- **日志**: [Zap](https://github.com/uber-go/zap) - 高性能结构化日志
- **验证**: [go-playground/validator](https://github.com/go-playground/validator) - 请求参数验证
- **测试**: [Testify](https://github.com/stretchr/testify) - 单元测试框架

## 文档

- [混合人群营养目标设计](docs/混合人群营养目标设计.md) - 业务需求文档
- [开发需求文档](docs/混合人群营养目标设计的开发需求.md) - 详细功能需求
- [架构设计文档](docs/混合人群营养目标设计的架构设计.md) - 技术架构设计
- [开发顺序规划](docs/混合人群营养目标设计的开发顺序规划.md) - 开发计划

## 贡献

欢迎提交Issue和Pull Request。

## 许可证

MIT License

## 免责声明

本系统计算结果仅供参考，实际膳食计划需专业营养师审核。系统开发者不对因使用本系统而产生的任何后果承担责任。

## 联系方式

如有问题或建议，请通过以下方式联系：
- 邮箱：your.email@example.com
- GitHub Issues：[项目Issues页面](https://github.com/yourusername/heterogeneous-group-nutrition/issues)

---

**注意**: 本系统基于中国居民膳食营养素参考摄入量（DRIs）标准设计，使用时请确保输入的EAR、UL等数据符合最新标准。
