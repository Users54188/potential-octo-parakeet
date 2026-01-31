# CloudQuantBot - A股高频AI量化交易系统

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

基于 Go 语言开发的高频 AI 量化交易系统，支持 DeepSeek AI 决策，从 0 开始训练 ML 模型，最终云端部署。

## 项目特色

- 🚀 **高性能**: Go 语言实现，毫秒级指标计算
- 🤖 **AI 驱动**: 集成 DeepSeek AI 进行市场分析
- 📊 **实时数据**: 连接东财/新浪实时行情源
- 📈 **技术指标**: 内置 MA、RSI、MACD、Bollinger Bands 等指标
- 💾 **数据持久化**: SQLite 数据库存储，支持 MySQL 扩展
- 🐳 **容器化**: Docker & Docker Compose 一键部署
- 🔌 **REST API**: 完整的 HTTP API 接口

## 快速开始

### 环境要求

- Go 1.24+
- SQLite 3
- Docker & Docker Compose (可选)
- DeepSeek API Key

### 本地运行

1. 克隆项目
```bash
git clone https://github.com/yourusername/CloudQuantBot.git
cd CloudQuantBot
```

2. 安装依赖
```bash
go mod download
```

3. 配置环境变量
```bash
export DEEPSEEK_API_KEY="your_api_key_here"
```

4. 运行程序
```bash
go run cmd/main.go
```

服务启动后访问 http://localhost:8080/api/health 检查状态。

### Docker 部署

1. 配置环境变量
```bash
export DEEPSEEK_API_KEY="your_api_key_here"
```

2. 启动服务
```bash
docker-compose up -d
```

3. 查看日志
```bash
docker-compose logs -f cloudquantbot
```

## 配置说明

配置文件位于 `config.yaml`，主要配置项：

### 监控股票列表
```yaml
symbols:
  - sh600000  # 平安银行
  - sh601398  # 工商银行
  # ... 添加更多股票代码
```

### DeepSeek LLM 配置
```yaml
llm:
  provider: "deepseek"
  api_key: "${DEEPSEEK_API_KEY}"  # 从环境变量读取
  model: "deepseek-chat"
  timeout: 10s
```

### 风险管理配置
```yaml
risk:
  max_loss_per_trade: 5.0      # 单笔最大亏损5块
  max_position_size: 50.0      # 单笔头寸最大50块
  daily_loss_limit: 20.0       # 日亏损限制20块
  stop_loss_ratio: 0.02        # 2%止损
```

详细配置说明请参考 [CONFIG.md](CONFIG.md)。

## HTTP API 文档

### 健康检查
```http
GET /api/health
```

**响应示例**:
```json
{
  "status": "ok",
  "timestamp": "2024-01-31T10:30:00Z"
}
```

### 获取监控股票列表
```http
GET /api/symbols
```

**响应示例**:
```json
{
  "symbols": ["sh600000", "sh601398"]
}
```

### 获取市场快照
```http
GET /api/snapshot
```

**响应示例**:
```json
{
  "timestamp": "2024-01-31T10:30:00Z",
  "symbols": ["sh600000"],
  "data": {
    "sh600000": {
      "price": 15.45,
      "change": 0.5,
      "volume": 50000000
    }
  }
}
```

### 获取K线数据
```http
GET /api/kline/{symbol}?period=1m&limit=100
```

**参数**:
- `symbol`: 股票代码 (如 sh600000)
- `period`: K线周期 (1m, 5m, 15m, 60m, 1d)
- `limit`: 返回数量 (默认100)

**响应示例**:
```json
[
  {
    "symbol": "sh600000",
    "period": "1m",
    "timestamp": "2024-01-31T10:30:00Z",
    "open": 15.40,
    "high": 15.50,
    "low": 15.35,
    "close": 15.45,
    "volume": 500000,
    "indicators": {
      "ma5": 15.2,
      "rsi": 65,
      "macd": 0.05
    }
  }
]
```

### 获取技术指标
```http
GET /api/indicators/{symbol}?period=1d
```

