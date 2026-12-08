package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Host     string
	Port     string
	NameDB   string
	User     string
	Password string
}

func Load() (Config, error) {
    err := godotenv.Load()
    if err != nil {
        return Config{}, fmt.Errorf("errors load data: %w", err)
    }

    connect := Config{
        Host: os.Getenv("DB_HOST"),
        Port: os.Getenv("DB_PORT"),
        NameDB: os.Getenv("DB_NAME"),
        User: os.Getenv("DB_USER"),
        Password: os.Getenv("DB_PASSWORD"),
    }

    if connect.Host == "" {
        return Config{}, fmt.Errorf("errors: host is empty")
    }
    if connect.NameDB == "" {
        return Config{}, fmt.Errorf("errors: name_DB is empty")
    }
    if connect.User == "" {
        return Config{}, fmt.Errorf("errors: user is empty")
    }
    if connect.Port == "" {
        return Config{}, fmt.Errorf("errors: port is empty")
    }
    if connect.Password == "" {
        return Config{}, fmt.Errorf("errors: password is empty")
    }

    return connect, nil
}

func (c Config) DSN() string {
    return fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		c.Host, c.Port, c.NameDB, c.User, c.Password)
}