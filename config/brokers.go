package config

type BrokerConfig struct {
	Name     string  `yaml:"name"`
	Type     string  `yaml:"type"`
	Enabled  bool    `yaml:"enabled"`
	APIKey   string  `yaml:"api_key"`
	Secret   string  `yaml:"secret"`
	EndPoint string  `yaml:"endpoint"`
	Fee      float64 `yaml:"fee"`
}

func DefaultBrokerConfigs() []BrokerConfig {
	return []BrokerConfig{
		{
			Name:     "simulator",
			Type:     "paper",
			Enabled:  true,
			APIKey:   "",
			Secret:   "",
			EndPoint: "",
			Fee:      0.001,
		},
	}
}
