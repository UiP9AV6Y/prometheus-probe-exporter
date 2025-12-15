package fcgi

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"

	"github.com/google/cel-go/cel"
	"github.com/yookoala/gofast"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/log"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const (
	CelVariableBody   = "body"
	CelVariableHeader = "header"
	CelVariableCode   = "code"
)

type prober struct {
	addr net.Addr
	tls  *tls.Config
	ct   probe.ContentType
	req  []http.RequestOption
	sess gofast.SessionHandler
	eval probe.CelInputEvaluator
}

func (c *Config) Prober(ctx context.Context) (probe.Prober, error) {
	data := c.Clone()
	var err error
	result := &prober{
		ct: data.ContentType,
	}

	result.addr, err = data.Addr()
	if err != nil {
		return nil, err
	}

	result.tls, err = data.HTTPRequest.TLSConfig(ctx)
	if err != nil {
		return nil, err
	}

	result.req, err = data.HTTPRequest.RequestOptions()
	if err != nil {
		return nil, err
	}

	celVar, err := data.ContentType.CelVariable(CelVariableBody)
	if err != nil {
		return nil, err
	}

	fail := fmt.Errorf("expectation %q not met for %q", data.Expect, result.addr)
	mapType := cel.MapType(cel.StringType, cel.StringType)
	prg, err := data.Expect.CelProgram(
		cel.Variable(CelVariableCode, cel.IntType),
		cel.Variable(CelVariableHeader, mapType),
		celVar,
	)
	if err != nil {
		return nil, err
	}

	result.eval = probe.CelProgramEvaluator(prg, fail)
	result.sess = data.CGI.SessionHandler()

	return result, nil
}

func (p *prober) Probe(ctx context.Context, logger *slog.Logger) error {
	xf := func() (net.Conn, error) {
		return p.connect(ctx, logger)
	}
	cf := gofast.SimpleClientFactory(gofast.ConnFactory(xf))

	req, err := http.NewRequest(ctx, p.req...)
	if err != nil {
		return err
	}

	if req.Body != nil {
		defer req.Body.Close()
	}

	c, err := cf()
	if err != nil {
		return err
	}
	defer c.Close()
	logger.Debug("connection established", "addr", log.StringerValue(p.addr))

	resp, err := p.sess(c, gofast.NewRequest(req))
	if err != nil {
		return err
	}
	defer resp.Close()
	logger.Debug("response received", "method", req.Method, "url", log.StringerValue(req.URL))

	w := newResponseWriter()
	e := new(bytes.Buffer)
	if err := resp.WriteTo(w, e); err != nil {
		return err
	} else if e.Len() > 0 {
		return fmt.Errorf("response error: %s", e.String())
	}
	logger.Debug("response buffered", "code", w.StatusCode(), "len", w.ContentLength())

	body, err := p.ct.ParseReader(w.Body())
	if err != nil {
		return err
	}

	hdrs := probe.FlattenHTTPHeaders(w.Header())
	input := map[string]any{
		CelVariableBody:   body,
		CelVariableHeader: hdrs,
		CelVariableCode:   w.StatusCode(),
	}
	logger.Debug("fcgi probe complete", "url", log.StringerValue(req.URL), "headers", len(hdrs), "code", w.StatusCode())

	return p.eval(ctx, logger, input)
}

func (p *prober) connect(ctx context.Context, logger *slog.Logger) (net.Conn, error) {
	dialer := &net.Dialer{}
	if dl, ok := ctx.Deadline(); ok {
		dialer.Deadline = dl
	}

	if p.tls == nil {
		logger.Debug("using plain FCGI connection dialup")
		return dialer.DialContext(ctx, p.addr.Network(), p.addr.String())
	}

	tlsDialer := &tls.Dialer{
		NetDialer: dialer,
		Config:    p.tls,
	}

	logger.Debug("using TLS FCGI connection dialup")
	return tlsDialer.DialContext(ctx, p.addr.Network(), p.addr.String())
}
