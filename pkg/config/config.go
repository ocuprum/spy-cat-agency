package config

import (
	"errors"

	"github.com/spf13/viper"

	"github.com/ocuprum/spy-cat-agency/pkg/http"
	"github.com/ocuprum/spy-cat-agency/pkg/logger"
	"github.com/ocuprum/spy-cat-agency/pkg/postgres"
)

type Config struct {
	HTTP     http.Config     `mapstructure:",squash"`
	Logger   logger.Config   `mapstructure:",squash"`
	Postgres postgres.Config `mapstructure:",squash"`
}

func Load(path, fileName, cfgType string) (Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(fileName)
	viper.SetConfigType(cfgType)

	viper.AutomaticEnv()

	var configFileNotFoundError viper.ConfigFileNotFoundError
	if err := viper.ReadInConfig(); err != nil && !errors.As(err, &configFileNotFoundError) {
		return Config{}, nil
	}

	var cfg Config

	err := viper.Unmarshal(&cfg)

	return cfg, err
}
