package config

import (
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	DNSDAddr string `yaml:"dnsd_addr" env-required:"true"`
}

var instance *Config
var loadErr error
var once sync.Once

func GetConfig() (*Config, error) {
	once.Do(func() {
		instance = &Config{}
		loadErr = cleanenv.ReadConfig("./dnsctl/internal/config/config.yaml", instance)
	})
	return instance, loadErr
}
