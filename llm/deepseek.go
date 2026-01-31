package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"cloudquantbot/market"
)

type AnalysisResult struct {
	Symbol string `json:"symbol"`
	Trend  string `json:"trend"`
	Risk   string `json:"risk"`
	Action string `json:"action"`
	Reason string `json:"reason"`
}

type DeepSeekAnalyzer struct {
	apiKey    string
	client    *http.Client
	model     string
	baseURL   string
	timeout   time.Duration
}

type DeepSeekRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type DeepSeekResponse struct {
	Choices []Choice `json:"choices"`
	Error   *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

type Choice struct {
	Message Message `json:"message"`
}

type AnalysisRequest struct {
	Symbol string `json:"symbol"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	MA5    float64 `json:"ma5"`
	MA20   float64 `json:"ma20"`
	MA60   float64 `json:"ma60"`
	RSI    float64 `json:"rsi"`
	MACD   float64 `json:"macd"`
	Signal float64 `json:"signal"`
	Hist   float64 `json:"hist"`
	Upper  float64 `json:"upper"`
	Middle float64 `json:"middle"`
	Lower  float64 `json:"lower"`
}

func NewDeepSeekAnalyzer(apiKey, model string, timeout time.Duration) *DeepSeekAnalyzer {
	return &DeepSeekAnalyzer{
		apiKey:  apiKey,
		client:  &http.Client{Timeout: timeout},
		model:   model,
		baseURL: "https://api.deepseek.com/v1/chat/completions",
		timeout: timeout,
	}
}

func (d *DeepSeekAnalyzer) Analyze(ctx context.Context, kline *market.KLine, indicator *market.Indicator) (*AnalysisResult, error) {
	prompt := d.buildPrompt(kline, indicator)

	req := DeepSeekRequest{
		Model: d.model,
		Messages: []Message{
			{
				Role:    "system",
				Content: "你是一个专业的A股量化交易分析师。请基于技术指标数据进行分析，只返回JSON格式的结果。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Stream: false,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", d.baseURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+d.apiKey)

	resp, err := d.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var dsResp DeepSeekResponse
	if err := json.Unmarshal(body, &dsResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if dsResp.Error != nil {
		return nil, fmt.Errorf("DeepSeek API error: %s", dsResp.Error.Message)
	}

	if len(dsResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return d.parseResponse(kline.Symbol, dsResp.Choices[0].Message.Content)
}

func (d *DeepSeekAnalyzer) buildPrompt(kline *market.KLine, indicator *market.Indicator) string {
	return fmt.Sprintf(`你是一个A股量化交易分析师。基于以下数据分析市场：

股票代码: %s
当前价格: %.2f
成交量: %d

技术指标:
- MA5: %.2f, MA20: %.2f, MA60: %.2f
- RSI(14): %.2f (超买>70, 超卖<30)
- MACD: %.4f (Signal: %.4f, Hist: %.4f)
- 布林带: 上%.2f 中%.2f 下%.2f

请分析：
1. 短期趋势判断（看涨/看跌/震荡）
2. 风险等级（低/中/高）
3. 建议操作（买入/卖出/观望）
4. 简要理由

仅返回JSON格式（不要包含markdown标记）：
{
  "trend": "看涨|看跌|震荡",
  "risk": "低|中|高",
  "action": "买入|卖出|观望",
  "reason": "..."
}`,
		kline.Symbol,
		kline.Close,
		kline.Volume,
		indicator.MA5, indicator.MA20, indicator.MA60,
		indicator.RSI,
		indicator.MACD, indicator.MACDSignal, indicator.MACDHist,
		indicator.BBUpper, indicator.BBMiddle, indicator.BBLower,
	)
}

func (d *DeepSeekAnalyzer) parseResponse(symbol, content string) (*AnalysisResult, error) {
	content = trimJSON(content)

	var result AnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to parse analysis result: %w", err)
	}

	result.Symbol = symbol
	return &result, nil
}

func trimJSON(content string) string {
	if len(content) >= 7 && content[:7] == "```json" {
		content = content[7:]
	}
	if len(content) >= 3 && content[:3] == "```" {
		content = content[3:]
	}
	if len(content) >= 3 && content[len(content)-3:] == "```" {
		content = content[:len(content)-3]
	}
	return content
}

func (d *DeepSeekAnalyzer) AnalyzeWithCache(ctx context.Context, kline *market.KLine, indicator *market.Indicator, cacheTTL time.Duration) (*AnalysisResult, error) {
	return d.Analyze(ctx, kline, indicator)
}
