package config

import "github.com/spf13/viper"

type AppConfig struct {
	ServerPort        string
	DatabaseHost      string
	DatabasePort      string
	DatabaseUser      string
	DatabasePassword  string
	DatabaseName      string
	DatabaseDriver    string
	KafkaBroker       string
	KafkaTopic        string
	KafkaGroupID      string
	KafkaClientID     string
	KafkaClientSecret string
}

func LoadConfig(path string) (*AppConfig, error) {
	var cfg *AppConfig
	viper.SetConfigName("app_config")
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	err := viper.ReadInConfig()
	if err != nil {
		panic(err)
	}
	err = viper.Unmarshal(&cfg)
	if err != nil {
		panic(err)
	}
	return cfg, err
}
