package file

import (
	"errors"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const Strategy = probe.Strategy("file")

var (
	ErrFilePathRequired = errors.New("path config is missing")

	DefaultContentType probe.ContentType = probe.ContentTypePlainText
	DefaultExpect      probe.Expect      = probe.Expect(`exists == true`)
	DefaultFilePath    probe.FilePath    = probe.FilePath("/etc/hosts")
)

type Config struct {
	probe.Schedule `yaml:",inline"`
	Expect         probe.Expect      `yaml:"expect,omitempty"`
	ContentType    probe.ContentType `yaml:"content_type,omitempty"`
	FilePath       probe.FilePath    `yaml:"path,omitempty"`
}

func (c *Config) SetDirectory(d string) {
	if c == nil {
		return
	}

	r := probe.FilePath(d)
	c.FilePath = r.JoinAbs(c.FilePath)
}

func (c *Config) Validate() error {
	if c == nil {
		return nil
	}

	if c.FilePath == "" {
		return ErrFilePathRequired
	}

	if err := c.Schedule.Validate(); err != nil {
		return err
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

	result.FilePath = result.FilePath.Or(DefaultFilePath)
	result.Expect = result.Expect.Or(DefaultExpect)
	result.ContentType = result.ContentType.Or(DefaultContentType)

	return result
}
