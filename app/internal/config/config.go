package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type EnvVars struct {
	Env    string
	Port   string
	DbUrl  string
	ApiUrl string
}

var ErrEnvVarNotSet = errors.New("environment variable missing")

func LoadEnv() (EnvVars, error) {
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return EnvVars{}, fmt.Errorf("load .env: %w", err)
	}

	const (
		envKey    = "ENV"
		portKey   = "PORT"
		dbUrlKey  = "DB_URL"
		apiUrlKey = "API_URL"
	)

	cfg := EnvVars{
		Env:    os.Getenv(envKey),
		Port:   os.Getenv(portKey),
		DbUrl:  os.Getenv(dbUrlKey),
		ApiUrl: os.Getenv(apiUrlKey),
	}

	// length should be length of envvars struct, reflect is bad practice to use
	missing := make([]string, 0, 4)
	if cfg.Env == "" {
		missing = append(missing, envKey)
	}
	if cfg.Port == "" {
		missing = append(missing, portKey)
	}
	if cfg.DbUrl == "" {
		missing = append(missing, dbUrlKey)
	}
	if cfg.ApiUrl == "" {
		missing = append(missing, apiUrlKey)
	}

	if len(missing) > 0 {
		return EnvVars{}, fmt.Errorf("%w: %s", ErrEnvVarNotSet, strings.Join(missing, ", "))
	}

	return cfg, nil
}
