package prober

import (
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type Stats struct {
	Module string
	Probe  probe.Strategy

	TotalSuccess  int64
	TotalFailures int64
	AvgExecution  float64
}
