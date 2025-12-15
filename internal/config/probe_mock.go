//go:build probemock
// +build probemock

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/mock"
)

type MockConfig map[string]*mock.Config

func (c MockConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, mockIsNil, mock.Strategy, f, p)
}

func mockIsNil(c *mock.Config) bool {
	return c == nil
}
