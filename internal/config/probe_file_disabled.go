//go:build !probefile
// +build !probefile

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type FileConfig map[string]probe.Builder

func (c FileConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("file", b)
}

func (c FileConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
