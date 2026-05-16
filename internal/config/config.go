package config

import (
	"errors"
	"fmt"
	"time"

	wbfconfig "github.com/wb-go/wbf/config"
)

type Config struct {
	App        AppConfig
	HTTP       HTTPConfig
	Logger     LoggerConfig
	Postgres   PostgresConfig
	Migrations MigrationsConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Addr              string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type LoggerConfig struct {
	Level string
}

type PostgresConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DB              string
	MaxPoolSize     int32
	MaxConnAttempts int
	BaseRetryDelay  time.Duration
	MaxRetryDelay   time.Duration
}

type MigrationsConfig struct {
	Path string
}

func (p PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		p.User, p.Password, p.Host, p.Port, p.DB)
}

func Load(configPath, envPath string) (*Config, error) {
	c := wbfconfig.New()

	if envPath != "" {
		if err := c.LoadEnvFiles(envPath); err != nil {
			// .env is optional in containerized envs where vars come from system env
			if !errors.Is(err, wbfconfig.ErrLoadEnvFile) {
				return nil, fmt.Errorf("load env file: %w", err)
			}
		}
	}

	if err := c.LoadConfigFiles(configPath); err != nil {
		return nil, fmt.Errorf("load config file: %w", err)
	}

	c.EnableEnv("")

	c.SetDefault("http.addr", ":8080")
	c.SetDefault("http.read_timeout", "5s")
	c.SetDefault("http.read_header_timeout", "3s")
	c.SetDefault("http.write_timeout", "10s")
	c.SetDefault("http.idle_timeout", "60s")
	c.SetDefault("http.shutdown_timeout", "15s")
	c.SetDefault("logger.level", "info")
	c.SetDefault("postgres.max_pool_size", 20)
	c.SetDefault("postgres.max_conn_attempts", 10)
	c.SetDefault("postgres.base_retry_delay", "100ms")
	c.SetDefault("postgres.max_retry_delay", "5s")
	c.SetDefault("migrations.path", "file://migrations")

	cfg := &Config{
		App: AppConfig{
			Name: c.GetString("app.name"),
			Env:  c.GetString("app.env"),
		},
		HTTP: HTTPConfig{
			Addr:              c.GetString("http.addr"),
			ReadTimeout:       c.GetDuration("http.read_timeout"),
			ReadHeaderTimeout: c.GetDuration("http.read_header_timeout"),
			WriteTimeout:      c.GetDuration("http.write_timeout"),
			IdleTimeout:       c.GetDuration("http.idle_timeout"),
			ShutdownTimeout:   c.GetDuration("http.shutdown_timeout"),
		},
		Logger: LoggerConfig{
			Level: c.GetString("logger.level"),
		},
		Postgres: PostgresConfig{
			Host:            c.GetString("postgres_host"),
			Port:            c.GetInt("postgres_port"),
			User:            c.GetString("postgres_user"),
			Password:        c.GetString("postgres_password"),
			DB:              c.GetString("postgres_db"),
			MaxPoolSize:     c.GetInt32("postgres.max_pool_size"),
			MaxConnAttempts: c.GetInt("postgres.max_conn_attempts"),
			BaseRetryDelay:  c.GetDuration("postgres.base_retry_delay"),
			MaxRetryDelay:   c.GetDuration("postgres.max_retry_delay"),
		},
		Migrations: MigrationsConfig{
			Path: c.GetString("migrations.path"),
		},
	}

	if cfg.Postgres.Host == "" || cfg.Postgres.User == "" || cfg.Postgres.DB == "" {
		return nil, errors.New("postgres credentials are not set (POSTGRES_HOST/USER/DB)")
	}
	return cfg, nil
}
