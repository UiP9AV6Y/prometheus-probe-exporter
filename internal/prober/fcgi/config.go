package fcgi

import (
	stdnet "net"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("fcgi")

var (
	DefaultContentType probe.ContentType = probe.ContentTypePlainText
	DefaultExpect      probe.Expect      = probe.Expect(`code == 200`)
)

type Config struct {
	probe.Schedule    `yaml:",inline"`
	probe.HTTPRequest `yaml:",inline"`

	UnixSocket probe.FilePath `yaml:"unix_socket"`

	Expect      probe.Expect      `yaml:"expect,omitempty"`
	ContentType probe.ContentType `yaml:"content_type,omitempty"`

	CGI `yaml:"cgi"`
}

func (c *Config) SetDirectory(d string) {
	if c == nil {
		return
	}

	r := probe.FilePath(d)
	if c.UnixSocket != "" {
		c.UnixSocket = r.JoinAbs(c.UnixSocket)
	}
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

func (c *Config) Addr() (stdnet.Addr, error) {
	if c == nil {
		return probe.DefaultTCPNetworkAddr, nil
	}

	if c.UnixSocket != "" {
		return c.UnixSocket.Addr(), nil
	}

	return c.HTTPRequest.Addr()
}
