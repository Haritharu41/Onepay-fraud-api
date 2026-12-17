package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort string

	DBHost, DBPort, DBUser, DBPassword, DBName, DBSSLMode string

	DBMaxConns        int32
	DBMinConns        int32
	DBConnectTimeout  time.Duration
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration
}

func Load() (*Config, error) {
	c := &Config{
		ServerPort: get("SERVER_PORT", "8080"),
		DBHost:     get("DB_HOST", "localhost"),
		DBPort:     get("DB_PORT", "5432"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  get("DB_SSLMODE", "disable"),
	}
	if c.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD environment variable is required")
	}

	var err error
	var n int
	if n, err = getInt("DB_MAX_CONNS", 10); err != nil {
		return nil, err
	}
	c.DBMaxConns = int32(n)
	if n, err = getInt("DB_MIN_CONNS", 2); err != nil {
		return nil, err
	}
	c.DBMinConns = int32(n)
	if n, err = getInt("DB_CONNECT_TIMEOUT_SEC", 5); err != nil {
		return nil, err
	}
	c.DBConnectTimeout = time.Duration(n) * time.Second
	if n, err = getInt("DB_MAX_CONN_LIFETIME_MIN", 30); err != nil {
		return nil, err
	}
	c.DBMaxConnLifetime = time.Duration(n) * time.Minute
	if n, err = getInt("DB_MAX_CONN_IDLE_MIN", 5); err != nil {
		return nil, err
	}
	c.DBMaxConnIdleTime = time.Duration(n) * time.Minute

	if c.DBMaxConns < 1 || c.DBMinConns < 0 || c.DBMinConns > c.DBMaxConns {
		return nil, fmt.Errorf("invalid pool size: DB_MIN_CONNS=%d DB_MAX_CONNS=%d", c.DBMinConns, c.DBMaxConns)
	}
	return c, nil
}

// DSN builds the connection URL. url.UserPassword escapes special characters in the password.
func (c *Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DBUser, c.DBPassword),
		Host:     c.DBHost + ":" + c.DBPort,
		Path:     c.DBName,
		RawQuery: "sslmode=" + url.QueryEscape(c.DBSSLMode),
	}
	return u.String()
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", key, v)
	}
	return n, nil
}
