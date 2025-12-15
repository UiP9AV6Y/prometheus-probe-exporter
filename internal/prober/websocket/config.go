package websocket

import (
	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("websocket")

var (
	DefaultOrigin = "null"
)

type Config struct {
	probe.Schedule    `yaml:",inline"`
	probe.HTTPRequest `yaml:",inline"`

	Proxy config.ProxyConfig `yaml:"proxy,omitempty"`
}

func (c *Config) Clone() *Config {
	var result *Config
	if c != nil {
		result = &(*c)
	}

	result.HTTPRequest = *(result.HTTPRequest.Clone())

	return result
}
