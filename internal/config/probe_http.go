//go:build probehttp
// +build probehttp

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/http"
)

type HTTPConfig map[string]*http.Config

func (c HTTPConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, httpIsNil, http.Strategy, f, p)
}

func httpIsNil(c *http.Config) bool {
	return c == nil
}
