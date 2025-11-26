package configs

import (
	"github.com/spf13/viper"
	"os"
)

type Config struct {
	Http     Http     `mapstructure:"http"`
	Database Database `mapstructure:"database"`
	Logger   Loger    `mapstructure:"logger"`
}

type Http struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type Database struct {
	HostDatabase string `mapstructure:"host_database"`
	PortDatabase string `mapstructure:"port_database"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	DbName       string `mapstructure:"db_name"`
}

type Loger struct {
	Level string `mapstructure:"level"`
}

func New() (*Config, error) {
	cfg := Config{}

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("configs/")

	err := v.ReadInConfig()
	if err != nil {
		return nil, err
	}

	for _, k := range v.AllKeys() {
		anyValue := v.Get(k)
		str, ok := anyValue.(string)
		if !ok {
			continue
		}

		replaced := os.ExpandEnv(str)
		v.Set(k, replaced)
	}

	err = v.Unmarshal(&cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
