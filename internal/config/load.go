package config

import (
	"github.com/joho/godotenv"
)

// LoadDotEnv loads `.env` from the process working directory (ignored if missing).
func LoadDotEnv() {
	_ = godotenv.Load()
}
