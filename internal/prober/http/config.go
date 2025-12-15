package http

import (
	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("http")

var (
	DefaultContentType probe.ContentType = probe.ContentTypePlainText
	DefaultExpect      probe.Expect      = probe.Expect(`code == 200`)
)

type Config struct {
	probe.Schedule    `yaml:",inline"`
	probe.HTTPRequest `yaml:",inline"`

	Expect      probe.Expect      `yaml:"expect,omitempty"`
	ContentType probe.ContentType `yaml:"content_type,omitempty"`

	FollowRedirects int                `yaml:"follow_redirects"`
	Proxy           config.ProxyConfig `yaml:"proxy,omitempty"`
}

func (c *Config) Validate() error {
	if c == nil {
		return nil
	}

	if err := c.ContentType.Validate(); err != nil {
		return err
	}

	return nil
}

func (c *Config) Clone() *Config {
	var result *Config
	if c != nil {
		result = &(*c)
	}

	result.HTTPRequest = *(result.HTTPRequest.Clone())
	result.Expect = result.Expect.Or(DefaultExpect)
	result.ContentType = result.ContentType.Or(DefaultContentType)

	return result
}
