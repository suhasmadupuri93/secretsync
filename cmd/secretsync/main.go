package main

import (
	"fmt"
	"os"

	"github.com/suhasmadupuri93/secretsync/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("SecretSync v0.1.0\n")
	fmt.Printf("Vault address: %s\n", cfg.VaultAddr)
}
