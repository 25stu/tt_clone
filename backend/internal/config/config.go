package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort    int
	MySQLHost  string
	MySQLPort  int
	MySQLUser  string
	MySQLPass  string
	MySQLDB    string
	RedisHost  string
	RedisPort  int
	RedisPass  string
	RedisDB    int
	RabbitHost string
	RabbitPort int
	RabbitUser string
	RabbitPass string
	JWTSecret  string
	UploadDir  string
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func atoi(s string, fallback int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return v
}

func Load() Config {
	return Config{
		AppPort:    atoi(getenv("APP_PORT", "8080"), 8080),
		MySQLHost:  getenv("MYSQL_HOST", "127.0.0.1"),
		MySQLPort:  atoi(getenv("MYSQL_PORT", "3307"), 3307),
		MySQLUser:  getenv("MYSQL_USER", "root"),
		MySQLPass:  getenv("MYSQL_PASSWORD", "123456"),
		MySQLDB:    getenv("MYSQL_DB", "feedsystem"),
		RedisHost:  getenv("REDIS_HOST", "127.0.0.1"),
		RedisPort:  atoi(getenv("REDIS_PORT", "6379"), 6379),
		RedisPass:  getenv("REDIS_PASSWORD", "123456"),
		RedisDB:    atoi(getenv("REDIS_DB", "0"), 0),
		RabbitHost: getenv("RABBITMQ_HOST", "127.0.0.1"),
		RabbitPort: atoi(getenv("RABBITMQ_PORT", "5672"), 5672),
		RabbitUser: getenv("RABBITMQ_USER", "admin"),
		RabbitPass: getenv("RABBITMQ_PASSWORD", "password123"),
		JWTSecret:  getenv("JWT_SECRET", "replace-me"),
		UploadDir:  getenv("UPLOAD_DIR", "./backend/.run/uploads"),
	}
}
