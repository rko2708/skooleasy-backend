package config

import "os"

type Config struct {
	AppName     string
	Environment string
	HTTPAddress string
	AuthSecret  string
	JWTIssuer   string
	Database    DatabaseConfig
}

type DatabaseConfig struct {
	URL            string
	AutoMigrate    bool
	MigrationsPath string
}

func Load() Config {
	return Config{
		AppName:     getEnv("APP_NAME", "skooleasy-backend"),
		Environment: getEnv("APP_ENV", "development"),
		HTTPAddress: getEnv("HTTP_ADDRESS", ":8080"),
		AuthSecret:  getEnv("AUTH_TOKEN_SECRET", "dev-teacher-secret"),
		JWTIssuer:   getEnv("JWT_ISSUER", "skooleasy"),
		Database: DatabaseConfig{
			URL:            getEnv("DATABASE_URL", ""),
			AutoMigrate:    getEnv("DATABASE_AUTO_MIGRATE", "false") == "true",
			MigrationsPath: getEnv("DATABASE_MIGRATIONS_PATH", "db/migrations"),
		},
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
