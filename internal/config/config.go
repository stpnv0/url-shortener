package config

import (
	"fmt"
	"time"

	wbfconfig "github.com/wb-go/wbf/config"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
}

type ServerConfig struct {
	Port    string
	BaseURL string
}

type DatabaseConfig struct {
	MasterDSN    string
	MaxOpenConns int
	MaxIdleConns int
}

type RedisConfig struct {
	Address  string
	Password string
	DB       int
	CacheTTL time.Duration
}

func MustLoad(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}

func Load(configPath string) (*Config, error) {
	cfg := wbfconfig.New()

	if err := cfg.LoadConfigFiles(configPath); err != nil {
		return nil, err
	}

	// Переменные окружения с префиксом SHORTENER_ переопределяют значения из файла.
	cfg.EnableEnv("SHORTENER")

	// Значения по умолчанию.
	cfg.SetDefault("server.port", "8080")
	cfg.SetDefault("server.base_url", "http://localhost:8080")
	cfg.SetDefault("database.master_dsn", "postgres://shortener:shortener@localhost:5432/shortener?sslmode=disable")
	cfg.SetDefault("database.max_open_conns", 25)
	cfg.SetDefault("database.max_idle_conns", 5)
	cfg.SetDefault("redis.address", "localhost:6379")
	cfg.SetDefault("redis.password", "")
	cfg.SetDefault("redis.db", 0)
	cfg.SetDefault("redis.cache_ttl", "1h")

	cacheTTL, err := time.ParseDuration(cfg.GetString("redis.cache_ttl"))
	if err != nil {
		cacheTTL = 24 * time.Hour
	}

	return &Config{
		Server: ServerConfig{
			Port:    cfg.GetString("server.port"),
			BaseURL: cfg.GetString("server.base_url"),
		},
		Database: DatabaseConfig{
			MasterDSN:    cfg.GetString("database.master_dsn"),
			MaxOpenConns: cfg.GetInt("database.max_open_conns"),
			MaxIdleConns: cfg.GetInt("database.max_idle_conns"),
		},
		Redis: RedisConfig{
			Address:  cfg.GetString("redis.address"),
			Password: cfg.GetString("redis.password"),
			DB:       cfg.GetInt("redis.db"),
			CacheTTL: cacheTTL,
		},
	}, nil
}
