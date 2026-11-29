package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const minSecretLen = 32

type Config struct {
	Port          string
	DBPath        string
	SessionSecret []byte
	CookieSecure  bool 
	DebugRoutes   bool 
}

func Load() (Config, error) {
	envFile := os.Getenv("ENV_FILE")
	if envFile == "" {
		envFile = ".env"
	}
	if err := loadDotEnv(envFile); err != nil {
		return Config{}, err
	}

	var c Config
	var missing []string

	c.Port = os.Getenv("PORT")
	if c.Port == "" {
		missing = append(missing, "PORT")
	}
	c.DBPath = os.Getenv("DB_PATH")
	if c.DBPath == "" {
		missing = append(missing, "DB_PATH")
	}
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		missing = append(missing, "SESSION_SECRET")
	}
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("не заданы переменные окружения: %s (скопируйте .env.example в .env и заполните)",
			strings.Join(missing, ", "))
	}

	if n, err := strconv.Atoi(c.Port); err != nil || n < 1 || n > 65535 {
		return Config{}, fmt.Errorf("PORT должен быть числом от 1 до 65535, получено %q", c.Port)
	}
	if len(secret) < minSecretLen {
		return Config{}, fmt.Errorf("SESSION_SECRET слишком короткий: нужно не меньше %d символов", minSecretLen)
	}
	c.SessionSecret = []byte(secret)

	var err error
	if c.CookieSecure, err = envBool("COOKIE_SECURE"); err != nil {
		return Config{}, err
	}
	if c.DebugRoutes, err = envBool("DEBUG_ROUTES"); err != nil {
		return Config{}, err
	}
	return c, nil
}

func envBool(key string) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: ожидается true или false, получено %q", key, v)
	}
	return b, nil
}

func loadDotEnv(path string) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("чтение %s: %w", path, err)
	}
	for n, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, val, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return fmt.Errorf("%s:%d: ожидается строка вида KEY=VALUE", path, n+1)
		}
		val = strings.TrimSpace(val)
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') && val[len(val)-1] == val[0] {
			val = val[1 : len(val)-1]
		} else if i := strings.Index(val, " #"); i >= 0 {
			val = strings.TrimSpace(val[:i])
		}
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
	return nil
}
