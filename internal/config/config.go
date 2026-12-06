package config

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// AppConfig holds general application settings.
type AppConfig struct {
	Port     string
	Host     string
	Mode     string
	Timezone string
	LogLevel string
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host            string
	Port            int
	Name            string
	Username        string
	Password        string
	SSLMode         string
	Timezone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds the PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		d.Host, d.Port, d.Username, d.Password, d.Name, d.SSLMode, d.Timezone,
	)
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Host         string
	Port         int
	Username     string
	Password     string
	DB           int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	PoolSize     int
	MinIdleConns int
}

// Addr returns host:port for the Redis client.
func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig holds token signing settings.
type JWTConfig struct {
	SignatureKey   string
	AccessExpires  time.Duration
	RefreshExpires time.Duration
}

// CORSConfig holds allowed origins for cross-origin requests.
type CORSConfig struct {
	AllowOrigins []string
}

// Config is the root application configuration.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	CORS     CORSConfig
}

// NewConfig loads configuration from an env file, falling back to process env.
// Defaults to ".env" when no path is given.
func NewConfig(envs ...string) *Config {
	env := ".env"
	if len(envs) > 0 && envs[0] != "" {
		env = envs[0]
	}

	viper.SetConfigFile(env)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("config: env file %q not loaded (%v), using process environment", env, err)
	}

	return &Config{
		App: AppConfig{
			Port:     getString("APP_PORT", "8080"),
			Host:     getString("APP_HOST", "0.0.0.0"),
			Mode:     getString("APP_MODE", "development"),
			Timezone: getString("APP_TIMEZONE", "UTC"),
			LogLevel: getString("LOG_LEVEL", "debug"),
		},
		Database: DatabaseConfig{
			Host:            getString("DB_HOST", "localhost"),
			Port:            getInt("DB_PORT", 5432),
			Name:            getString("DB_NAME", "dbo_test"),
			Username:        getString("DB_USERNAME", ""),
			Password:        getString("DB_PASSWORD", ""),
			SSLMode:         getString("DB_SSL_MODE", "disable"),
			Timezone:        getString("DB_TIMEZONE", "UTC"),
			MaxOpenConns:    getInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			Host:         getString("REDIS_HOST", "localhost"),
			Port:         getInt("REDIS_PORT", 6379),
			Username:     getString("REDIS_USERNAME", ""),
			Password:     getString("REDIS_PASSWORD", ""),
			DB:           getInt("REDIS_DB", 0),
			MaxRetries:   getInt("REDIS_MAX_RETRIES", 3),
			DialTimeout:  getDuration("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  getDuration("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: getDuration("REDIS_WRITE_TIMEOUT", 3*time.Second),
			PoolSize:     getInt("REDIS_POOL_SIZE", 10),
			MinIdleConns: getInt("REDIS_MIN_IDLE_CONNS", 2),
		},
		JWT: JWTConfig{
			SignatureKey:   getString("JWT_SIGNATURE_KEY", ""),
			AccessExpires:  getDuration("JWT_ACCESS_EXPIRES", 15*time.Minute),
			RefreshExpires: getDuration("JWT_REFRESH_EXPIRES", 168*time.Hour),
		},
		CORS: CORSConfig{
			AllowOrigins: getSlice("CORS_ALLOW_ORIGINS"),
		},
	}
}

func getString(key, fallback string) string {
	if v := strings.TrimSpace(viper.GetString(key)); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	raw := strings.TrimSpace(viper.GetString(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		log.Printf("config: invalid int for %s=%q, using %d", key, raw, fallback)
		return fallback
	}
	return v
}

func getDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(viper.GetString(key))
	if raw == "" {
		return fallback
	}
	v, err := time.ParseDuration(raw)
	if err != nil {
		log.Printf("config: invalid duration for %s=%q, using %s", key, raw, fallback)
		return fallback
	}
	return v
}

func getSlice(key string) []string {
	raw := strings.TrimSpace(viper.GetString(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
