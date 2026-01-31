# CloudQuantBot 开发指南

本文档提供 CloudQuantBot 的开发指南，包括代码规范、架构设计和扩展指南。

## 目录

- [开发环境设置](#开发环境设置)
- [代码规范](#代码规范)
- [项目架构](#项目架构)
- [模块说明](#模块说明)
- [添加新功能](#添加新功能)
- [测试指南](#测试指南)
- [性能优化](#性能优化)
- [贡献指南](#贡献指南)

## 开发环境设置

### 推荐工具

- **编辑器/IDE**: VS Code, GoLand
- **版本控制**: Git
- **代码格式化**: gofmt, goimports
- **代码检查**: golangci-lint, staticcheck
- **测试**: go test

### VS Code 配置

安装推荐的 VS Code 扩展：

- Go
- YAML
- GitLens
- Docker

创建 `.vscode/settings.json`:

```json
{
  "go.formatTool": "goimports",
  "go.lintTool": "golangci-lint",
  "go.lintOnSave": "workspace",
  "go.testFlags": ["-v"],
  "editor.formatOnSave": true,
  "editor.codeActionsOnSave": {
    "source.organizeImports": true
  }
}
```

### 安装开发工具

```bash
# 安装 Go 工具
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install honnef.co/go/tools/cmd/staticcheck@latest
```

## 代码规范

### 命名约定

- **包名**: 小写、简短、有意义的名称
  ```go
  package market  // ✓
  package Market  // ✗
  package marketData  // ✗
  ```

- **文件名**: 小写、下划线分隔
  ```go
  indicators.go  // ✓
  Indicators.go  // ✗
  indicators-test.go  // ✗
  ```

- **函数名**: 驼峰命名，导出的函数首字母大写
  ```go
  func CalculateMA() {}  // ✓ 导出
  func calculateMA() {}  // ✓ 私有
  ```

- **常量**: 驼峰命名，导出的常量首字母大写
  ```go
  const MaxConnections = 10  // ✓
  const max_connections = 10  // ✓ 私有
  ```

- **接口名**: 通常以 -er 结尾
  ```go
  type Aggregator interface {}  // ✓
  type DataProcessor interface {}  // ✓
  ```

### 代码风格

1. **格式化**
   ```bash
   gofmt -s -w .
   goimports -w .
   ```

2. **注释**
   - 所有导出的类型、函数、常量都需要注释
   - 注释说明"是什么"和"为什么"，而不是"怎么做"
   
   ```go
   // CalculateMA calculates the moving average for the given period
   func CalculateMA(closes []float64, period int) float64 {
       // implementation
   }
   ```

3. **错误处理**
   - 不要忽略错误
   - 使用 fmt.Errorf 包装错误上下文
   - 使用自定义错误类型
   
   ```go
   // ✓
   if err != nil {
       return fmt.Errorf("failed to connect to database: %w", err)
   }
   
   // ✗
   if err != nil {
       log.Println(err)
       return nil
   }
   ```

4. **并发**
   - 使用 context.Context 控取消
   - 使用 sync 保护共享数据
   - 避免数据竞争
   
   ```go
   func (s *SinaAggregator) Start(ctx context.Context) error {
       s.mu.Lock()
       defer s.mu.Unlock()
       
       go s.run(ctx)
       return nil
   }
   ```

## 项目架构

### 分层架构

```
┌─────────────────────────────────────┐
│        HTTP API Layer               │
│  (handlers.go, router.go)           │
└─────────────────────────────────────┘
                ↓
┌─────────────────────────────────────┐
│      Business Logic Layer           │
│  (strategy/, trading/, llm/)        │
└─────────────────────────────────────┘
                ↓
┌─────────────────────────────────────┐
│      Market Data Layer              │
│  (aggregator.go, feed.go)           │
└─────────────────────────────────────┘
                ↓
┌─────────────────────────────────────┐
│      Data Access Layer              │
│  (db/schema.go, models.go)          │
└─────────────────────────────────────┘
```

### 依赖关系

```
http/
  → llm/
  → market/
  → config/

market/
  → config/
  → logger/

llm/
  → market/

cmd/main.go
  → http/
  → market/
  → llm/
  → db/
  → config/
  → logger/
```

### 设计模式

1. **Repository Pattern** (数据访问层)
   ```go
   type Database struct {
       DB *sql.DB
   }
   
   func (d *Database) InsertKLine(kline KLineDB) error
   func (d *Database) GetKLines(symbol, period string) ([]KLineDB, error)
   ```

2. **Strategy Pattern** (策略层)
   ```go
   type Strategy interface {
       Execute(ctx context.Context, kline *KLine, indicator *Indicator) (*Signal, error)
   }
   
   type DeepSeekStrategy struct {}
   type TrendFollowingStrategy struct {}
   ```

3. **Observer Pattern** (市场数据推送)
   ```go
   type Feed struct {
       subscribers map[string][]chan *KLine
   }
   
   func (f *Feed) Subscribe(symbol string) <-chan *KLine
   func (f *Feed) Publish(kline *KLine)
   ```

## 模块说明

### market/ 模块

**职责**: 市场数据聚合、技术指标计算、实时数据推送

**核心组件**:
- `Aggregator`: 数据聚合器接口
- `Feed`: 发布-订阅模式的实时数据推送
- `Calculate*`: 技术指标计算函数

**扩展指南**:
添加新的数据源:

```go
// 1. 实现 Aggregator 接口
type NewDataAggregator struct {
    // fields
}

func (a *NewDataAggregator) Start(ctx context.Context) error {}
func (a *NewDataAggregator) Stop(ctx context.Context) error {}
func (a *NewDataAggregator) Subscribe(symbols []string) error {}
func (a *NewDataAggregator) GetSnapshot(ctx context.Context) (*MarketSnapshot, error) {}

// 2. 在 config.go 中添加配置项
type MarketConfig struct {
    Provider string `yaml:"provider"`
    // ... new provider configs
}

// 3. 在 main.go 中根据配置选择聚合器
var aggregator market.Aggregator
switch cfg.Market.Provider {
case "sina":
    aggregator = market.NewSinaAggregator(...)
case "newprovider":
    aggregator = market.NewNewDataAggregator(...)
}
```

### llm/ 模块

**职责**: DeepSeek AI 集成，市场分析

**核心组件**:
- `DeepSeekAnalyzer`: DeepSeek API 客户端
- `Analyze`: 执行 AI 分析

**扩展指南**:
添加新的 LLM 提供商:

```go
// 1. 定义通用接口
type LLMAnalyzer interface {
    Analyze(ctx context.Context, kline *KLine, indicator *Indicator) (*AnalysisResult, error)
}

// 2. 实现新提供商
type NewProviderAnalyzer struct {
    apiKey string
    client *http.Client
}

func (a *NewProviderAnalyzer) Analyze(ctx context.Context, kline *KLine, indicator *Indicator) (*AnalysisResult, error) {
    // implementation
}

// 3. 在 config.go 中添加配置
type LLMConfig struct {
    Provider string `yaml:"provider"`
    // ... new provider configs
}
```

### db/ 模块

**职责**: 数据持久化、数据模型定义

**核心组件**:
- `Database`: 数据库操作封装
- `Schema`: 数据库表结构定义

**扩展指南**:
添加新的表:

```go
// 1. 在 schema.go 中定义表结构
const schemaNewTable = `
CREATE TABLE IF NOT EXISTS new_table (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    field1 VARCHAR(20) NOT NULL,
    field2 REAL NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

// 2. 在 InitSchema 中添加
func InitSchema(db *sql.DB) error {
    schemas := []string{
        schemaKLines,
        schemaIndicators,
        schemaNewTable,  // 新增
    }
    // ...
}

// 3. 在 models.go 中定义数据模型
type NewTableDB struct {
    ID        int64     `json:"id"`
    Field1    string    `json:"field1"`
    Field2    float64   `json:"field2"`
    CreatedAt time.Time `json:"created_at"`
}

// 4. 在 init.go 中添加 CRUD 方法
func (d *Database) InsertNewTable(data NewTableDB) error {}
func (d *Database) GetNewTable(id int64) (*NewTableDB, error) {}
```

### http/ 模块

**职责**: HTTP API 端点、路由配置

**核心组件**:
- `Server`: HTTP 服务器
- `Handlers`: 请求处理函数

**扩展指南**:
添加新的 API 端点:

```go
// 1. 在 handlers.go 中添加处理函数
func (s *Server) HandleNewEndpoint(w http.ResponseWriter, r *http.Request) {
    // implementation
    respondJSON(w, http.StatusOK, responseData)
}

// 2. 在 router.go 中注册路由
mux.HandleFunc("GET /api/new-endpoint", func(w http.ResponseWriter, r *http.Request) {
    server.HandleNewEndpoint(w, r)
})

// 3. 在 models.go 中定义请求/响应模型
type NewRequest struct {
    Field1 string `json:"field1"`
}

type NewResponse struct {
    Field2 string `json:"field2"`
}
```

## 添加新功能

### 添加新的技术指标

1. 在 `market/indicators.go` 中实现计算函数:

```go
// CalculateKDJ calculates KDJ indicator
func CalculateKDJ(closes, highs, lows []float64, period int) (k, d, j float64) {
    // implementation
    return k, d, j
}
```

2. 添加单元测试:

```go
func TestCalculateKDJ(t *testing.T) {
    tests := []struct {
        name   string
        closes []float64
        highs  []float64
        lows   []float64
        period int
    }{
        // test cases
    }
    // implementation
}
```

3. 在 `market/aggregator.go` 中集成到数据流:

```go
func (s *SinaAggregator) calculateIndicators(closes []float64) *Indicator {
    // existing indicators
    
    // new indicator
    kdjK, kdjD, kdjJ := CalculateKDJ(closes, highs, lows, 9)
    indicator.KDJ_K = kdjK
    indicator.KDJ_D = kdjD
    indicator.KDJ_J = kdjJ
    
    return indicator
}
```

4. 更新数据模型:

```go
type Indicator struct {
    // existing fields
    KDJ_K float64 `json:"kdj_k"`
    KDJ_D float64 `json:"kdj_d"`
    KDJ_J float64 `json:"kdj_j"`
}
```

### 添加新的交易策略

1. 在 `strategy/` 中创建新文件:

```go
package strategy

type MyCustomStrategy struct {
    params map[string]interface{}
}

func (s *MyCustomStrategy) Execute(ctx context.Context, kline *market.KLine, indicator *market.Indicator) (*Signal, error) {
    // implementation
    return &Signal{
        Symbol:     kline.Symbol,
        Action:    "BUY",
        Confidence: 0.8,
        Reason:     "Custom strategy logic",
        Timestamp:  time.Now().Unix(),
    }, nil
}
```

2. 在 `config/strategies.go` 中添加配置:

```go
func DefaultStrategyConfigs() []StrategyConfig {
    return []StrategyConfig{
        // existing strategies
        {
            Name:    "my_custom_strategy",
            Type:    "custom",
            Enabled: false,
            Params: map[string]interface{}{
                "param1": "value1",
                "param2": 100,
            },
        },
    }
}
```

## 测试指南

### 单元测试

每个包都应该有对应的测试文件:

```go
// market/indicators_test.go
package market

import "testing"

func TestCalculateMA(t *testing.T) {
    // test cases
}
```

运行测试:

```bash
# 运行所有测试
go test ./...

# 运行指定包的测试
go test ./market -v

# 运行带覆盖率的测试
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### 集成测试

创建 `tests/` 目录存放集成测试:

```go
// tests/integration_test.go
package tests

import (
    "testing"
    "cloudquantbot/market"
)

func TestMarketDataFlow(t *testing.T) {
    // integration test
}
```

### 测试最佳实践

1. **表驱动测试**
   ```go
   func TestCalculateMA(t *testing.T) {
       tests := []struct {
           name     string
           closes   []float64
           period   int
           expected float64
       }{
           {"simple", []float64{1, 2, 3, 4, 5}, 5, 3},
           // more cases
       }
       
       for _, tt := range tests {
           t.Run(tt.name, func(t *testing.T) {
               result := CalculateMA(tt.closes, tt.period)
               if result != tt.expected {
                   t.Errorf("got %v, want %v", result, tt.expected)
               }
           })
       }
   }
   ```

2. **使用测试辅助函数**
   ```go
   func setupTestDB(t *testing.T) *sql.DB {
       db, err := sql.Open("sqlite3", ":memory:")
       if err != nil {
           t.Fatal(err)
       }
       return db
   }
   ```

3. **模拟外部依赖**
   ```go
   type MockLLMAnalyzer struct {
       result *llm.AnalysisResult
       err    error
   }
   
   func (m *MockLLMAnalyzer) Analyze(ctx context.Context, kline *market.KLine, indicator *market.Indicator) (*llm.AnalysisResult, error) {
       return m.result, m.err
   }
   ```

## 性能优化

### 1. 减少内存分配

```go
// ✗ 不好的做法
func processData() []float64 {
    var result []float64
    for i := 0; i < 1000; i++ {
        result = append(result, float64(i))
    }
    return result
}

// ✓ 好的做法
func processData() []float64 {
    result := make([]float64, 1000)
    for i := 0; i < 1000; i++ {
        result[i] = float64(i)
    }
    return result
}
```

### 2. 使用缓存

```go
type CachedAggregator struct {
    cache map[string]*MarketSnapshot
    ttl   time.Duration
    mu    sync.RWMutex
}

func (a *CachedAggregator) GetSnapshot(ctx context.Context) (*MarketSnapshot, error) {
    a.mu.RLock()
    if snapshot, ok := a.cache["key"]; ok && time.Since(snapshot.Timestamp) < a.ttl {
        a.mu.RUnlock()
        return snapshot, nil
    }
    a.mu.RUnlock()
    
    // fetch fresh data
    // ...
}
```

### 3. 使用连接池

```go
db, err := sql.Open("sqlite3", "./data/quant.db")
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### 4. 批量操作

```go
// ✗ 逐条插入
for _, kline := range klines {
    db.Exec("INSERT INTO klines VALUES (...)", kline)
}

// ✓ 批量插入
tx, _ := db.Begin()
for _, kline := range klines {
    tx.Exec("INSERT INTO klines VALUES (...)", kline)
}
tx.Commit()
```

### 5. 使用性能分析工具

```bash
# CPU profile
go test -cpuprofile=cpu.prof -memprofile=mem.prof ./...

# 分析
go tool pprof cpu.prof
go tool pprof mem.prof
```

## 贡献指南

### Pull Request 流程

1. Fork 项目
2. 创建特性分支
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. 编写代码和测试
   ```bash
   go test ./...
   ```

4. 格式化代码
   ```bash
   gofmt -s -w .
   goimports -w .
   ```

5. 提交代码
   ```bash
   git add .
   git commit -m "Add: description of your feature"
   ```

6. 推送到远程仓库
   ```bash
   git push origin feature/your-feature-name
   ```

7. 创建 Pull Request

### Commit Message 规范

```
<type>(<scope>): <subject>

<body>

<footer>
```

类型:
- `Add`: 新功能
- `Fix`: 修复 bug
- `Update`: 更新功能
- `Refactor`: 重构代码
- `Docs`: 文档更新
- `Test`: 测试相关
- `Chore`: 构建/工具链相关

示例:
```
Add(market): add KDJ indicator calculation

- Implement KDJ indicator calculation function
- Add unit tests for KDJ
- Update documentation

Closes #123
```

## 文档

- 在代码中添加详细注释
- 更新 README.md 说明变更
- 更新 API.md 添加新端点
- 更新 CONFIG.md 添加新配置项

## 资源

- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Go Wiki](https://github.com/golang/go/wiki)
- [Go Blog](https://go.dev/blog/)
