# CloudQuantBot HTTP API 文档

本文档提供 CloudQuantBot 的完整 HTTP API 参考文档。

## 基础信息

- **Base URL**: `http://localhost:8080`
- **Content-Type**: `application/json`
- **字符编码**: UTF-8

## 通用响应格式

### 成功响应
```json
{
  "status": "ok",
  "data": { ... }
}
```

### 错误响应
```json
{
  "error": "Error message"
}
```

## API 端点

### 1. 健康检查

检查服务运行状态。

**请求**
```http
GET /api/health
```

**响应**
```json
{
  "status": "ok",
  "timestamp": "2024-01-31T10:30:00Z"
}
```

**状态码**
- `200 OK`: 服务正常运行

---

### 2. 获取监控股票列表

获取当前监控的股票代码列表。

**请求**
```http
GET /api/symbols
```

**响应**
```json
{
  "symbols": [
    "sh600000",
    "sh601398",
    "sh600519"
  ]
}
```

**状态码**
- `200 OK`: 成功获取股票列表

---

### 3. 获取市场快照

获取所有监控股票的最新行情数据。

**请求**
```http
GET /api/snapshot
```

**响应**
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

**响应字段**
- `timestamp`: 数据时间戳
- `symbols`: 股票代码列表
- `data`: 股票数据映射
  - `price`: 最新价格
  - `change`: 涨跌幅（百分比）
  - `volume`: 成交量

**状态码**
- `200 OK`: 成功获取快照

---

### 4. 获取K线数据

获取指定股票的K线数据。

**请求**
```http
GET /api/kline/{symbol}?period=1m&limit=100
```

**路径参数**
- `symbol` (必需): 股票代码，如 `sh600000`

**查询参数**
- `period` (可选): K线周期，可选值: `1m`, `5m`, `15m`, `60m`, `1d`，默认 `1m`
- `limit` (可选): 返回数量，默认 100，最大 1000

**示例请求**
```http
GET /api/kline/sh600000?period=1m&limit=100
```

