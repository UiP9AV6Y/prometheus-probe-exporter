package config

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	yaml "github.com/goccy/go-yaml"
	"golang.org/x/sync/errgroup"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type BuilderVisitor func(context.Context, string, probe.Strategy, probe.Builder) error

// ConfigProcessor hides the implementation detail of errgroup.Group from consumers
type ConfigProcessor interface {
	Go(func() error)
}

type Config struct {
	Mock      MockConfig      `yaml:"mock,omitempty"`
	FCGI      FCGIConfig      `yaml:"fcgi,omitempty"`
	File      FileConfig      `yaml:"file,omitempty"`
	HTTP      HTTPConfig      `yaml:"http,omitempty"`
	TCP       TCPConfig       `yaml:"tcp,omitempty"`
	Websocket WebsocketConfig `yaml:"websocket,omitempty"`

	Checksum string `yaml:"checksum,omitempty"`
}

func LoadFile(ctx context.Context, p string) (*Config, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return LoadReader(ctx, f, filepath.Base(p))
}

func LoadBytes(ctx context.Context, b []byte, dir string) (*Config, error) {
	r := bytes.NewReader(b)

	return LoadReader(ctx, r, dir)
}

func LoadReader(ctx context.Context, r io.Reader, dir string) (*Config, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	c := &Config{}
	h := sha256.New()
	t := io.TeeReader(r, h)
	p := newConfigProcessor(abs)
	d := yaml.NewDecoder(t, yaml.Validator(p), yaml.Strict())
	if err := d.DecodeContext(ctx, c); err != nil {
		return nil, errors.New(yaml.FormatError(err, false, false))
	}

	c.Checksum = hex.EncodeToString(h.Sum(nil))

	return c, nil
}

func (c *Config) CalculateSplay() time.Duration {
	var totalProbes int64
	var maxInterval time.Duration
	var maxDuration time.Duration
	visitor := func(i interface{}) {
		totalProbes += 1
		interval := probe.GetInterval(i)
		if interval > maxInterval {
			maxInterval = interval
		}
	}

	for _, i := range c.FCGI {
		visitor(i)
	}

	for _, i := range c.File {
		visitor(i)
	}

	for _, i := range c.HTTP {
		visitor(i)
	}

	for _, i := range c.Mock {
		visitor(i)
	}

	for _, i := range c.TCP {
		visitor(i)
	}

	for _, i := range c.Websocket {
		visitor(i)
	}

	if totalProbes == 0 {
		return maxDuration
	}

	maxDuration = time.Duration(totalProbes) * time.Second
	if maxInterval == 0 {
		maxInterval = maxDuration
	}

	if splay := time.Duration(maxInterval.Nanoseconds() / totalProbes); splay < maxDuration {
		return splay
	}

	return maxDuration
}

func (c *Config) ParallelBuilders(ctx context.Context, f BuilderVisitor) error {
	g, gCtx := errgroup.WithContext(ctx)

	c.FCGI.GoAll(gCtx, f, g)
	c.File.GoAll(gCtx, f, g)
	c.HTTP.GoAll(gCtx, f, g)
	c.Mock.GoAll(gCtx, f, g)
	c.TCP.GoAll(gCtx, f, g)
	c.Websocket.GoAll(gCtx, f, g)

	return g.Wait()
}

func disabledUnmarshalYAMLMap(probe string, b []byte) error {
	var m map[string]interface{}
	if err := yaml.Unmarshal(b, &m); err != nil {
		return err
	}

	if len(m) > 0 {
		return errors.New("support for " + probe + " probes has not been compiled into the binary")
	}

	return nil
}

func goAll[V probe.Builder](ctx context.Context, c map[string]V, iszero func(V) bool, s probe.Strategy, f BuilderVisitor, p ConfigProcessor) {
	if c == nil {
		return
	}

	for m, b := range c {
		if iszero != nil && iszero(b) {
			continue
		}

		visit := func() error {
			return f(ctx, m, s, b)
		}
		p.Go(visit)
	}
}
