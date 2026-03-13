package config

import "time"

type Config struct {
	Server   ServerConfig
	Business BusinessConfig
}

type ServerConfig struct {
	Port         int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type BusinessConfig struct {
	DefaultCVIntake        float64
	DefaultSupplyFactor    float64
	DefaultElasticityRange float64
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         8081,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
		Business: BusinessConfig{
			DefaultCVIntake:        0.10,
			DefaultSupplyFactor:    1.15,
			DefaultElasticityRange: 0.10,
		},
	}
}
