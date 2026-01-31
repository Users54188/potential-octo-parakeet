package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/go-yaml/yaml"
)

type Config struct {
	Symbols []string          `yaml:"symbols"`
	Market  MarketConfig      `yaml:"market"`
	LLM     LLMConfig         `yaml:"llm"`
	DB      DBConfig          `yaml:"db"`
	Risk    RiskConfig        `yaml:"risk"`
	HTTP    HTTPConfig        `yaml:"http"`
	Logger  LoggerConfig      `yaml:"logger"`
}

type MarketConfig struct {
	Provider      string        `yaml:"provider"`
	UpdateInterval time.Duration `yaml:"update_interval"`
	KLinePeriods  []string      `yaml:"kline_periods"`
	CacheSize     int           `yaml:"cache_size"`
}

type LLMConfig struct {
	Provider  string        `yaml:"provider"`
	APIKey    string        `yaml:"api_key"`
	Model     string        `yaml:"model"`
	Timeout   time.Duration `yaml:"timeout"`
	CacheTTL  time.Duration `yaml:"cache_ttl"`
	MaxTokens int           `yaml:"max_tokens"`
}

type DBConfig struct {
	Type           string `yaml:"type"`
	Path           string `yaml:"path"`
	MaxConnections int    `yaml:"max_connections"`
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	User           string `yaml:"user"`
	Password       string `yaml:"password"`
	Database       string `yaml:"database"`
}

type RiskConfig struct {
	MaxLossPerTrade  float64 `yaml:"max_loss_per_trade"`
	MaxPositionSize  float64 `yaml:"max_position_size"`
	DailyLossLimit   float64 `yaml:"daily_loss_limit"`
	StopLossRatio    float64 `yaml:"stop_loss_ratio"`
	TakeProfitRatio  float64 `yaml:"take_profit_ratio"`
	MaxPositions     int     `yaml:"max_positions"`
}

type HTTPConfig struct {
	Listen     string        `yaml:"listen"`
	Timeout    time.Duration `yaml:"timeout"`
	CORSEnabled bool         `yaml:"cors_enabled"`
	CORSOrigins []string     `yaml:"cors_origins"`
}

type LoggerConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	cfg = cfg.expandEnvVars()

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

func (c *Config) expandEnvVars() Config {
	cfg := *c

	cfg.LLM.APIKey = expandEnv(cfg.LLM.APIKey)
	cfg.DB.Password = expandEnv(cfg.DB.Password)

	return cfg
}

func expandEnv(s string) string {
	if strings.HasPrefix(s, "${") && strings.HasSuffix(s, "}") {
		key := s[2 : len(s)-1]
		if val := os.Getenv(key); val != "" {
			return val
		}
	}
	return s
}

func (c *Config) validate() error {
	if len(c.Symbols) == 0 {
		return fmt.Errorf("no symbols configured")
	}

	if c.LLM.APIKey == "" {
		return fmt.Errorf("LLM API key is required")
	}

	if c.HTTP.Listen == "" {
		c.HTTP.Listen = "0.0.0.0:8080"
	}

	if c.DB.Path == "" {
		c.DB.Path = "./data/quant.db"
	}

	if c.LLM.Model == "" {
		c.LLM.Model = "deepseek-chat"
	}

	if c.LLM.Timeout == 0 {
		c.LLM.Timeout = 10 * time.Second
	}

	if c.Market.UpdateInterval == 0 {
		c.Market.UpdateInterval = 1 * time.Second
	}

	return nil
}
