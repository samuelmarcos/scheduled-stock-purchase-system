package config

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/viper"
)

type AppConfig struct {
	ServerPort       string `mapstructure:"SERVER_PORT"`
	DatabaseHost     string `mapstructure:"DATABASE_HOST"`
	DatabasePort     string `mapstructure:"DATABASE_PORT"`
	DatabaseUser     string `mapstructure:"DATABASE_USER"`
	DatabasePassword string `mapstructure:"DATABASE_PASSWORD"`
	DatabaseName     string `mapstructure:"DATABASE_NAME"`
	DatabaseDriver   string `mapstructure:"DATABASE_DRIVER"`
	KafkaBroker      string `mapstructure:"KAFKA_BROKER"`
	KafkaTopic       string `mapstructure:"KAFKA_TOPIC"`
	KafkaGroupID     string `mapstructure:"KAFKA_GROUP_ID"`
	KafkaClientID    string `mapstructure:"KAFKA_CLIENT_ID"`
	CotacoesPath     string `mapstructure:"COTACOES_PATH"`
}

func (c *AppConfig) DSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True",
		c.DatabaseUser, c.DatabasePassword, c.DatabaseHost, c.DatabasePort, c.DatabaseName)
}

func LoadConfig(path string) (*AppConfig, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	cfg := &AppConfig{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	// Valores padrão
	if cfg.ServerPort == "" {
		cfg.ServerPort = ":8080"
	} else if len(cfg.ServerPort) > 0 && cfg.ServerPort[0] != ':' {
		cfg.ServerPort = ":" + cfg.ServerPort
	}
	if cfg.DatabaseDriver == "" {
		cfg.DatabaseDriver = "mysql"
	}
	if cfg.DatabaseHost == "" {
		cfg.DatabaseHost = "localhost"
	}
	if cfg.DatabasePort == "" {
		cfg.DatabasePort = "3306"
	}
	if cfg.DatabaseUser == "" {
		cfg.DatabaseUser = "app"
	}
	if cfg.DatabaseName == "" {
		cfg.DatabaseName = "scheduled_stock_purchase"
	}
	if cfg.KafkaBroker == "" {
		cfg.KafkaBroker = "localhost:9092"
	}
	if cfg.KafkaTopic == "" {
		cfg.KafkaTopic = "tax-events"
	}
	if cfg.CotacoesPath == "" {
		cfg.CotacoesPath = filepath.Join(path, "cotacoes")
	}

	return cfg, nil
}
