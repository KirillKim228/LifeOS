package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

const envFile = ".env"

type Config struct {
	Addr            string        `env:"ADDR" env-default:":8080" env-description:"адрес сервера"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" env-default:"5s" env-description:"таймаут чтения запроса"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" env-default:"5s" env-description:"ожидание запросов при остановке"`
	DatabaseURL     string        `env:"DATABASE_URL" env-required:"true" env-description:"строка подключения к PostgreSQL"`
}

func Load() (Config, error) {
	var cfg Config

	_, err := os.Stat(envFile)
	if errors.Is(err, fs.ErrNotExist) {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			return Config{}, fmt.Errorf("чтение переменных окружения: %w", err)
		}
		return cfg, nil
	}

	if err != nil {
		return Config{}, fmt.Errorf("проверка существования файла %s: %w", envFile, err)
	}

	if err := cleanenv.ReadConfig(envFile, &cfg); err != nil {
		return Config{}, fmt.Errorf("чтение конфигурации из файла %s: %w", envFile, err)
	}
	return cfg, nil
}
