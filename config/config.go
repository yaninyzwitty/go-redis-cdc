package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	ServerConfig Server      `yaml:"server"`
	RedisConfig  RedisConfig `yaml:"redis"`
}

type RedisConfig struct {
	RedisHost string `yaml:"redisHost"`
}

type Server struct {
	Port  int  `yaml:"appPort"`
	Debug bool `yaml:"debug"`
}

func (c *Config) LoadConfig(path string) error {
	// read the file by the path
	f, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config: %w", err)
	}

	err = yaml.Unmarshal(f, c)
	if err != nil {
		return fmt.Errorf("failed to parse config: %w", err)
	}

	return nil
}
