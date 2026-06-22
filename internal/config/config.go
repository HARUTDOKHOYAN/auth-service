package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

// Config holds auth-service configuration loaded from the environment.
type Config struct {
	Port      string
	Env       string
	MongoURI  string        // MONGO_URI — MongoDB connection string.
	MongoDB   string        // MONGO_DB — database name (aircase_auth).
	JWTSecret string        // JWT_SECRET — signing key; must be set, no default.
	JWTTTL    time.Duration // JWT_TTL — token lifetime.
}

// Load reads configuration from environment variables, falling back to sane
// defaults. It fails fast when a required secret is missing.
func Load() *Config {
	// Load .env if present. Real environment variables already set take
	// precedence (godotenv does not overwrite them).
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("config: could not load .env: %v", err)
	}

	cfg := &Config{
		Port:      getenv("PORT", "8081"),
		Env:       getenv("APP_ENV", "development"),
		MongoURI:  getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:   getenv("MONGO_DB", "aircase_auth"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		JWTTTL:    getduration("JWT_TTL", 24*time.Hour),
	}

	if cfg.JWTSecret == "" {
		log.Fatal("config: JWT_SECRET must be set")
	}

	return cfg
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getduration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
		log.Printf("config: invalid %s=%q, using default %s", key, v, fallback)
	}
	return fallback
}