**响应**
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
      "ma20": 15.1,
      "ma60": 15.0,
      "rsi": 65.5,
      "macd": 0.05,
      "macd_signal": 0.03,
      "macd_hist": 0.02,
      "bb_upper": 15.40,
      "bb_middle": 15.20,
      "bb_lower": 15.00
    }
  }
]
```

**K线字段**
- `symbol`: 股票代码
- `period`: K线周期
- `timestamp`: K线时间戳
- `open`: 开盘价
- `high`: 最高价
- `low`: 最低价
- `close`: 收盘价
- `volume`: 成交量
- `indicators`: 技术指标（可选）

**技术指标字段**
- `ma5`, `ma20`, `ma60`: 移动平均线
- `rsi`: 相对强弱指标
- `macd`, `macd_signal`, `macd_hist`: MACD指标
- `bb_upper`, `bb_middle`, `bb_lower`: 布林带

**状态码**
- `200 OK`: 成功获取K线数据
- `400 Bad Request`: 缺少必需参数
- `404 Not Found`: 股票代码不存在

---

### 5. 获取技术指标

获取指定股票的最新技术指标。

**请求**
```http
GET /api/indicators/{symbol}?period=1d
```

**路径参数**
- `symbol` (必需): 股票代码，如 `sh600000`

**查询参数**
- `period` (可选): 周期，可选值: `1m`, `5m`, `15m`, `60m`, `1d`，默认 `1d`

**示例请求**
```http
GET /api/indicators/sh600000?period=1d
```

**响应**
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

**指标说明**

| 指标 | 说明 |
|------|------|
| `ma5` | 5日移动平均线 |
| `ma20` | 20日移动平均线 |
| `ma60` | 60日移动平均线 |
| `rsi` | RSI相对强弱指标 (14日) |
| `macd` | MACD指标值 |
| `macd_signal` | MACD信号线 (9日) |
| `macd_hist` | MACD直方图 |
| `bb_upper` | 布林带上轨 (20日, 2σ) |
| `bb_middle` | 布林带中轨 (20日MA) |
| `bb_lower` | 布林带下轨 (20日, 2σ) |

**状态码**
- `200 OK`: 成功获取指标
- `400 Bad Request`: 缺少必需参数
- `404 Not Found`: 股票代码不存在或无指标数据

---

### 6. AI 分析

使用 DeepSeek AI 对指定股票进行智能分析。

**请求**
```http
GET /api/analysis/{symbol}
```

**路径参数**
- `symbol` (必需): 股票代码，如 `sh600000`

**示例请求**
```http
GET /api/analysis/sh600000
```

**响应**
```json
{
  "symbol": "sh600000",
  "trend": "看涨",
  "risk": "低",
  "action": "买入",
  "reason": "RSI显示多头动能，MACD金叉形成，价格突破布林带上轨"
}
```

**响应字段**
- `symbol`: 股票代码
- `trend`: 趋势判断 (`看涨` | `看跌` | `震荡`)
- `risk`: 风险等级 (`低` | `中` | `高`)
- `action`: 建议操作 (`买入` | `卖出` | `观望`)
- `reason`: 分析理由

**状态码**
- `200 OK`: 分析成功
- `400 Bad Request`: 缺少必需参数
- `404 Not Found`: 股票代码不存在或数据不足
- `500 Internal Server Error`: AI 服务错误

**注意**
- 该端点调用 DeepSeek API，可能需要几秒钟
- 需要配置有效的 DEEPSEEK_API_KEY

---

### 7. 更新监控股票列表

添加或删除监控的股票。

**请求**
```http
POST /api/config/symbols
Content-Type: application/json
```

**请求体**
```json
{
  "action": "add",
  "symbols": ["sh600000", "sh601398"]
}
```

**请求字段**
- `action` (必需): 操作类型 (`add` | `remove`)
- `symbols` (必需): 股票代码列表

**响应**
```json
{
  "message": "symbols updated"
}
```

**状态码**
- `200 OK`: 更新成功
- `400 Bad Request`: 请求格式错误
- `405 Method Not Allowed`: 方法不允许

---

### 8. 获取系统指标

获取系统运行指标。

**请求**
```http
GET /api/metrics
```

**响应**
```json
{
  "uptime": 3600.5,
  "active_symbols": 10,
  "klines_stored": 1000,
  "analyses_made": 50
}
```

**指标说明**
- `uptime`: 运行时间（秒）
- `active_symbols`: 当前监控的股票数量
- `klines_stored`: 已存储的K线数量
- `analyses_made`: 已完成的AI分析次数

**状态码**
- `200 OK`: 成功获取指标

---

## 错误码

| 状态码 | 说明 |
|--------|------|
| `200 OK` | 请求成功 |
| `400 Bad Request` | 请求参数错误 |
| `404 Not Found` | 资源不存在 |
| `405 Method Not Allowed` | HTTP方法不允许 |
| `500 Internal Server Error` | 服务器内部错误 |

## 示例代码

### cURL 示例

```bash
# 健康检查
curl http://localhost:8080/api/health

# 获取股票列表
curl http://localhost:8080/api/symbols

# 获取市场快照
curl http://localhost:8080/api/snapshot

# 获取K线数据
curl http://localhost:8080/api/kline/sh600000?period=1m&limit=100

# 获取技术指标
curl http://localhost:8080/api/indicators/sh600000?period=1d

# AI 分析
curl http://localhost:8080/api/analysis/sh600000

# 更新股票列表
curl -X POST http://localhost:8080/api/config/symbols \
  -H "Content-Type: application/json" \
  -d '{"action":"add","symbols":["sh600000"]}'

# 获取系统指标
curl http://localhost:8080/api/metrics
```

### Python 示例

```python
import requests
import json

BASE_URL = "http://localhost:8080"

