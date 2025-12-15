//go:build probefcgi
// +build probefcgi

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/fcgi"
)

type FCGIConfig map[string]*fcgi.Config

func (c FCGIConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, fcgiIsNil, fcgi.Strategy, f, p)
}

func fcgiIsNil(c *fcgi.Config) bool {
	return c == nil
}
