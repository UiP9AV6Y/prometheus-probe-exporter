package collector

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober"
)

const (
	Namespace       = "prober"
	SubsystemModule = "module"
	LabelProbe      = "probe"
	LabelModule     = "module"
)

var (
	descSuccessTotal = prometheus.NewDesc(prometheus.BuildFQName(Namespace, SubsystemModule, "success_total"),
		"Total number of time the probe module reported a healthy result.",
		[]string{LabelProbe, LabelModule}, nil)
	descFailureTotal = prometheus.NewDesc(prometheus.BuildFQName(Namespace, SubsystemModule, "failure_total"),
		"Total number of time the probe module reported an unhealthy result.",
		[]string{LabelProbe, LabelModule}, nil)
	descAvgExecTime = prometheus.NewDesc(prometheus.BuildFQName(Namespace, SubsystemModule, "avg_execution_time_seconds"),
		"Average time the probe module required throughout its lifecycle.",
		[]string{LabelProbe, LabelModule}, nil)
)

type probeCollector struct {
	ctrl *prober.Controller
}

func NewProberCollector(ctrl *prober.Controller) prometheus.Collector {
	result := &probeCollector{
		ctrl: ctrl,
	}

	return result
}

func (c *probeCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- descSuccessTotal
	ch <- descFailureTotal
	ch <- descAvgExecTime
}

func (c *probeCollector) Collect(ch chan<- prometheus.Metric) {
	for _, s := range c.ctrl.Stats() {
		p := s.Probe.String()

		ch <- prometheus.MustNewConstMetric(descSuccessTotal,
			prometheus.CounterValue,
			float64(s.TotalSuccess),
			p, s.Module,
		)
		ch <- prometheus.MustNewConstMetric(descFailureTotal,
			prometheus.CounterValue,
			float64(s.TotalFailures),
			p, s.Module,
		)
		ch <- prometheus.MustNewConstMetric(descAvgExecTime,
			prometheus.GaugeValue,
			s.AvgExecution,
			p, s.Module,
		)
	}
}
