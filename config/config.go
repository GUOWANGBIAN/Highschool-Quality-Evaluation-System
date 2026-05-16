package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	MQ       MQConfig       `yaml:"mq"`
	JWT      JWTConfig      `yaml:"jwt"`
	Casdoor  CasdoorConfig  `yaml:"casdoor"`
	Storage  StorageConfig  `yaml:"storage"`
}

type AppConfig struct {
	Name string `yaml:"name"`
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Master       string `yaml:"master"`
	Slaves       []string `yaml:"slaves"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type RedisConfig struct {
	Addrs    []string `yaml:"addrs"`
	Password string   `yaml:"password"`
	Cluster  bool     `yaml:"cluster"`
}

type MQConfig struct {
	URL string `yaml:"url"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret"`
	ExpireHour int    `yaml:"expire_hour"`
}

type CasdoorConfig struct {
	Endpoint string `yaml:"endpoint"`
	ClientID string `yaml:"client_id"`
}

type StorageConfig struct {
	Path string `yaml:"path"`
	URL  string `yaml:"url"`
}

func Load() *Config {
	cfg := &Config{
		App: AppConfig{Name: "省级综合素质评价系统", Port: "8080", Mode: "debug"},
		Database: DatabaseConfig{
			Master:       "host=localhost user=postgres password=postgres dbname=provincial_eval port=5432 sslmode=disable",
			MaxOpenConns: 100,
			MaxIdleConns: 20,
		},
		Redis: RedisConfig{Addrs: []string{"localhost:6379"}},
		MQ:    MQConfig{URL: "amqp://guest:guest@localhost:5672/"},
		JWT:   JWTConfig{Secret: "provincial-eval-jwt-secret-2024", ExpireHour: 24},
		Storage: StorageConfig{Path: "./uploads", URL: "http://localhost:8080/uploads"},
	}

	if data, err := os.ReadFile("config/config.yaml"); err == nil {
		yaml.Unmarshal(data, cfg)
	}
	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.Database.Master = v
	}
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		cfg.Redis.Addrs = []string{v}
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("PORT"); v != "" {
		cfg.App.Port = v
	}
	return cfg
}
