package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port              string
	MongoURI          string
	MongoDB           string
	JWTSecret         string
	JWTExpireHours    int
	PublicBaseURL     string
	CSVDir            string
	SeedOnStart       bool
	CORSAllowOrigin   string
	TempURLTTLMinutes int
	S3Endpoint        string
	S3AccessKey       string
	S3SecretKey       string
	S3Bucket          string
	S3Region          string
	S3UseSSL          bool
	MarkItDownCommand string
}

func Load() Config {
	return Config{
		Port:              env("APP_PORT", "8080"),
		MongoURI:          env("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:           env("MONGO_DB", "radiofreq"),
		JWTSecret:         env("JWT_SECRET", "change-me"),
		JWTExpireHours:    envInt("JWT_EXPIRE_HOURS", 24),
		PublicBaseURL:     strings.TrimRight(env("PUBLIC_BASE_URL", "http://localhost:8080"), "/"),
		CSVDir:            env("CSV_DIR", "./data"),
		SeedOnStart:       envBool("SEED_ON_START", true),
		CORSAllowOrigin:   env("CORS_ALLOW_ORIGIN", "http://localhost:5173"),
		TempURLTTLMinutes: envInt("TEMP_URL_TTL_MINUTES", 15),
		S3Endpoint:        env("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey:       env("S3_ACCESS_KEY", "radiofreq"),
		S3SecretKey:       env("S3_SECRET_KEY", "radiofreq-secret"),
		S3Bucket:          env("S3_BUCKET", "radiofreq-documents"),
		S3Region:          env("S3_REGION", "us-east-1"),
		S3UseSSL:          envBool("S3_USE_SSL", false),
		MarkItDownCommand: env("MARKITDOWN_COMMAND", "markitdown"),
	}
}

func env(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}