**响应示例**:
```json
{
  "ma5": 15.20,
  "ma20": 15.10,
  "ma60": 15.00,
  "rsi": 65.5,
  "macd": 0.05,
  "macd_signal": 0.03,
  "macd_hist": 0.02,
  "bb_upper": 15.40,
  "bb_middle": 15.20,
  "bb_lower": 15.00
}
```

### AI 分析
```http
GET /api/analysis/{symbol}
```

**响应示例**:
```json
{
  "symbol": "sh600000",
  "trend": "看涨",
  "risk": "低",
  "action": "买入",
  "reason": "RSI显示多头动能，MACD金叉形成"
}
```

### 系统指标
```http
GET /api/metrics
```

**响应示例**:
```json
{
  "uptime": 3600.5,
  "active_symbols": 10,
  "klines_stored": 1000,
  "analyses_made": 50
}
```

## 技术指标说明

### MA (移动平均线)
- **MA5**: 5日移动平均线
- **MA20**: 20日移动平均线
- **MA60**: 60日移动平均线

### RSI (相对强弱指标)
- 周期: 14日
- 超买: > 70
- 超卖: < 30

### MACD (指数平滑异同移动平均线)
- 快线: 12日 EMA
- 慢线: 26日 EMA
- 信号线: 9日 EMA

### Bollinger Bands (布林带)
- 中轨: 20日 MA
- 上下轨: ±2倍标准差

## 项目结构

```
CloudQuantBot/
├── cmd/
│   └── main.go                   # 程序入口
├── config/
│   ├── config.go                 # 配置管理
│   ├── brokers.go                # 交易所配置
│   └── strategies.go             # 策略配置
├── market/
│   ├── aggregator.go             # 数据聚合器
│   ├── indicators.go             # 技术指标计算
│   ├── feed.go                   # 实时行情推送
│   └── models.go                 # 数据结构
├── strategy/                      # 策略引擎
├── trading/                       # 交易执行
├── llm/
│   └── deepseek.go               # DeepSeek AI
├── http/
│   ├── handlers.go               # HTTP 处理
│   ├── router.go                 # 路由配置
│   └── models.go                 # API 模型
├── db/
│   ├── schema.go                 # 数据库 Schema
│   ├── models.go                 # 数据模型
│   └── init.go                   # 数据库初始化
├── logger/
│   └── logger.go                 # 日志系统
├── utils/
│   └── utils.go                  # 工具函数
├── config.yaml                   # 配置文件
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## 测试

运行所有测试:
```bash
go test ./...
```

运行指定包测试:
```bash
go test ./market -v
```

## 开发指南

### 代码规范
- 遵循 [Effective Go](https://go.dev/doc/effective_go)
- 使用 `gofmt` 格式化代码
- 函数和类型添加文档注释
- 错误处理要完善

### 添加新的技术指标
1. 在 `market/indicators.go` 中实现计算函数
2. 在 `market/aggregator.go` 中集成到数据流
3. 添加单元测试

### 添加新的数据源
1. 实现 `Aggregator` 接口
2. 在 `config.go` 中添加配置项
3. 更新文档

详细开发指南请参考 [DEVELOPMENT.md](DEVELOPMENT.md)。

## Phase 路线图

- [x] **Phase 1**: 基础架构与东财数据聚合 (当前)
  - [x] 数据聚合层
  - [x] 技术指标计算
  - [x] DeepSeek AI 集成
  - [x] HTTP API
  - [x] 数据库存储
- [ ] **Phase 2**: ML 特征工程 + XGBoost 模型训练
- [ ] **Phase 3**: 交易执行器 + 风险管理
- [ ] **Phase 4**: Admin 监控面板
- [ ] **Phase 5**: 云端部署 (MySQL + K8s)

## 贡献指南

欢迎提交 Issue 和 Pull Request！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 许可证

本项目采用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。

## 免责声明

本项目仅供学习和研究使用，不构成任何投资建议。量化交易有风险，投资需谨慎。

## 联系方式

- 作者: Your Name
- 邮箱: your.email@example.com
- 项目链接: [https://github.com/yourusername/CloudQuantBot](https://github.com/yourusername/CloudQuantBot)
