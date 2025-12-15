//go:build probefile
// +build probefile

package config

import (
	"context"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/file"
)

type FileConfig map[string]*file.Config

func (c FileConfig) GoAll(ctx context.Context, f BuilderVisitor, p ConfigProcessor) {
	goAll(ctx, c, fileIsNil, file.Strategy, f, p)
}

func fileIsNil(c *file.Config) bool {
	return c == nil
}
