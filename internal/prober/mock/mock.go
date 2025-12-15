package mock

import (
	"context"
	"log/slog"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

func (c *Config) Prober(_ context.Context) (probe.Prober, error) {
	data := c.Clone()
	err := data.Err()
	do := func(_ context.Context, log *slog.Logger) error {
		log.Debug("simulating probe", "err", err)

		return err
	}

	return probe.ProberFunc(do), nil
}
