package backend

import (
	"context"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Credentials struct {
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type ConnectionInfo struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
}

type Broker struct {
	Credentials
	ConnectionInfo
}

type Redis struct {
	Credentials
	ConnectionInfo
}

type Postgres struct {
	Credentials
	ConnectionInfo
}

type ServiceConfig struct {
	Broker   Broker   `yaml:"broker"`
	Redis    Redis    `yaml:"redis"`
	Postgres Postgres `yaml:"postgres"`
}

func LoadConfig(ctx context.Context) (*ServiceConfig, error) {
	baseDir, err := GetBaseDir(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load config. Base dir exists? %w", err)
	}

	content, err := os.ReadFile(baseDir + "/config.yaml")
	if err != nil {
		return nil, err
	}

	config := &ServiceConfig{}
	if err := yaml.Unmarshal(content, config); err != nil {
		return nil, err
	}

	return config, nil
}
