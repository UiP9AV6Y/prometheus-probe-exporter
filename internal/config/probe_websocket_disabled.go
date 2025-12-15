//go:build !probewebsocket
// +build !probewebsocket

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type WebsocketConfig map[string]probe.Builder

func (c WebsocketConfig) UnmarshalYAML(b []byte) error {
	return disabledUnmarshalYAMLMap("websocket", b)
}

func (c WebsocketConfig) GoAll(_ context.Context, _ BuilderVisitor, _ ConfigProcessor) {
}
