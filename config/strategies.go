package config

type StrategyConfig struct {
	Name     string                 `yaml:"name"`
	Type     string                 `yaml:"type"`
	Enabled  bool                   `yaml:"enabled"`
	Params   map[string]interface{} `yaml:"params"`
	Symbols  []string               `yaml:"symbols"`
	RiskLimit float64              `yaml:"risk_limit"`
}

func DefaultStrategyConfigs() []StrategyConfig {
	return []StrategyConfig{
		{
			Name:     "deepseek_ai",
			Type:     "llm",
			Enabled:  true,
			Params:   map[string]interface{}{
				"confidence_threshold": 0.7,
				"max_trades_per_day":   10,
			},
			Symbols:  []string{},
			RiskLimit: 50.0,
		},
		{
			Name:     "trend_following",
			Type:     "technical",
			Enabled:  false,
			Params:   map[string]interface{}{
				"ma_short":  5,
				"ma_long":   20,
				"rsi_entry": 30,
				"rsi_exit":  70,
			},
			Symbols:  []string{},
			RiskLimit: 30.0,
		},
	}
}
