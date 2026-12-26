package redis

type Config struct {
	MaxCons int    `validate:"required,gte=0" yaml:"max_connections"`
	URL     string `validate:"required" yaml:"url"`
}
