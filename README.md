# 混合人群营养目标设计系统

## 项目简介
本项目是一个基于Go语言开发的混合人群营养目标设计系统，根据不同年龄段、性别、活动水平的人群结构数据，结合微量营养素的EAR/EER/UL标准值，科学计算混合人群的营养摄入目标。系统采用营养素密度法，确保在保证群体中绝大多数成员（≥97.5%）营养充足的前提下，实现膳食供应的科学性、经济性与可行性。

## 核心功能
- ✅ 支持11种微量营养素计算：钙、铁、锌、碘、维生素A、维生素C、维生素E、维生素B1、维生素B2、叶酸、尼克酸
- ✅ 实现七步科学计算法：TMI计算、加权平均、营养素密度、食谱目标、弹性范围、UL校验
- ✅ 提供RESTful API接口，支持JSON格式输入输出
- ✅ 集成Swagger UI，方便接口测试与文档查看
- ✅ 支持自定义参数：CV值、SF系数、弹性范围

## 快速开始

### 环境要求
- Go 1.18+
- Git

### 安装与运行

1. **克隆项目**
```bash
git clone <repository-url>
cd heterogeneous-group-nutrition
```

2. **安装依赖**
```bash
go mod tidy
```

3. **生成Swagger文档（可选）**
```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/server/main.go
```

4. **运行服务**
```bash
go run cmd/server/main.go
```

5. **访问Swagger UI**
打开浏览器访问：http://localhost:8080/swagger/index.html

## API使用说明

### 接口信息
- **URL**: `POST /api/v1/nutrition/calculate`
- **Content-Type**: `application/json`

### 请求参数
| 参数 | 类型 | 必填 | 默认值 | 说明 |
|------|------|------|--------|------|
| groups | array | 是 | - | 人群亚组数据数组 |
| cv | float | 否 | 0.10 | 摄入量变异系数 |
| sf | float | 否 | 1.15 | 供应/损耗系数 |
| elasticity | float | 否 | 0.10 | 操作弹性范围 |

### 亚组数据结构
```json
{
  "age": 2,
  "man": 10,
  "female": 10,
  "activity": 2,
  "eer": 1050,
  "nutrients": [
    {
      "name": "钙",
      "ear": 400,
      "ul": 1500,
      "unit": "mg/d"
    }
  ]
}
```

### 响应示例
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_population": 160,
    "nutrients": [
      {
        "name": "钙",
        "unit": "mg/d",
        "tmi_pop": 690.00,
        "eer_pop": 1225.00,
        "nd_pop": 563.27,
        "supply_target": 793.50,
        "elastic_range_min": 714.15,
        "elastic_range_max": 872.85,
        "ul_check": true,
        "min_ul": 1500.00
      }
    ]
  }
}
```

## 计算原理

### 核心公式
1. **各亚组靶平均摄入量**：`TMIᵢ = EARᵢ × (1 + 2 × CV)`
2. **全人群加权平均TMI**：`TMIₚₒₚ = Σ(Ni × TMIᵢ) / ΣNi`
3. **全人群加权平均EER**：`EERₚₒₚ = Σ(Ni × EERᵢ) / ΣNi`
4. **营养素密度**：`NDₚₒₚ = (TMIₚₒₚ / EERₚₒₚ) × 1000`
5. **食谱设计目标**：`食谱目标 = TMIₚₒₚ × SF`
6. **弹性范围**：`目标值 ± 10%`

### 安全校验
确保食谱供应目标上限低于所有亚组的最低UL值，留有安全余地。

## 项目结构
```
heterogeneous-group-nutrition/
├── cmd/
│   └── server/
│       └── main.go              # 程序入口
├── internal/
│   ├── api/                     # API层
│   ├── model/                   # 数据模型
│   ├── service/                 # 业务服务
│   └── util/                    # 工具函数
├── docs/                        # Swagger文档
├── go.mod
├── go.sum
└── README.md
```

## 使用示例

### 使用测试数据
项目提供了4个测试数据文件：
- `age_2.json` - 2岁人群数据
- `age_3.json` - 3岁人群数据
- `age_4.json` - 4岁人群数据
- `age_5.json` - 5岁人群数据

### 测试方法
1. 启动服务后，访问Swagger UI
2. 点击"Try it out"按钮
3. 将多个age_X.json文件中的数据整合成请求数组
4. 点击"Execute"执行计算

## 开发与贡献

### 本地开发
```bash
# 热重载开发（需要安装air）
air

# 运行单元测试
go test ./...

# 代码检查
go vet ./...
```

### 贡献指南
1. Fork本仓库
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证
MIT License

## 联系方式
如有问题或建议，请提交Issue或联系开发团队。

## 更新日志

### v1.0.0
- 初始版本发布
- 支持11种微量营养素计算
- 集成Swagger UI
- 实现七步计算法
