package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

const envConfigPath = "CONFIG_PATH"

type Config struct {
	Environment Environment `yaml:"environment"`
	Hosts       Hosts       `yaml:"hosts"`
	Postgres    Postgres    `yaml:"postgres"`
	Kafka       Kafka       `yaml:"kafka"`
}

// Kafka хранит адреса брокеров и параметры чтения топика данных датчиков.
type Kafka struct {
	LocalBrokers []string `yaml:"local_brokers"`
	// CellDataTopic топик данных датчиков по ячейкам.
	CellDataTopic string `yaml:"cell_data_topic"`
	// ConsumerGroup группа консюмеров: экземпляры сервиса делят партиции топика между собой.
	ConsumerGroup string `yaml:"consumer_group"`
}

// KafkaBrokers возвращает адреса брокеров Kafka.
func (c *Config) KafkaBrokers() []string {
	return c.Kafka.LocalBrokers
}

// Postgres хранит строку подключения к БД подсистемы.
type Postgres struct {
	LocalDSN string `yaml:"local_dsn"`
}

// PostgresDSN возвращает строку подключения к БД.
func (c *Config) PostgresDSN() string {
	return c.Postgres.LocalDSN
}

// Environment определяет, в каком окружении запускается приложение.
type Environment string

const (
	EnvironmentLocal Environment = "local"
)

func (e Environment) Valid() bool {
	return e == EnvironmentLocal
}

type Hosts struct {
	FactoryAnalyst `yaml:"factory_analyst"`
}

// FactoryAnalyst хранит адреса gRPC-сервера и grpc-gateway.
type FactoryAnalyst struct {
	LocalHost        string `yaml:"local_host"`
	LocalGatewayHost string `yaml:"local_gateway_host"`
}

// Host возвращает адрес gRPC-сервера.
func (c *Config) Host() string {
	return c.Hosts.FactoryAnalyst.LocalHost
}

// GatewayHost возвращает адрес grpc-gateway.
func (c *Config) GatewayHost() string {
	return c.Hosts.FactoryAnalyst.LocalGatewayHost
}

// LoadFromEnv читает .env (если он есть) и загружает конфиг по пути из CONFIG_PATH.
func LoadFromEnv() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	path := os.Getenv(envConfigPath)
	if path == "" {
		return nil, fmt.Errorf("env %s is not set", envConfigPath)
	}

	return Load(path)
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if !cfg.Environment.Valid() {
		return nil, fmt.Errorf("config %s: unknown environment %q, want %q",
			path, cfg.Environment, EnvironmentLocal)
	}

	switch {
	case cfg.Host() == "":
		return nil, fmt.Errorf("config %s: hosts.factory_analyst.local_host is empty", path)
	case cfg.GatewayHost() == "":
		return nil, fmt.Errorf("config %s: hosts.factory_analyst.local_gateway_host is empty", path)
	case cfg.PostgresDSN() == "":
		return nil, fmt.Errorf("config %s: postgres.local_dsn is empty", path)
	case len(cfg.KafkaBrokers()) == 0:
		return nil, fmt.Errorf("config %s: kafka.local_brokers is empty", path)
	case cfg.Kafka.CellDataTopic == "":
		return nil, fmt.Errorf("config %s: kafka.cell_data_topic is empty", path)
	case cfg.Kafka.ConsumerGroup == "":
		return nil, fmt.Errorf("config %s: kafka.consumer_group is empty", path)
	}

	return &cfg, nil
}