def health_check():
    response = requests.get(f"{BASE_URL}/api/health")
    return response.json()

def get_symbols():
    response = requests.get(f"{BASE_URL}/api/symbols")
    return response.json()

def get_snapshot():
    response = requests.get(f"{BASE_URL}/api/snapshot")
    return response.json()

def get_kline(symbol, period="1m", limit=100):
    params = {"period": period, "limit": limit}
    response = requests.get(f"{BASE_URL}/api/kline/{symbol}", params=params)
    return response.json()

def get_indicators(symbol, period="1d"):
    params = {"period": period}
    response = requests.get(f"{BASE_URL}/api/indicators/{symbol}", params=params)
    return response.json()

def analyze_stock(symbol):
    response = requests.get(f"{BASE_URL}/api/analysis/{symbol}")
    return response.json()

def update_symbols(action, symbols):
    data = {"action": action, "symbols": symbols}
    response = requests.post(
        f"{BASE_URL}/api/config/symbols",
        json=data,
        headers={"Content-Type": "application/json"}
    )
    return response.json()

def get_metrics():
    response = requests.get(f"{BASE_URL}/api/metrics")
    return response.json()

# 使用示例
if __name__ == "__main__":
    print("Health check:", health_check())
    print("Symbols:", get_symbols())
    print("Snapshot:", get_snapshot())
    print("K-line:", get_kline("sh600000"))
    print("Indicators:", get_indicators("sh600000"))
    print("Analysis:", analyze_stock("sh600000"))
    print("Metrics:", get_metrics())
```

### JavaScript 示例

```javascript
const BASE_URL = "http://localhost:8080";

async function healthCheck() {
  const response = await fetch(`${BASE_URL}/api/health`);
  return response.json();
}

async function getSymbols() {
  const response = await fetch(`${BASE_URL}/api/symbols`);
  return response.json();
}

async function getSnapshot() {
  const response = await fetch(`${BASE_URL}/api/snapshot`);
  return response.json();
}

async function getKline(symbol, period = "1m", limit = 100) {
  const params = new URLSearchParams({ period, limit });
  const response = await fetch(`${BASE_URL}/api/kline/${symbol}?${params}`);
  return response.json();
}

async function getIndicators(symbol, period = "1d") {
  const params = new URLSearchParams({ period });
  const response = await fetch(`${BASE_URL}/api/indicators/${symbol}?${params}`);
  return response.json();
}

async function analyzeStock(symbol) {
  const response = await fetch(`${BASE_URL}/api/analysis/${symbol}`);
  return response.json();
}

async function updateSymbols(action, symbols) {
  const response = await fetch(`${BASE_URL}/api/config/symbols`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action, symbols })
  });
  return response.json();
}

async function getMetrics() {
  const response = await fetch(`${BASE_URL}/api/metrics`);
  return response.json();
}

// 使用示例
(async () => {
  console.log("Health check:", await healthCheck());
  console.log("Symbols:", await getSymbols());
  console.log("Snapshot:", await getSnapshot());
  console.log("K-line:", await getKline("sh600000"));
  console.log("Indicators:", await getIndicators("sh600000"));
  console.log("Analysis:", await analyzeStock("sh600000"));
  console.log("Metrics:", await getMetrics());
})();
```

---

## WebSocket API (计划中)

未来版本将支持 WebSocket 实时推送。

```javascript
const ws = new WebSocket("ws://localhost:8080/ws");

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  console.log("Real-time data:", data);
};
```

---

## 限制和配额

- 请求频率: 无限制
- 单次返回最大K线数: 1000
- AI 分析超时: 30秒
- 支持的最大股票数: 100

---

## 版本历史

- **v1.0** (2024-01-31): 初始版本

---

## 支持

如有问题，请：
1. 查看 [README.md](README.md)
2. 提交 [Issue](https://github.com/yourusername/CloudQuantBot/issues)
3. 查看 [开发文档](DEVELOPMENT.md)
