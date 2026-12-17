package jwt

import "time"

type Config struct {
	// base64 от seed (32 байта) или полного приватного ключа ed25519 (64 байта)
	AccessPrivateKey string `validate:"required" yaml:"-" env:"ACCESS_PRIVATE_KEY"`
	AccessKeyID      string `validate:"required" yaml:"access-key-id" env:"ACCESS_KEY_ID"`
	RefreshSecret    string `validate:"required" yaml:"-" env:"REFRESH_SECRET"`

	AccessTTL  time.Duration `validate:"required,gte=1" yaml:"access-ttl"`
	RefreshTTL time.Duration `validate:"required,gte=1" yaml:"refresh-ttl"`
}
