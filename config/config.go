package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName               string
	AppEnv                string
	AppPort               string
	AppMode               string
	DBHost                string
	DBPort                string
	DBUser                string
	DBPassword            string
	DBName                string
	DBSSLMode             string
	RedisAddr             string
	RedisPassword         string
	RedisDB               int
	RabbitMQURL           string
	JWTSecret             string
	JWTExpiresHours       int
	StorageRoot           string
	YTDLPBin              string
	FFMPEGBin             string
	FFMPEGMaxConcurrency  int
	AIProvider            string
	GeminiAPIKey          string
	OpenAIAPIKey          string
	OllamaBaseURL         string
	AIModel               string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppName:              getEnv("APP_NAME", "clipper-backend"),
		AppEnv:               getEnv("APP_ENV", "development"),
		AppPort:              getEnv("APP_PORT", "8080"),
		AppMode:              getEnv("APP_MODE", "all"),
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBPort:               getEnv("DB_PORT", "5432"),
		DBUser:               getEnv("DB_USER", "postgres"),
		DBPassword:           getEnv("DB_PASSWORD", "postgres"),
		DBName:               getEnv("DB_NAME", "clipper_db"),
		DBSSLMode:            getEnv("DB_SSLMODE", "disable"),
		RedisAddr:            getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword:        getEnv("REDIS_PASSWORD", ""),
		RedisDB:              getEnvInt("REDIS_DB", 0),
		RabbitMQURL:          getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		JWTSecret:            getEnv("JWT_SECRET", "change-me-super-secret-key"),
		JWTExpiresHours:      getEnvInt("JWT_EXPIRES_HOURS", 24),
		StorageRoot:          getEnv("STORAGE_ROOT", "./storage"),
		YTDLPBin:             getEnv("YTDLP_BIN", "yt-dlp"),
		FFMPEGBin:            getEnv("FFMPEG_BIN", "ffmpeg"),
		FFMPEGMaxConcurrency: getEnvInt("FFMPEG_MAX_CONCURRENCY", 2),
		AIProvider:           getEnv("AI_PROVIDER", "none"),
		GeminiAPIKey:         getEnv("GEMINI_API_KEY", ""),
		OpenAIAPIKey:         getEnv("OPENAI_API_KEY", ""),
		OllamaBaseURL:        getEnv("OLLAMA_BASE_URL", "http://localhost:11434"),
		AIModel:              getEnv("AI_MODEL", "gemini-2.0-flash"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
