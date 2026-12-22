package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port               string
	DBDriver           string
	DatabaseURL        string
	GinMode            string
	Env                string
	CORSAllowedOrigins []string
	EncryptionKey      string
	ZitadelIssuer      string
	ZitadelAudience    string
	ZitadelJwksURL     string
}

// Load reads configuration from the environment variables, loading a .env file if present.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found, using system variables: %v", err)
	}

	port := getEnvOrDefault("PORT", "8080")
	dbDriver := getEnvOrDefault("DB_DRIVER", "sqlite")
	databaseURL := getEnvOrDefault("DATABASE_URL", "")
	ginMode := getEnvOrDefault("GIN_MODE", "debug")
	env := getEnvOrDefault("ENV", "dev")
	encryptionKey := getEnvOrDefault("ENCRYPTION_KEY", "")

	zitadelIssuer := getEnvOrDefault("ZITADEL_ISSUER", "https://diagram2iac.zitadel.cloud")
	zitadelAudience := getEnvOrDefault("ZITADEL_AUDIENCE", "diagram2iac-api")
	defaultJwksURL := strings.TrimSuffix(zitadelIssuer, "/") + "/oauth/v2/keys"
	zitadelJwksURL := getEnvOrDefault("ZITADEL_JWKS_URL", defaultJwksURL)

	corsOriginsStr := getEnvOrDefault("CORS_ALLOWED_ORIGINS", "")
	var corsAllowedOrigins []string
	if corsOriginsStr != "" {
		parts := strings.Split(corsOriginsStr, ",")
		for _, part := range parts {
			trimmed := strings.TrimSpace(part)
			if trimmed != "" {
				corsAllowedOrigins = append(corsAllowedOrigins, trimmed)
			}
		}
	}

	if databaseURL == "" {
		if dbDriver == "sqlite" {
			databaseURL = "file::memory:?cache=shared"
		} else {
			databaseURL = "host=localhost user=postgres password=postgres dbname=diagram2iac port=5432 sslmode=disable"
		}
	}

	if encryptionKey == "" {
		log.Fatalf("FATAL: ENCRYPTION_KEY is required but not set")
	}

	return &Config{
		Port:               port,
		DBDriver:           dbDriver,
		DatabaseURL:        databaseURL,
		GinMode:            ginMode,
		Env:                env,
		CORSAllowedOrigins: corsAllowedOrigins,
		EncryptionKey:      encryptionKey,
		ZitadelIssuer:      zitadelIssuer,
		ZitadelAudience:    zitadelAudience,
		ZitadelJwksURL:     zitadelJwksURL,
	}
}

func getEnvOrDefault(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
