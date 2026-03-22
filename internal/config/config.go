package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Env              string           `yaml:"env" env:"ENV" env-required:"true"`
	PostgreConfig    PostgreConfig    `yaml:"psql"`
	ServerHttpConfig ServerHttpConfig `yaml:"http_server"`
	TokenConfig      TokenConfig      `yaml:"jwt"`
}

type PostgreConfig struct {
	Host     string `yaml:"host" env:"PG_HOST" env-default:"localhost"`
	Port     string `yaml:"port" env:"PG_PORT" env-default:"5432"`
	DBName   string `yaml:"dbname" env:"PG_DB_NAME" env-default:"db_booking_room"`
	SSLMode  string `yaml:"sslmode" env:"PG_SSLMODE" env-default:"disable"`
	User     string `yaml:"user" env:"PG_USER" env-default:"db_booking_room_user"`
	Password string `env:"PG_PASSWORD"`
}

func (c *PostgreConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.DBName,
		c.SSLMode,
	)
}

type ServerHttpConfig struct {
	Host        string        `yaml:"host" env:"SH_HOST" env-default:"localhost"`
	Port        string        `yaml:"port" env:"SH_PORT" env-default:"8080"`
	Timeout     time.Duration `yaml:"timeout" env:"SH_TIMEOUT" env-default:"10s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env:"SH_IDLE_TIMEOUT" env-default:"60s"`
}

func (c *ServerHttpConfig) Addr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

type TokenConfig struct {
	AccessTokenTTL  time.Duration `yaml:"access_token_ttl" env-default:"15m"`
	RefreshTokenTTL time.Duration `yaml:"refresh_token_ttl" env-default:"43200m"`
	AccessSecret    []byte        `env:"ACCESS_SECRET" env-default:"secret"`
	RefreshSecret   []byte        `env:"REFRESH_SECRET" env-default:"secret"`
}

func MustLoad() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("faild load .env file: %s", err.Error())
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		log.Fatalf("CONFIG_PATH is no set")
	}

	if _, err := os.Stat(configPath); err != nil {
		log.Fatalf("cannot read CONFIG_PATH: %s", err.Error())
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config: %s", err.Error())
	}

	return &cfg
}
