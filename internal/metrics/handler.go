package metrics

import (
	"fmt"
	"log/slog"
	"net/http"

	bicol "github.com/UiP9AV6Y/buildinfo/prometheus/collector"
	"github.com/prometheus/client_golang/prometheus"
	promcol "github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	metcol "github.com/UiP9AV6Y/prometheus-probe-exporter/internal/metrics/collector"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/version"
)

type Config struct {
	CollectGolangMetrics  bool
	CollectProcessMetrics bool
	CollectVersionMetrics bool
}

func (c *Config) Collectors(ctrl *prober.Controller) []prometheus.Collector {
	colls := make([]prometheus.Collector, 0, 4)
	colls = append(colls, metcol.NewProberCollector(ctrl))

	if c == nil {
		return colls
	}

	if c.CollectGolangMetrics {
		colls = append(colls, promcol.NewGoCollector())
	}

	if c.CollectProcessMetrics {
		colls = append(colls, promcol.NewProcessCollector(promcol.ProcessCollectorOpts{}))
	}

	if c.CollectVersionMetrics {
		colls = append(colls, bicol.New(version.BuildInfo(), "probe_exporter"))
	}

	return colls
}

func NewHandler(colls []prometheus.Collector, logger *slog.Logger) (http.Handler, prometheus.Registerer, error) {
	reg := prometheus.NewRegistry()

	for _, col := range colls {
		if err := reg.Register(col); err != nil {
			return nil, nil, fmt.Errorf("unable to register collector: %w", err)
		}
	}

	logProxy := slog.NewLogLogger(logger.Handler(), slog.LevelWarn)
	handlerOpts := promhttp.HandlerOpts{
		Registry: reg,
		ErrorLog: logProxy,
	}

	return promhttp.HandlerFor(reg, handlerOpts), reg, nil
}
