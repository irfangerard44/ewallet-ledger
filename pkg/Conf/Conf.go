package Conf

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Conf struct {
	Server struct {
		Grpc int `mapstructure:"grpc"`
		Port int `mapstructure:"port"`
	} `mapstructure:"server"`

	Database struct {
		URL            string `mapstructure:"url"`
		MaxConnections int    `mapstructure:"max_connections"`
		MinConnections int    `mapstructure:"min_connections"`
	} `mapstructure:"database"`
	JWT struct {
		Secret string        `mapstructure:"secret"`
		TTL    time.Duration `mapstructure:"ttl"`
	} `mapstructure:"jwt"`
}

func LoadConfig() (Conf, error) {
	var config Conf

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Error reading Conf file: %v", err)
	}

	if err := viper.Unmarshal(&config); err != nil {
		return config, err
	}

	return config, nil
}
