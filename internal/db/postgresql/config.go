package postgresql

import (
	"fmt"
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	User string
	Pass string
	Host string
	Port string
	Name string
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		User: os.Getenv("DB_USER"),
		Pass: os.Getenv("DB_PASS"),
		Host: os.Getenv("DB_HOST"),
		Port: os.Getenv("DB_PORT"),
		Name: os.Getenv("DB_NAME"),
	}

	if cfg.User == "" || cfg.Pass == "" || cfg.Host == "" || cfg.Port == "" || cfg.Name == "" {
		return nil, fmt.Errorf("не все переменные окружения заданы")
	}

	return cfg, nil
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		c.User, c.Pass, c.Host, c.Port, c.Name)
}
