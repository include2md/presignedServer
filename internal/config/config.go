package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port                    string
	MinioEndpoint           string
	MinioAccessKey          string
	MinioSecretKey          string
	MinioUseSSL             bool
	MinioBucket             string
	PresignedExpireDuration time.Duration
	MongoURI                string
	MongoDatabase           string
	JWTMode                 string
	AllowedContentTypes     []string
}

func Load() (Config, error) {
	cfg := Config{
		Port:                    getenvDefault("APP_PORT", "8080"),
		MinioEndpoint:           os.Getenv("MINIO_ENDPOINT"),
		MinioAccessKey:          os.Getenv("MINIO_ACCESS_KEY"),
		MinioSecretKey:          os.Getenv("MINIO_SECRET_KEY"),
		MinioBucket:             getenvDefault("MINIO_BUCKET", "uploads"),
		MongoURI:                getenvDefault("MONGO_URI", "mongodb://mongo:27017"),
		MongoDatabase:           getenvDefault("MONGO_DATABASE", "presigned_service"),
		JWTMode:                 getenvDefault("JWT_MODE", "fake"),
		PresignedExpireDuration: 15 * time.Minute,
		AllowedContentTypes: []string{
			"image/jpeg",
			"image/png",
			"application/pdf",
		},
	}

	useSSL, err := strconv.ParseBool(getenvDefault("MINIO_USE_SSL", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid MINIO_USE_SSL: %w", err)
	}
	cfg.MinioUseSSL = useSSL

	minutesRaw := getenvDefault("PRESIGNED_URL_EXPIRE_MINUTES", "15")
	minutes, err := strconv.Atoi(minutesRaw)
	if err != nil || minutes <= 0 {
		return Config{}, fmt.Errorf("invalid PRESIGNED_URL_EXPIRE_MINUTES")
	}
	cfg.PresignedExpireDuration = time.Duration(minutes) * time.Minute

	allowedTypesRaw := strings.TrimSpace(os.Getenv("ALLOWED_CONTENT_TYPES"))
	if allowedTypesRaw != "" {
		cfg.AllowedContentTypes = splitAndTrim(allowedTypesRaw)
	}

	if cfg.MinioEndpoint == "" || cfg.MinioAccessKey == "" || cfg.MinioSecretKey == "" {
		return Config{}, fmt.Errorf("missing required minio environment variables")
	}

	if len(cfg.AllowedContentTypes) == 0 {
		return Config{}, fmt.Errorf("allowed content types cannot be empty")
	}

	return cfg, nil
}

func getenvDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func splitAndTrim(input string) []string {
	parts := strings.Split(input, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}
