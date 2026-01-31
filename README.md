# CloudQuantBot - A股高频AI量化交易系统

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

基于 Go 语言开发的高频 AI 量化交易系统，支持 DeepSeek AI 决策，从 0 开始训练 ML 模型，最终云端部署。

## Project Features

- 🚀 **High Performance**: Built with Go, millisecond-level indicator calculations
- 🤖 **AI Powered**: Integrated with DeepSeek AI for market analysis
- 📊 **Real-time Data**: Connected to East Money/Sina real-time market data
- 📈 **Technical Indicators**: Built-in MA, RSI, MACD, Bollinger Bands, etc.
- 💾 **Data Persistence**: SQLite database with MySQL support
- 🐳 **Containerized**: Docker & Docker Compose ready
- 🔌 **REST API**: Complete HTTP API interface

## Quick Start

### Prerequisites

- Go 1.24+
- SQLite 3
- Docker & Docker Compose (optional)
- DeepSeek API Key

### Local Development

1. Clone the repository
```bash
git clone https://github.com/yourusername/CloudQuantBot.git
cd CloudQuantBot
```

2. Install dependencies
```bash
go mod download
```

3. Set environment variable
```bash
export DEEPSEEK_API_KEY="your_api_key_here"
```

4. Run the application
```bash
go run cmd/main.go
```

Visit http://localhost:8080/api/health to check the service status.

### Docker Deployment

1. Set environment variable
```bash
export DEEPSEEK_API_KEY="your_api_key_here"
```

2. Start the service
```bash
docker-compose up -d
```

3. View logs
```bash
docker-compose logs -f cloudquantbot
```

## Configuration

The configuration file is located at `config.yaml`. Key configuration items:

### Monitored Stocks
```yaml
symbols:
  - sh600000  # Ping An Bank
  - sh601398  # ICBC
  # ... add more stock codes
```

### DeepSeek LLM Configuration
```yaml
llm:
  provider: "deepseek"
  api_key: "${DEEPSEEK_API_KEY}"  # Read from environment variable
  model: "deepseek-chat"
  timeout: 10s
```

### Risk Management Configuration
```yaml
risk:
  max_loss_per_trade: 5.0      # Max loss per trade (5 yuan)
  max_position_size: 50.0      # Max position size (50 yuan)
  daily_loss_limit: 20.0       # Daily loss limit (20 yuan)
  stop_loss_ratio: 0.02        # 2% stop loss
```

For detailed configuration, please refer to [README-CN.md](README-CN.md) (Chinese documentation).

## HTTP API Documentation

### Health Check
```http
GET /api/health
```

### Get Monitored Stocks
```http
GET /api/symbols
```

### Get Market Snapshot
```http
GET /api/snapshot
```

### Get K-Line Data
```http
GET /api/kline/{symbol}?period=1m&limit=100
```

### Get Technical Indicators
```http
GET /api/indicators/{symbol}?period=1d
```

### AI Analysis
```http
GET /api/analysis/{symbol}
```

### System Metrics
```http
GET /api/metrics
```

## Technical Indicators

### MA (Moving Average)
- **MA5**: 5-day moving average
- **MA20**: 20-day moving average
- **MA60**: 60-day moving average

### RSI (Relative Strength Index)
- Period: 14 days
- Overbought: > 70
- Oversold: < 30

### MACD (Moving Average Convergence Divergence)
- Fast line: 12-day EMA
- Slow line: 26-day EMA
- Signal line: 9-day EMA

### Bollinger Bands
- Middle band: 20-day MA
- Upper/Lower bands: ±2 standard deviations

## Project Structure

```
CloudQuantBot/
├── cmd/
│   └── main.go                   # Application entry point
├── config/
│   ├── config.go                 # Configuration management
│   ├── brokers.go                # Exchange configuration
│   └── strategies.go             # Strategy configuration
├── market/
│   ├── aggregator.go             # Data aggregator
│   ├── indicators.go             # Technical indicators
│   ├── feed.go                   # Real-time feed
│   └── models.go                 # Data models
├── strategy/                      # Strategy engine
├── trading/                       # Trading execution
├── llm/
│   └── deepseek.go               # DeepSeek AI
├── http/
│   ├── handlers.go               # HTTP handlers
│   ├── router.go                 # Router configuration
│   └── models.go                 # API models
├── db/
│   ├── schema.go                 # Database schema
│   ├── models.go                 # Data models
│   └── init.go                   # Database initialization
├── logger/
│   └── logger.go                 # Logger
├── utils/
│   └── utils.go                  # Utility functions
├── config.yaml                   # Configuration file
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## Testing

Run all tests:
```bash
go test ./...
```

Run specific package tests:
```bash
go test ./market -v
```

## Development Guidelines

### Code Standards
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` to format code
- Add documentation comments for functions and types
- Complete error handling

For Chinese documentation and detailed guides, please refer to [README-CN.md](README-CN.md).

## Phase Roadmap

- [x] **Phase 1**: Basic Infrastructure & East Money Data Aggregation (Current)
  - [x] Data aggregation layer
  - [x] Technical indicators calculation
  - [x] DeepSeek AI integration
  - [x] HTTP API
  - [x] Database storage
- [ ] **Phase 2**: ML Feature Engineering + XGBoost Model Training
- [ ] **Phase 3**: Trading Executor + Risk Management
- [ ] **Phase 4**: Admin Monitoring Panel
- [ ] **Phase 5**: Cloud Deployment (MySQL + K8s)

## Contributing

Issues and Pull Requests are welcome!

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Disclaimer

This project is for learning and research purposes only and does not constitute any investment advice. Quantitative trading involves risks, please invest cautiously.

## Contact

- Author: Your Name
- Email: your.email@example.com
- Project Link: [https://github.com/yourusername/CloudQuantBot](https://github.com/yourusername/CloudQuantBot)
