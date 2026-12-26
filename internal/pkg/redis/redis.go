package redis

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

func New(cfg Config) (*redis.Client, error) {

	clientConfig, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("redis - New() - failed to parse conn url: %w", err)
	}

	clientConfig.MaxActiveConns = cfg.MaxCons

	return redis.NewClient(clientConfig), nil
}
