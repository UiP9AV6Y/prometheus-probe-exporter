//go:build !probefcgi
// +build !probefcgi

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type FCGIConfig map[string]probe.Builder

func (c FCGIConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("fcgi", b)
}

func (c FCGIConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
