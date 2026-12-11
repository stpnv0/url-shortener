package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
	"github.com/wb-go/wbf/logger"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Logger   LoggerConfig
	Gin      GinConfig
	Retry    RetryConfig
	Auth     AuthConfig
}

type AuthConfig struct {
	Secret string        `env:"JWT_SECRET" env-required:"true"`
	TTL    time.Duration `env:"JWT_TTL" env-required:"true"`
	Issuer string        `env:"JWT_ISSUER" env-required:"true"`
}

type RetryConfig struct {
	Attempts int           `env:"RETRY_ATTEMPTS" env-required:"true"`
	Delay    time.Duration `env:"RETRY_DELAY" env-required:"true"`
	Backoff  float64       `env:"RETRY_BACKOFF" env-required:"true"`
}

type ServerConfig struct {
	Port            string        `env:"SERVER_PORT" env-required:"true"`
	BaseURL         string        `env:"SERVER_BASE_URL" env-required:"true"`
	ReadTimeout     time.Duration `env:"SERVER_READ_TIMEOUT" env-required:"true"`
	WriteTimeout    time.Duration `env:"SERVER_WRITE_TIMEOUT" env-required:"true"`
	IdleTimeout     time.Duration `env:"SERVER_IDLE_TIMEOUT" env-required:"true"`
	ShutdownTimeout time.Duration `env:"SERVER_SHUTDOWN_TIMEOUT" env-required:"true"`
}

type PostgresConfig struct {
	Host            string        `env:"DB_HOST" env-required:"true"`
	Port            int           `env:"DB_PORT" env-required:"true"`
	User            string        `env:"DB_USER" env-required:"true"`
	Password        string        `env:"DB_PASSWORD" env-required:"true"`
	Database        string        `env:"DB_NAME" env-required:"true"`
	SSLMode         string        `env:"DB_SSLMODE" env-required:"true"`
	MaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS" env-required:"true"`
	MaxIdleConns    int           `env:"DB_MAX_IDLE_CONNS" env-required:"true"`
	ConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME" env-required:"true"`
}

func (p *PostgresConfig) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		Path:     "/" + p.Database,
		RawQuery: url.Values{"sslmode": {p.SSLMode}}.Encode(),
	}
	return u.String()
}

type LoggerConfig struct {
	Engine string `env:"LOG_ENGINE" env-required:"true"`
	Level  string `env:"LOG_LEVEL" env-required:"true"`
}

// LogLevel преобразует строковый уровень в logger.Level из wbf.
func (c LoggerConfig) LogLevel() logger.Level {
	switch c.Level {
	case "debug":
		return logger.DebugLevel
	case "warn":
		return logger.WarnLevel
	case "error":
		return logger.ErrorLevel
	default:
		return logger.InfoLevel
	}
}

// LogEngine преобразует строковый движок в logger.Engine из wbf.
func (c LoggerConfig) LogEngine() logger.Engine {
	return logger.Engine(c.Engine)
}

type GinConfig struct {
	Mode string `env:"GIN_MODE" env-required:"true"`
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		panic("failed to load .env: check file syntax and permissions")
	}

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		panic(fmt.Errorf("read environment: %w", err))
	}
	return &cfg
}
