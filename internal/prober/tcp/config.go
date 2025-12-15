package tcp

import (
	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("tcp")

type Config struct {
	probe.Schedule `yaml:",inline"`
	probe.Network  `yaml:",inline"`

	LineEnding probe.LineEnding `yaml:"line_ending,omitempty"`
	Variables  probe.Variables  `yaml:"variables,omitempty"`

	TLS *config.TLSConfig `yaml:"tls,omitempty"`
	XCH probe.Messages    `yaml:"exchange,omitempty"`
}

func (c *Config) SetDirectory(dir string) {
	if c == nil {
		return
	}

	if c.TLS != nil {
		c.TLS.SetDirectory(dir)
	}

	if c.Variables != nil {
		c.Variables.SetDirectory(dir)
	}
}

func (c *Config) Validate() error {
	if c == nil {
		return nil
	}

	if c.TLS != nil {
		if err := c.TLS.Validate(); err != nil {
			return err
		}
	}

	if c.Variables != nil {
		if err := c.Variables.Validate(); err != nil {
			return err
		}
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
