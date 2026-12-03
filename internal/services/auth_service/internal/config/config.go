package config

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/jwt"
	"github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger/zap"
	"github.com/alexey-dobry/medical-service/internal/pkg/outbox"
	"github.com/alexey-dobry/medical-service/internal/pkg/validator"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository/blacklist"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository/credentials"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/server/grpc"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/server/rest"
	"github.com/ilyakaznacheev/cleanenv"
)

type AdminConfig struct {
	Email    string `yaml:"-" env:"ADMIN_EMAIL" validate:"omitempty,email"`
	Password string `yaml:"-" env:"ADMIN_PASSWORD" validate:"required_with=Email"`
}

type Config struct {
	Kafka                 kafka.Config       `yaml:"kafka"`
	Outbox                outbox.Config      `yaml:"outbox"`
	Logger                zap.Config         `yaml:"logger"`
	GRPC                  grpc.Config        `yaml:"grpc"`
	REST                  rest.Config        `yaml:"rest"`
	CredentialsRepository credentials.Config `yaml:"postgres"`
	BlacklistRepository   blacklist.Config   `yaml:"redis"`
	JWT                   jwt.Config         `yaml:"jwt"`
	Admin                 AdminConfig        `yaml:"-"`
	ShutdownTimeout       time.Duration      `yaml:"shutdown_timeout" env-default:"8s"`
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
