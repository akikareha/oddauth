package config

import (
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Proxy struct {
		Addr   string `yaml:"addr"`
		Target string `yaml:"target"`
	} `yaml:"proxy"`

	Paths []string `yaml:"paths"`

	Auth struct {
		Username     string `yaml:"username"`
		PasswordHash string `yaml:"password-hash"`
	} `yaml:"auth"`
}

func Load(path string) *Config {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("failed to parse config: %v", err)
	}

	return &cfg
}
