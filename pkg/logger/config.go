package logger

type Config struct {
	Level string `mapstructure:"LOGGER_LEVEL"`
	Env   string `mapstructure:"LOGGER_ENV"`
}
