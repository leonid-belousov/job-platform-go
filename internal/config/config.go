package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env              string `yaml:"env" env-default:"local"`
	ConnectionString string `yaml:"connection_string" env-required:"true"`
	HTTPServer       `yaml:"http_server"`
	JWT              `yaml:"jwt"`
}

type HTTPServer struct {
	Address     string        `yaml:"address" env-default:"localhost:8082"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

type JWT struct {
	Realm      string `yaml:"realm" env-required:"true"`
	Key        string `yaml:"key" env-required:"true"`
	TimeoutSec int    `yaml:"timeout_sec" env-default:"5"`
	MaxRefresh int    `yaml:"max_refresh" env-default:"5"`
}

func MustLoadConfig() *Config {
	config := os.Getenv("CONFIG_PATH")
	if config == "" {
		log.Fatal("CONFIG_PATH environment variable not set")
	}

	if _, err := os.Stat(config); os.IsNotExist(err) {
		log.Fatalf("CONFIG_PATH does not exist: %s", config)
	}

	var cfg Config
	if err := cleanenv.ReadConfig(config, &cfg); err != nil {
		log.Fatalf("Error reading config: %s", err)
	}
	return &cfg
}
