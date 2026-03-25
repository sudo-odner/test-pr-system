package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig_DSN(t *testing.T) {
	cfg := PostgreConfig{
		User:     "user",
		Password: "password",
		Host:     "host",
		Port:     "5432",
		DBName:   "db",
		SSLMode:  "disable",
	}
	expected := "postgres://user:password@host:5432/db?sslmode=disable"
	assert.Equal(t, expected, cfg.DSN())
}

func TestConfig_Addr(t *testing.T) {
	cfg := ServerHTTPConfig{
		Host: "localhost",
		Port: "8080",
	}
	assert.Equal(t, "localhost:8080", cfg.Addr())
}
