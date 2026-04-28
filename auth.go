package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Token  string `json:"token"`
	APIURL string `json:"api_url,omitempty"`
}

func configPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "valpero", "config.json")
}

func loadConfig() (*Config, error) {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func saveConfig(cfg *Config) error {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

func mustToken() string {
	cfg, err := loadConfig()
	if err != nil || cfg.Token == "" {
		fmt.Fprintln(os.Stderr, colorRed+"✗  Not logged in."+colorReset)
		fmt.Fprintln(os.Stderr, "   Run: valpero login --token=val_key_xxx")
		fmt.Fprintln(os.Stderr, "   Get your API key at https://valpero.com/dashboard/api")
		os.Exit(1)
	}
	return cfg.Token
}

func apiBase() string {
	cfg, _ := loadConfig()
	if cfg != nil && cfg.APIURL != "" {
		return strings.TrimRight(cfg.APIURL, "/")
	}
	return "https://valpero.com/api"
}

// ── Commands ──────────────────────────────────────────────────────────────────

func cmdLogin(args []string) {
	var token string
	for _, a := range args {
		if strings.HasPrefix(a, "--token=") {
			token = strings.TrimPrefix(a, "--token=")
		}
	}

	if token == "" {
		fmt.Fprintln(os.Stderr, "Usage: valpero login --token=val_key_xxx")
		fmt.Fprintln(os.Stderr, "Get your API key at https://valpero.com/dashboard/api")
		os.Exit(1)
	}

	if !strings.HasPrefix(token, "val_key_") {
		fmt.Fprintf(os.Stderr, "%s✗  Invalid token format — expected val_key_...%s\n", colorRed, colorReset)
		os.Exit(1)
	}

	cfg := &Config{Token: token}
	if err := saveConfig(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "%s✗  Failed to save config: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}

	fmt.Printf("%s✓  Logged in. Token saved to %s%s\n", colorGreen, configPath(), colorReset)
}

func cmdLogout() {
	p := configPath()
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "%s✗  Failed to remove config: %v%s\n", colorRed, err, colorReset)
		os.Exit(1)
	}
	fmt.Printf("%s✓  Logged out. Config removed.%s\n", colorGreen, colorReset)
}
