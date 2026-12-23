package postgres

import "time"

type Config struct {
	MaxPoolSize  int           `validate:"required,gte=1" yaml:"max_pool_size" env-default:"1"`
	ConnAttempts int           `validate:"required,gte=1" yaml:"connection_attempts" env-default:"10"`
	ConnTimeout  time.Duration `validate:"required" yaml:"connection_retry_timeout" env-default:"1s"`
	Url          string        `validate:"required" yaml:"url"`
}
