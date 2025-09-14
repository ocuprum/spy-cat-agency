package postgres

type Config struct {
	DSN string `mapstructure:"POSTGRES_DSN"`
}
