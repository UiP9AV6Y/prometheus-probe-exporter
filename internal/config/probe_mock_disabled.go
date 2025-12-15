//go:build !probemock
// +build !probemock

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type MockConfig map[string]probe.Builder

func (c MockConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("mock", b)
}

func (c MockConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
