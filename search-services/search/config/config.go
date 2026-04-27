package config

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	LogLevel string            `yaml:"log_level" env:"LOG_LEVEL" env-default:"INFO"`
	GRPC     GRPCServerConfig  `yaml:"grpc" validate:"required"`
	DB       DBConfig          `yaml:"db" validate:"required"`
	Words    WordsClientConfig `yaml:"words" validate:"required"`
	Index    IndexConfig       `yaml:"index" validate:"required"`
	Broker   BrokerConfig      `yaml:"broker" validate:"required"`
}

type GRPCServerConfig struct {
	Address         string        `yaml:"address" env:"GRPC_ADDRESS" env-default:":8082" validate:"required"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"GRPC_SHUTDOWN_TIMEOUT" env-default:"5s" validate:"gt=0"`
}

type DBConfig struct {
	Address string `yaml:"address" env:"DB_ADDRESS" validate:"required"`
}

type WordsClientConfig struct {
	Address string        `yaml:"address" env:"WORDS_ADDRESS" env-default:"localhost:8080" validate:"required"`
	Timeout time.Duration `yaml:"timeout" env:"WORDS_TIMEOUT" env-default:"5s" validate:"gt=0"`
}

type IndexConfig struct {
	TTL time.Duration `yaml:"ttl" env:"INDEX_TTL" env-default:"20s" validate:"gt=0"`
}

type BrokerConfig struct {
	Address string `yaml:"address" env:"BROKER_ADDRESS" env-default:"nats://localhost:4222" validate:"required"`
	Topic   string `yaml:"topic" env:"BROKER_TOPIC" env-default:"xkcd.db.updated" validate:"required"`
}

var cfgValidator = newConfigValidator()

func Load(configPath string) (*Config, error) {
	var cfg Config

	if configPath == "" {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			return nil, fmt.Errorf("read env: %w", err)
		}
	} else {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			return nil, fmt.Errorf("read config %q: %w", configPath, err)
		}
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (cfg *Config) Validate() error {
	if cfg == nil {
		return errors.New("config is nil")
	}

	if err := cfgValidator.Struct(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	return nil
}

func newConfigValidator() *validator.Validate {
	validate := validator.New(validator.WithRequiredStructEnabled())
	validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		tag := strings.Split(field.Tag.Get("yaml"), ",")[0]
		if tag == "" || tag == "-" {
			return field.Name
		}

		return tag
	})

	return validate
}
