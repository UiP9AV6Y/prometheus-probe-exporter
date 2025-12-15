package http

import (
	"context"
	"fmt"
	"log/slog"
	stdhttp "net/http"

	"github.com/google/cel-go/cel"
	"github.com/prometheus/common/config"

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
	client *stdhttp.Client
	ct     probe.ContentType
	req    []http.RequestOption
	eval   probe.CelInputEvaluator
}

func (c *Config) Prober(ctx context.Context) (probe.Prober, error) {
	data := c.Clone()
	var err error
	result := &prober{
		ct: data.ContentType,
	}

	celVar, err := data.ContentType.CelVariable(CelVariableBody)
	if err != nil {
		return nil, err
	}

	fail := fmt.Errorf("expectation %q not met for %q", data.Expect, data.HTTPRequest.URL.URL)
	mapType := cel.MapType(cel.StringType, cel.StringType)
	prg, err := data.Expect.CelProgram(
		cel.Variable(CelVariableCode, cel.IntType),
		cel.Variable(CelVariableHeader, mapType),
		celVar,
	)
	if err != nil {
		return nil, err
	}

	result.req, err = data.HTTPRequest.RequestOptions()
	if err != nil {
		return nil, err
	}

	result.client = &stdhttp.Client{
		Timeout: data.Schedule.RunTimeout,
	}

	// temporary DTO as the `config` package does not expose the default transport factory.
	// we only set fields not already covered by http.RequestOption
	clientCfg := config.HTTPClientConfig{
		FollowRedirects: data.FollowRedirects > 0,
		ProxyConfig:     data.Proxy,
	}
	if data.HTTPRequest.TLS != nil {
		clientCfg.TLSConfig = *data.HTTPRequest.TLS
	}

	result.client.Transport, err = config.NewRoundTripperFromConfigWithContext(ctx, clientCfg,
		"http-probe",
		config.WithKeepAlivesDisabled(),
	)
	if err != nil {
		return nil, err
	}

	if data.FollowRedirects > 0 {
		result.client.CheckRedirect = http.RedirectLimited(data.FollowRedirects)
	} else if data.FollowRedirects < 0 {
		result.client.CheckRedirect = http.RedirectDisabled
	}

	result.eval = probe.CelProgramEvaluator(prg, fail)

	return result, nil
}

func (p *prober) Probe(ctx context.Context, logger *slog.Logger) error {
	req, err := http.NewRequest(ctx, p.req...)
	if err != nil {
		return err
	}

	if req.Body != nil {
		defer req.Body.Close()
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	logger.Debug("response received", "method", req.Method, "url", log.StringerValue(req.URL))

	body, err := p.ct.ParseReader(resp.Body)
	if err != nil {
		return err
	}

	hdrs := probe.FlattenHTTPHeaders(resp.Header)
	input := map[string]any{
		CelVariableBody:   body,
		CelVariableHeader: hdrs,
		CelVariableCode:   resp.StatusCode,
	}
	logger.Debug("http probe complete", "url", log.StringerValue(req.URL), "headers", len(hdrs), "code", resp.StatusCode)

	return p.eval(ctx, logger, input)
}
