package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	runsync "github.com/oklog/run"
	"github.com/prometheus/common/promslog"
	"github.com/prometheus/exporter-toolkit/web"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/cli"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/health"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/metrics"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/secrets"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/version"
)

// gracePeriod is the time given for reload/shutdown activities before
// a hard interrupt
var gracePeriod = 5 * time.Second

func main() {
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}

func run(argv []string, o, e io.Writer) int {
	c, err := cli.ParseContext(argv, o, e)
	if err != nil {
		return 1
	} else if c == nil {
		return 0
	}

	logger := promslog.New(c.LogConfig)
	pingLogger := promslog.New(c.PingLogConfig)
	probeLogger := promslog.New(c.ProbeLogConfig)

	secrets.InitDefault(c.SecretsEnvPrefix, logger)

	copts := prober.ControllerOptions{
		Logger:      logger,
		ProbeLogger: probeLogger,
	}
	pc := prober.NewController(c.ConfigFile, copts)

	mh, _, err := metrics.NewHandler(c.MetricsConfig.Collectors(pc), logger)
	if err != nil {
		logger.Error("unable to set up metrics handler", "err", err)
		return 1
	}

	hh, err := health.NewHandler(pingLogger)
	if err != nil {
		logger.Error("unable to set up health handler", "err", err)
		return 1
	}

	srv, err := http.NewServer(
		http.WithLogger(logger),
		http.WithRoute("/metrics", mh),
		http.WithRoute(hh.ReadyRoute("/-")),
		http.WithRoute(hh.HealthyRoute("/-")),
	)
	if err != nil {
		logger.Error("unable to set up HTTP server", "err", err)
		return 1
	}

	reloadCtx, reloadCancel := context.WithTimeout(context.Background(), gracePeriod)
	defer reloadCancel()
	if err := pc.Reload(reloadCtx); err != nil {
		logger.Error("Error loading config", "err", err)
		return 1
	}

	if c.Validate {
		logger.Info("Config file is ok exiting...")
		return 0
	}

	hh.Activate()

	return calcExitStatus(loop(srv, pc, c, logger))
}

func calcExitStatus(err error) int {
	if err == nil {
		return 0
	}

	errGraceful := []error{
		context.Canceled,
		stdhttp.ErrServerClosed,
		prober.ErrServerClosed,
	}
	for _, graceful := range errGraceful {
		if errors.Is(err, graceful) {
			return 0
		}
	}

	return 1
}

func loop(srv *stdhttp.Server, pc *prober.Controller, c *cli.Context, logger *slog.Logger) error {
	var g runsync.Group

	srvStart := func() error {
		err := web.ListenAndServe(srv, c.WebConfig, logger)
		if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
			logger.Error("HTTP server terminated", "err", err)
		}

		return err
	}
	srvStop := func(_ error) {
		logger.Debug("shutting down HTTP server")

		ctx, cancel := context.WithTimeout(context.Background(), gracePeriod)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Warn("unable to shut down HTTP server", "err", err)
		}
	}

	prbStart := func() error {
		err := pc.Run()
		if err != nil && !errors.Is(err, prober.ErrServerClosed) {
			logger.Error("probe controller terminated", "err", err)
		}

		return err
	}
	prbStop := func(_ error) {
		logger.Debug("shutting down probe controller")

		if err := pc.Stop(); err != nil {
			logger.Warn("unable to shut down probe controller", "err", err)
		}
	}

	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	hupCtx, hupCancel := context.WithCancel(context.Background())
	hupStart := func() error {
		for {
			select {
			case s := <-hup:
				logger.Info("received reload signal", "signal", s)
			case <-hupCtx.Done():
				return hupCtx.Err()
			}

			rlCtx, rlCancel := context.WithTimeout(hupCtx, gracePeriod)
			if err := pc.Reload(rlCtx); err != nil {
				logger.Warn("Failed to reload config", "err", err)
			}
			rlCancel()
		}
	}
	hupStop := func(_ error) {
		logger.Debug("dismantling reload handler")
		hupCancel()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	sigCtx, sigCancel := context.WithCancel(context.Background())
	sigStart := func() error {
		select {
		case s := <-sig:
			logger.Info("received shutdown signal", "signal", s)
			return nil
		case <-sigCtx.Done():
			return sigCtx.Err()
		}
	}
	sigStop := func(_ error) {
		logger.Debug("dismantling shutdown handler")
		sigCancel()
	}

	g.Add(srvStart, srvStop)
	g.Add(prbStart, prbStop)
	g.Add(hupStart, hupStop)
	g.Add(sigStart, sigStop)

	logger.Info("starting probe_exporter", "version", version.Version())
	return g.Run()
}

func wait(svc chan error, reload, stop func(context.Context) error, logger *slog.Logger) int {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)

	for {
		select {
		case s := <-sig:
			if s == syscall.SIGHUP {
				logger.Debug("reloading configuration")
				if err := reload(context.Background()); err != nil {
					logger.Warn("unable to reload configuration", "err", err)
				}
			} else {
				logger.Debug("received shutdown signal", "signal", s)
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := stop(ctx); err != nil {
					logger.Warn("unable to shut down HTTP server", "err", err)
				}

				return 0
			}
		case err := <-svc:
			if err == nil || errors.Is(err, stdhttp.ErrServerClosed) {
				logger.Debug("HTTP server shut down cleanly")
				return 0
			} else {
				logger.Error("HTTP server encountered a problem", "err", err)
				return 1
			}
		}
	}
}
