package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

const defaultConfigPath = "./config.yaml"

type Config struct {
	Words WordsConfig `yaml:"words"`
}

type WordsConfig struct {
	GRPCPort int `yaml:"grpc_port" env:"PORT" env-default:"8080"`
}

func Load(useConfig bool) (*Config, error) {
	var cfg Config

	if useConfig {
		if err := cleanenv.ReadConfig(defaultConfigPath, &cfg); err != nil {
			return nil, fmt.Errorf("read config: %w", err)
		}

		return &cfg, nil
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read env: %w", err)
	}

	return &cfg, nil
}
