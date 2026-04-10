package core_logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type LoggerConfig struct {
	Level  string `envconfig:"LOGGER_LEVEL" default:"DEBUG"`
	Folder string `envconfig:"LOGGER_FOLDER" required:"true"`
}

func NewConfig() (LoggerConfig, error) {
	var config LoggerConfig
	if err := envconfig.Process("", &config); err != nil {
		return LoggerConfig{}, fmt.Errorf("process envconfig for logger: %w", err)
	}
	return config, nil
}

func NewConfigMust() LoggerConfig {
	config, err := NewConfig()
	if err != nil {
		err = fmt.Errorf("got config: %w", err)
		panic(err)
	}
	return config
}
