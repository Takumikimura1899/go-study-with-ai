// Package config はアプリケーションの設定管理を提供します。
package config

import (
	"os"
	"strconv"
)

// Config はアプリケーションの設定を保持します。
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Tax      TaxConfig
}

// ServerConfig はサーバーの設定です。
type ServerConfig struct {
	Port string
}

// DatabaseConfig はデータベースの設定です。
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// DSN はPostgreSQLの接続文字列を返します。
func (c *DatabaseConfig) DSN() string {
	return "host=" + c.Host +
		" port=" + c.Port +
		" user=" + c.User +
		" password=" + c.Password +
		" dbname=" + c.DBName +
		" sslmode=" + c.SSLMode
}

// TaxConfig は税率の設定です。
type TaxConfig struct {
	Rate float64
}

// Load は環境変数から設定を読み込みます。
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "ecbackend"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Tax: TaxConfig{
			Rate: getEnvAsFloat("TAX_RATE", 0.10),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	return defaultValue
}
