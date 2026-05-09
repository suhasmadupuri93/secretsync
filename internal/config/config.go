package config

import (
	"fmt"
	"os"
)

type Config struct {
	VaultAddr  string
	VaultToken string
	SecretPath string
}

func Load() (*Config, error) {
	addr := os.Getenv("VAULT_ADDR")
	if addr == "" {
		addr = "http://127.0.0.1:8200"
	}

	token := os.Getenv("VAULT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("VAULT_TOKEN environment variable is required")
	}

	path := os.Getenv("SECRET_PATH")
	if path == "" {
		path = "secret/data/app"
	}

	return &Config{
		VaultAddr:  addr,
		VaultToken: token,
		SecretPath: path,
	}, nil
}
