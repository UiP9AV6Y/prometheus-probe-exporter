//go:build probetcp
// +build probetcp

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/tcp"
)

type TCPConfig map[string]*tcp.Config

func (c TCPConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, tcpIsNil, tcp.Strategy, f, p)
}

func tcpIsNil(c *tcp.Config) bool {
	return c == nil
}
