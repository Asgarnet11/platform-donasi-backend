package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort                         string
	DatabaseURL                     string
	JWTSecret                       string
	JWTExpiryHours                  string
	XenditSecretKey                 string
	XenditCallbackVerificationToken string
	R2Endpoint                      string
	R2BucketName                    string
	R2AccessKeyID                   string
	R2SecretAccessKey               string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, reading from environment variables")
	}

	return &Config{
		AppPort:                         getEnv("APP_PORT", "8080"),
		DatabaseURL:                     getEnv("DATABASE_URL", "postgres://admin:secret@localhost:5433/donasi_db?sslmode=disable"),
		JWTSecret:                       getEnv("JWT_SECRET", "rahasia-banget-jangan-disebar"),
		JWTExpiryHours:                  getEnv("JWT_EXPIRY_HOURS", "72"),
		XenditSecretKey:                 getEnv("XENDIT_SECRET_KEY", ""),
		XenditCallbackVerificationToken: getEnv("XENDIT_CALLBACK_VERIFICATION_TOKEN", ""),
		R2Endpoint:                      getEnv("R2_ENDPOINT", ""),
		R2BucketName:                    getEnv("R2_BUCKET_NAME", ""),
		R2AccessKeyID:                   getEnv("R2_ACCESS_KEY_ID", ""),
		R2SecretAccessKey:               getEnv("R2_SECRET_ACCESS_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
