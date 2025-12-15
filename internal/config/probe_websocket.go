//go:build probewebsocket
// +build probewebsocket

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/websocket"
)

type WebsocketConfig map[string]*websocket.Config

func (c WebsocketConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, websocketIsNil, websocket.Strategy, f, p)
}

func websocketIsNil(c *websocket.Config) bool {
	return c == nil
}
