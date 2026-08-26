package config

import (
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Port     string         `yaml:"port"`
	Postgres PostgresConfig `yaml:"postgres"`
}

type PostgresConfig struct {
	DSN string `yaml:"dsn"`
}

func Load() (Config, error) {
	file, err := os.ReadFile("config/config.yml")
	if err != nil {
		return Config{}, err
	}

	var config Config

	if err := yaml.Unmarshal(file, &config); err != nil {
		return Config{}, err
	}

	return config, nil
}
