package fcgi_test

import (
	"context"
	"log/slog"
	"net/http"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/fcgi"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probertest"
)

func TestProber(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	endpoint := probertest.NewHTTPHandler("index.php", logger)
	server, err := newServer(endpoint.Handler())
	assert.NilError(t, err)
	defer server.Close()

	tests := map[string]struct {
		haveConfig *fcgi.Config

		wantError string
	}{
		"code": {
			haveConfig: &fcgi.Config{
				Expect: probe.Expect("code == 401"),
				HTTPRequest: probe.NewHTTPRequest(
					http.MethodGet,
					server.URL.JoinPath("code", "401"),
					probe.Variable{},
				),
			},
		},
		"JSON body": {
			haveConfig: &fcgi.Config{
				ContentType: probe.ContentTypeJSONMap,
				Expect:      probe.Expect(`body.status == "OK"`),
				HTTPRequest: probe.NewHTTPRequest(
					http.MethodGet,
					server.URL.JoinPath("body", "OK"),
					probe.Variable{},
				),
			},
		},
		"headers": {
			haveConfig: &fcgi.Config{
				Expect: probe.Expect(`header["X-Health-Status"] == "OK"`),
				HTTPRequest: probe.NewHTTPRequest(
					http.MethodGet,
					server.URL.JoinPath("header", "OK"),
					probe.Variable{},
				),
			},
		},
	}

	for name, test := range tests {
		run := func(t *testing.T) {
			subject, err := test.haveConfig.Prober(context.Background())
			assert.NilError(t, err)

			err = subject.Probe(context.Background(), logger)
			if test.wantError != "" {
				assert.ErrorContains(t, err, test.wantError)
			} else {
				assert.NilError(t, err)
			}
		}

		t.Run(name, run)
	}
}
