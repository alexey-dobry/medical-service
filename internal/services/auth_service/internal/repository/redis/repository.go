package blacklist

import "github.com/redis/go-redis/v9"

type BlacklistRepository struct {
	db *redis.Client
}

func NewBlacklistRepository(rd *redis.Client) *BlacklistRepository {
	return &BlacklistRepository{db: rd}
}
