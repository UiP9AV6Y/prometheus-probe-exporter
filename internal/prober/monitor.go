package prober

import (
	"context"
	"log/slog"
	"sync"
	"time"

	movingaverage "github.com/RobinUS2/golang-moving-average"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

var (
	DefaultMonitorName = "unknown"
)

type MonitorOptions struct {
	Logger *slog.Logger

	Delay    time.Duration
	Interval time.Duration
	Timeout  time.Duration
}

type Monitor struct {
	prober probe.Prober
	logger *slog.Logger

	module string
	probe  probe.Strategy

	delay    time.Duration
	interval time.Duration
	timeout  time.Duration

	raise int64
	fall  int64
	avg   *movingaverage.MovingAverage
	mu    sync.RWMutex
}

func NewMonitor(module string, strat probe.Strategy, prober probe.Prober, opts MonitorOptions) *Monitor {
	result := &Monitor{
		module:   module,
		probe:    strat,
		prober:   prober,
		logger:   slog.Default(),
		interval: probe.DefaultInterval,
		timeout:  probe.DefaultTimeout,
		avg:      movingaverage.New(5),
	}

	if opts.Logger != nil {
		result.logger = opts.Logger
	}

	if opts.Delay > 0 {
		result.delay = opts.Delay
	}

	if opts.Interval > 0 {
		result.interval = opts.Interval
	}

	if opts.Timeout > 0 {
		result.timeout = opts.Timeout
	}

	if result.timeout > result.interval {
		result.timeout = result.interval
	}

	return result
}

func (m *Monitor) Module() string {
	return m.module
}

func (m *Monitor) Probe() probe.Strategy {
	return m.probe
}

func (m *Monitor) Delay() time.Duration {
	return m.delay
}

func (m *Monitor) Interval() time.Duration {
	return m.interval
}

func (m *Monitor) Timeout() time.Duration {
	return m.timeout
}

func (m *Monitor) Stats() Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := Stats{
		Module:        m.module,
		Probe:         m.probe,
		TotalSuccess:  m.raise,
		TotalFailures: m.fall,
		AvgExecution:  m.avg.Avg(),
	}

	return stats
}

func (m *Monitor) Monitor(ctx context.Context, logger *slog.Logger) error {
	var ticker *time.Ticker
	if m.delay > 0 {
		m.logger.Debug("sleep before starting monitor loop", "delay", m.delay)
		ticker = time.NewTicker(m.delay)
		if err := m.sleep(ctx, ticker.C); err != nil {
			ticker.Stop()
			return err
		}
		ticker.Reset(m.interval)
	} else {
		ticker = time.NewTicker(m.interval)
	}
	defer ticker.Stop()

	for {
		if err := m.check(ctx, logger); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			m.logger.Debug("tick event arrived", "interval", m.interval)
		}
	}
}

func (m *Monitor) sleep(ctx context.Context, ch <-chan time.Time) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ch:
			return nil
		}
	}
}

func (m *Monitor) check(ctx context.Context, pogger *slog.Logger) error {
	var raise, fall int64

	probeCtx, cancel := context.WithTimeout(ctx, m.timeout)
	defer cancel()

	start := time.Now()
	err := m.prober.Probe(probeCtx, pogger)
	elapsed := time.Since(start)

	m.mu.Lock()
	m.avg.Add(elapsed.Seconds())
	if err != nil {
		m.fall++
		fall = m.fall
	} else {
		m.raise++
		raise = m.raise
	}
	m.mu.Unlock()

	if err != nil {
		pogger.Info("probe failed", "duration", elapsed, "total", fall, "err", err)
	} else {
		pogger.Info("probe succeeded", "duration", elapsed, "total", raise)
	}

	// TODO: do we need this? probes should not be able to terminate the system
	return nil
}
