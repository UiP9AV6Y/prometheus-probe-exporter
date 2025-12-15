//go:build !probehttp
// +build !probehttp

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type HTTPConfig map[string]probe.Builder

func (c HTTPConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("http", b)
}

func (c HTTPConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
