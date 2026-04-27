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
	LogLevel   string             `yaml:"log_level" env:"LOG_LEVEL" env-default:"INFO"`
	Words      WordsClientConfig  `yaml:"words" validate:"required"`
	Update     UpdateClientConfig `yaml:"update" validate:"required"`
	Search     SearchClientConfig `yaml:"search" validate:"required"`
	HTTPServer HTTPServerConfig   `yaml:"http_server" validate:"required"`
}

type SearchClientConfig struct {
	Address string        `yaml:"address" env:"SEARCH_ADDRESS" env-default:"localhost:8082" validate:"required"`
	Timeout time.Duration `yaml:"timeout" env:"SEARCH_TIMEOUT" env-default:"7s" validate:"gt=0"`
}

type WordsClientConfig struct {
	Address string        `yaml:"address" env:"WORDS_ADDRESS" env-default:"localhost:8080" validate:"required"`
	Timeout time.Duration `yaml:"timeout" env:"WORDS_TIMEOUT" env-default:"5s" validate:"gt=0"`
}

type UpdateClientConfig struct {
	Address string        `yaml:"address" env:"UPDATE_ADDRESS" env-default:"localhost:8081" validate:"required"`
	Timeout time.Duration `yaml:"timeout" env:"UPDATE_TIMEOUT" env-default:"300s" validate:"gt=0"`
}

type JWTConfig struct {
	AdminUser     string        `yaml:"admin_user" env:"ADMIN_USER" env-default:"admin"`
	AdminPassword string        `yaml:"admin_password" env:"ADMIN_PASSWORD" env-default:"password"`
	TokenSecret   string        `yaml:"token_secret" env:"TOKEN_SECRET" env-default:"super-secret-key"`
	TokenTTL      time.Duration `yaml:"token_ttl" env:"TOKEN_TTL" env-default:"2m"`
}

type HTTPServerConfig struct {
	Address               string        `yaml:"address" env:"API_ADDRESS" env-default:":8080" validate:"required"`
	Timeout               time.Duration `yaml:"timeout" env:"HTTP_SERVER_TIMEOUT" env-default:"7s" validate:"gt=0"`
	UpdateTimeout         time.Duration `yaml:"update_timeout" env:"HTTP_SERVER_UPDATE_TIMEOUT" env-default:"120s" validate:"gt=0"`
	ShutdownTimeout       time.Duration `yaml:"shutdown_timeout" env:"HTTP_SERVER_SHUTDOWN_TIMEOUT" env-default:"5s" validate:"gt=0"`
	SearchConcurrentLimit int           `yaml:"search_concurrent_limit" env:"SEARCH_CONCURRENCY" env-default:"10" validate:"gt=0"`
	SearchRate            int           `yaml:"search_rate" env:"SEARCH_RATE" env-default:"250" validate:"gt=0"`
	JWT                   JWTConfig     `yaml:"jwt"`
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
