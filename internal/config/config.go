package config

import (
	"os"
	"strconv"
	"strings"
)

// Config is process configuration loaded from environment variables (typically via .env).
type Config struct {
	Addr           string
	Database       Database
	AdminAPIKey    string
	JWTSecret      string
	GatewayAPIKey  string // optional; when set, public pipeline routes require X-API-Key
	EnableTracing  bool
	PublicBasePath string // prefix for ingress paths as registered on server (e.g. "")
}

// Load reads .env (if present) and environment into Config.
func Load() (Config, error) {
	LoadDotEnv()
	db, err := BuildDatabase()
	if err != nil {
		return Config{}, err
	}
	return Config{
		Addr:           getenv("HUB_ADDR", ":8080"),
		Database:       db,
		AdminAPIKey:    os.Getenv("HUB_ADMIN_API_KEY"),
		JWTSecret:      os.Getenv("HUB_JWT_SECRET"),
		GatewayAPIKey:  os.Getenv("HUB_GATEWAY_API_KEY"),
		EnableTracing:  getenvBool("HUB_OTEL_ENABLED", true),
		PublicBasePath: strings.TrimSuffix(getenv("HUB_PUBLIC_BASE_PATH", ""), "/"),
	}, nil
}

func (c Config) Validate() error {
	return c.Database.Validate()
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvBool(k string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
