// Environment configuration (envconfig); in dev the nearest .env up to go.mod is loaded first.

package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type DatabaseConfig struct {
	User     string `envconfig:"DB_USER" required:"true"`
	Password string `envconfig:"DB_PASSWORD" required:"true"`
	Host     string `envconfig:"DB_HOST" required:"true"`
	Port     string `envconfig:"DB_PORT" default:"5432"`
	Name     string `envconfig:"DB_NAME" required:"true"`
	SSLMode  string `envconfig:"DB_SSL_MODE" default:"disable"`
}

type DatabaseTestConfig struct {
	User     string `envconfig:"DB_TEST_USER"`
	Password string `envconfig:"DB_TEST_PASSWORD"`
	Host     string `envconfig:"DB_TEST_HOST"`
	Port     string `envconfig:"DB_TEST_PORT" default:"5432"`
	Name     string `envconfig:"DB_TEST_NAME"`
	SSLMode  string `envconfig:"DB_TEST_SSL_MODE" default:"disable"`
}

func (d DatabaseTestConfig) ToDatabaseConfig() DatabaseConfig {
	return DatabaseConfig(d)
}

type RedisConfig struct {
	Host     string `envconfig:"REDIS_HOST" required:"true"`
	Port     string `envconfig:"REDIS_PORT" default:"6379"`
	Password string `envconfig:"REDIS_PASSWORD"`
	DB       int    `envconfig:"REDIS_DB" default:"0"`
	PoolSize int    `envconfig:"REDIS_POOL_SIZE" default:"20"`
}

type RabbitMQConfig struct {
	Host     string `envconfig:"RABBITMQ_HOST" required:"true"`
	Port     string `envconfig:"RABBITMQ_PORT" default:"5672"`
	User     string `envconfig:"RABBITMQ_USER" required:"true"`
	Password string `envconfig:"RABBITMQ_PASSWORD" required:"true"`
}

func (c RabbitMQConfig) URL() string {
	u := url.URL{
		Scheme: "amqp",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, c.Port),
		Path:   "/",
	}
	return u.String()
}

type PushConfig struct {
	FCMEnabled      bool   `envconfig:"FCM_ENABLED" default:"false"`
	CredentialsFile string `envconfig:"FIREBASE_CREDENTIALS_FILE"`
}

type JWTConfig struct {
	SecretKey string        `envconfig:"JWT_SECRET_KEY" required:"true"`
	Issuer    string        `envconfig:"JWT_ISSUER" default:"simon-fleet-api"`
	TTL       time.Duration `envconfig:"JWT_TTL" default:"12h"`
}

type Config struct {
	Environment  string `envconfig:"APP_ENV" default:"dev"`
	Port         string `envconfig:"APP_PORT" default:"3000"`
	CorsOrigins  string `envconfig:"CORS_ORIGINS" default:"*"`
	LogsFileName string `envconfig:"LOGS_FILENAME"`

	Database     DatabaseConfig
	DatabaseTest DatabaseTestConfig
	Redis        RedisConfig
	RabbitMQ     RabbitMQConfig
	Push         PushConfig
	JWT          JWTConfig
}

func LoadConfig() (Config, error) {
	if path := findDotEnv(); path != "" {
		_ = godotenv.Load(path)
	}

	var config Config
	if err := envconfig.Process("", &config); err != nil {
		return config, fmt.Errorf("error loading config from env: %w", err)
	}
	return config, nil
}

func findDotEnv() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			return envPath
		}
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
