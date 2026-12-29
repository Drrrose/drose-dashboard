package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds validated runtime configuration loaded from the environment
// and an optional local .env file.
type Config struct {
	AppEnv                  string
	AppAddr                 string
	AppBaseURL              string
	AppDisableLogin         bool
	AppSessionSecret        string
	DatabaseURL             string
	TeldaMCPURL             string
	TeldaClientID           string
	TeldaClientSecret       string
	TeldaTokenEncryptionKey string
	MarketDataProvider      string
	MarketDataAPIKey        string
	NewsProvider            string
	NewsAPIKey              string
}

// Load reads an optional .env file (without overriding already-set process
// environment variables) and returns the populated application Config.
func Load(envPath string) (Config, error) {
	if envPath != "" {
		if err := loadDotEnv(envPath); err != nil {
			return Config{}, err
		}
	}

	cfg := Config{
		AppEnv:                  envOr("APP_ENV", "development"),
		AppAddr:                 envOr("APP_ADDR", envOr("ADDR", "127.0.0.1:8080")),
		AppBaseURL:              envOr("APP_BASE_URL", "http://127.0.0.1:8080"),
		AppDisableLogin:         envBool("APP_DISABLE_LOGIN", true),
		AppSessionSecret:        os.Getenv("APP_SESSION_SECRET"),
		DatabaseURL:             envOr("DATABASE_URL", "./data/app.db"),
		TeldaMCPURL:             envOr("TELDA_MCP_URL", "https://mcp.telda.app/mcp"),
		TeldaClientID:           os.Getenv("TELDA_CLIENT_ID"),
		TeldaClientSecret:       os.Getenv("TELDA_CLIENT_SECRET"),
		TeldaTokenEncryptionKey: os.Getenv("TELDA_TOKEN_ENCRYPTION_KEY"),
		MarketDataProvider:      strings.ToLower(envOr("MARKET_DATA_PROVIDER", "demo")),
		MarketDataAPIKey:        os.Getenv("MARKET_DATA_API_KEY"),
		NewsProvider:            strings.ToLower(envOr("NEWS_PROVIDER", "none")),
		NewsAPIKey:              os.Getenv("NEWS_API_KEY"),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// IsLoopbackAddr reports whether addr binds strictly to a local loopback host.
func IsLoopbackAddr(addr string) bool {
	trimmed := strings.TrimSpace(addr)
	return strings.HasPrefix(trimmed, "127.0.0.1:") ||
		strings.HasPrefix(trimmed, "localhost:") ||
		strings.HasPrefix(trimmed, "[::1]:")
}

// Validate enforces the local-only safety invariant for APP_DISABLE_LOGIN.
func (c Config) Validate() error {
	if c.AppDisableLogin && !IsLoopbackAddr(c.AppAddr) {
		return fmt.Errorf("APP_DISABLE_LOGIN=true requires a loopback APP_ADDR (e.g. 127.0.0.1:8080), got %q", c.AppAddr)
	}
	return nil
}

func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, val); err != nil {
				return fmt.Errorf("set env %s: %w", key, err)
			}
		}
	}
	return scanner.Err()
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
