package mock

import (
	"errors"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("mock")

var (
	ErrMessageTooLong = errors.New("error message is too long")
)

type Config struct {
	probe.Schedule `yaml:",inline"`
	Error          string `yaml:"error,omitempty"`
}

func (c *Config) Validate() error {
	if c == nil {
		return nil
	}

	if len(c.Error) > 16 {
		return ErrMessageTooLong
	}

	return nil
}

func (c *Config) Clone() *Config {
	var result *Config
	if c != nil {
		result = &(*c)
	}

	return result
}

func (c *Config) Err() error {
	if c == nil || c.Error == "" {
		return nil
	}

	return errors.New(c.Error)
}
