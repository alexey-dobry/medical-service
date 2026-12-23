package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger/zap"
	"github.com/alexey-dobry/medical-service/internal/pkg/postgres"
	"github.com/alexey-dobry/medical-service/internal/pkg/relay"
	"github.com/alexey-dobry/medical-service/internal/pkg/validator"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository/elasticsearch"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository/minio"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/transport/rest"
	"github.com/ilyakaznacheev/cleanenv"
)

type JWKSConfig struct {
	URL     string        `yaml:"url"`
	Timeout time.Duration `yaml:"timeout"`
}

type Config struct {
	Producer      kafka.ProducerConfig `yaml:"producer"`
	Consumer      kafka.ConsumerConfig `yaml:"consumer"`
	OutboxRelay   relay.Config         `yaml:"outbox"`
	Logger        zap.Config           `yaml:"logger"`
	Rest          rest.Config          `yaml:"rest"`
	Postgres      postgres.Config      `yaml:"postgres"`
	Elasticsearch elasticsearch.Config `yaml:"elasticsearch"`
	Minio         minio.Config         `yaml:"minio"`
	JWTVerifier   jwt.VerifierConfig   `yaml:"verifier_config"`
	JWKS          JWKSConfig           `yaml:"jwks"`

	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env-default:"8s"`
}

func MustLoad() Config {
	var cfg Config
	configPath := ParseFlag(cfg)

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		errMsg := fmt.Sprintf("Failed to read config on path(%s): %s", configPath, err)
		panic(errMsg)
	}

	if err := validator.V.Struct(&cfg); err != nil {
		errMsg := fmt.Sprintf("Failed to validate config: %s", err)
		panic(errMsg)
	}

	return cfg
}

func ParseFlag(cfg Config) string {
	configPath := flag.String("config", "./configs/config.yaml", "config file path")
	configHelp := flag.Bool("help", false, "show configuration help")

	flag.Parse()

	if *configHelp {
		headerText := "Configuration options:"
		help, err := cleanenv.GetDescription(&cfg, &headerText)
		if err != nil {
			errMsg := fmt.Sprintf("error getting configuration description: %s", err)
			panic(errMsg)
		}
		fmt.Println(help)
		os.Exit(0)
	}

	return *configPath
}
