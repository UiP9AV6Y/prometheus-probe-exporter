package tcp

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net"

	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/fsm"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/log"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type prober struct {
	addr net.Addr
	tls  *tls.Config

	states   fsm.StateRunners
	captures map[string]config.SecretReader
	ending   fsm.Option
}

func (c *Config) Prober(ctx context.Context) (probe.Prober, error) {
	data := c.Clone()
	var err error
	result := &prober{}

	if c.TLS != nil {
		result.tls, err = config.NewTLSConfigWithContext(ctx, c.TLS)
		if err != nil {
			return nil, err
		}
	}

	result.addr, err = data.Network.Addr("tcp")
	if err != nil {
		return nil, err
	}

	result.captures, err = c.Variables.SecretReaders()
	if err != nil {
		return nil, err
	}

	if split, err := c.LineEnding.SplitFunc(); err != nil {
		return nil, err
	} else {
		nl := c.LineEnding.Bytes()
		result.ending = fsm.WithLineEnding(nl, split)
	}

	result.states, err = c.XCH.StateRunners()
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (p *prober) Probe(ctx context.Context, logger *slog.Logger) error {
	conn, err := p.connect(ctx, logger)
	if err != nil {
		return err
	}
	defer conn.Close()
	logger.Debug("connection succeeded", "local", log.StringerValue(conn.LocalAddr()), "remote", log.StringerValue(conn.RemoteAddr()))

	opts, err := p.newOptions(ctx, logger)
	if err != nil {
		return err
	}

	scope := fsm.NewArgs(conn, conn, opts...)
	_, err = p.states.Run(ctx, scope)
	if err != nil {
		return err
	}

	return nil
}

func (p *prober) newOptions(ctx context.Context, logger *slog.Logger) ([]fsm.Option, error) {
	opts := make([]fsm.Option, 0, len(p.captures)+2)
	for k, c := range p.captures {
		v, err := c.Fetch(ctx)
		if err != nil {
			return nil, err
		}

		opts = append(opts, fsm.WithCapture(k, v))
	}

	opts = append(opts, fsm.WithLogger(logger))
	opts = append(opts, p.ending)

	return opts, nil
}

func (p *prober) connect(ctx context.Context, logger *slog.Logger) (net.Conn, error) {
	dialer := &net.Dialer{}
	if dl, ok := ctx.Deadline(); ok {
		dialer.Deadline = dl
	}

	if p.tls == nil {
		logger.Debug("using plain TCP connection dialup", "net", p.addr.Network(), "addr", log.StringerValue(p.addr))
		return dialer.DialContext(ctx, p.addr.Network(), p.addr.String())
	}

	tlsDialer := &tls.Dialer{
		NetDialer: dialer,
		Config:    p.tls,
	}

	logger.Debug("using TLS connection dialup", "net", p.addr.Network(), "addr", log.StringerValue(p.addr))
	return tlsDialer.DialContext(ctx, p.addr.Network(), p.addr.String())
}
