package config

import (
	"github.com/wb-go/wbf/config/cleanenv-port"
)

type Config struct {
	HTTPServerPort  string `yaml:"http_server_port" env:"HTTP_SERVER_PORT" env-default:"8080"`
	PostgresDSN     string `yaml:"postgres_dsn"      env:"POSTGRES_DSN"      env-required:"true"`
	LogLevel        string `yaml:"log_level"         env:"LOG_LEVEL"         env-default:"info"`
	CleanupInterval int    `yaml:"cleanup_interval_seconds" env:"CLEANUP_INTERVAL_SECONDS" env-default:"60"`
}

func Load() (*Config, error) {
	var cfg Config
	err := cleanenvport.Load(&cfg)
	return &cfg, err
}
