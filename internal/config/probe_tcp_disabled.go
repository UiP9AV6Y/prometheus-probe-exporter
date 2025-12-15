//go:build !probetcp
// +build !probetcp

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type TCPConfig map[string]probe.Builder

func (c TCPConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("tcp", b)
}

func (c TCPConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
