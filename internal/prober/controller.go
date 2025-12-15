package prober

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	runsync "github.com/oklog/run"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/config"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

var (
	ErrNotRunning    = errors.New("no probing in progress")
	ErrServerClosed  = errors.New("controller has shut down")
	ErrReloadPending = errors.New("reload already in progress")
)

type ControllerOptions struct {
	Logger      *slog.Logger
	ProbeLogger *slog.Logger
}

type Controller struct {
	config string
	logger *slog.Logger
	pogger *slog.Logger

	prepared []*Monitor
	running  []*Monitor

	reload chan struct{}
	mu     sync.RWMutex
	cancel func()
}

func NewController(config string, opts ControllerOptions) *Controller {
	reload := make(chan struct{}, 1)
	result := &Controller{
		config: config,
		reload: reload,
		logger: slog.Default(),
		pogger: slog.Default(),
	}

	if opts.Logger != nil {
		result.logger = opts.Logger
	}

	if opts.ProbeLogger != nil {
		result.pogger = opts.ProbeLogger
	}

	return result
}

func (c *Controller) Stats() []Stats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	stats := make([]Stats, 0, len(c.running))
	for _, mon := range c.running {
		stats = append(stats, mon.Stats())
	}

	return stats
}

func (c *Controller) ReloadMonitors(m ...*Monitor) error {
	c.mu.Lock()
	c.prepared = m
	c.mu.Unlock()

	select {
	case c.reload <- struct{}{}:
		return nil
	default:
		return ErrReloadPending
	}
}

func (c *Controller) Reload(ctx context.Context) error {
	c.logger.Debug("loading config file", "file", c.config)
	cfg, err := config.LoadFile(ctx, c.config)
	if err != nil {
		return err
	}

	c.logger.Debug("config file loaded", "checksum", cfg.Checksum)

	var mu sync.RWMutex
	mons := []*Monitor{}
	splay := cfg.CalculateSplay()
	delay := 1 * time.Second // delay the first probe by a fixed amount
	visitor := func(vCtx context.Context, m string, s probe.Strategy, b probe.Builder) error {
		impl, err := b.Prober(vCtx)
		if err != nil {
			return err
		}
		opts := MonitorOptions{
			Logger:   c.logger.With("module", m, "probe", s),
			Delay:    delay,
			Interval: probe.GetInterval(b),
			Timeout:  probe.GetTimeout(b),
		}

		mu.Lock()
		mons = append(mons, NewMonitor(m, s, impl, opts))
		delay += splay
		mu.Unlock()

		return nil
	}
	if err := cfg.ParallelBuilders(ctx, visitor); err != nil {
		return err
	}

	c.logger.Debug("loading monitors", "count", len(mons), "splay", splay)
	return c.ReloadMonitors(mons...)
}

func (c *Controller) Run() error {
	var ctx context.Context

	c.mu.Lock()
	c.stop()
	ctx, c.cancel = context.WithCancel(context.Background())
	c.mu.Unlock()

	for {
		if err := c.run(ctx); err == nil {
			// nil errors (e.g. reload) are recoverable
			continue
		} else if errors.Is(err, context.Canceled) {
			// mask internal logic with a custom error
			return ErrServerClosed
		} else {
			// monitor error
			return err
		}
	}

	return nil
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.stop()
}

func (c *Controller) swap() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.running = c.prepared
	c.prepared = nil

	return nil
}

func (c *Controller) run(ctx context.Context) error {
	var g runsync.Group

	reloadCtx, reloadCancel := context.WithCancel(ctx)
	reloadStart := func() error {
		select {
		case <-c.reload:
			c.logger.Debug("reloading probe controller")
			return c.swap()
		case <-reloadCtx.Done():
			return reloadCtx.Err()
		}
	}
	reloadStop := func(_ error) {
		reloadCancel()
	}
	g.Add(reloadStart, reloadStop)

	c.logger.Info("adding probe monitors", "count", len(c.running))
	c.mu.RLock()
	for _, mon := range c.running {
		monCtx, monCancel := context.WithCancel(ctx)
		monStart := func() error {
			c.logger.Info("starting probe monitor",
				"module", mon.Module(),
				"probe", mon.Probe(),
				"delay", mon.Delay(),
				"interval", mon.Interval(),
				"timeout", mon.Timeout())
			return mon.Monitor(monCtx, c.pogger.With("module", mon.Module(), "probe", mon.Probe()))
		}
		monStop := func(_ error) {
			c.logger.Info("stopping probe monitor",
				"module", mon.Module(),
				"probe", mon.Probe())
			monCancel()
		}
		g.Add(monStart, monStop)
	}
	c.mu.RUnlock()

	return g.Run()
}

func (c *Controller) stop() error {
	if c.cancel == nil {
		return ErrNotRunning
	}

	c.logger.Debug("stopping probe controller")
	c.cancel()
	c.cancel = nil

	return nil
}
