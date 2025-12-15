package http_test

import (
	"context"
	"log/slog"
	stdhttp "net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/http"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probertest"
)

func TestProber(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	endpoint := probertest.NewHTTPHandler("http", logger)
	ts := httptest.NewServer(endpoint.Handler())
	defer ts.Close()

	baseURL, err := url.Parse(ts.URL + "/http")
	assert.NilError(t, err)

	tests := map[string]struct {
		haveConfig *http.Config

		wantError string
	}{
		"code": {
			haveConfig: &http.Config{
				Expect: probe.Expect("code == 401"),
				HTTPRequest: probe.NewHTTPRequest(
					stdhttp.MethodGet,
					baseURL.JoinPath("code", "401"),
					probe.Variable{},
				),
			},
		},
		"JSON body": {
			haveConfig: &http.Config{
				ContentType: probe.ContentTypeJSONMap,
				Expect:      probe.Expect(`body.status == "OK"`),
				HTTPRequest: probe.NewHTTPRequest(
					stdhttp.MethodGet,
					baseURL.JoinPath("body", "OK"),
					probe.Variable{},
				),
			},
		},
		"headers": {
			haveConfig: &http.Config{
				Expect: probe.Expect(`header["X-Health-Status"] == "OK"`),
				HTTPRequest: probe.NewHTTPRequest(
					stdhttp.MethodGet,
					baseURL.JoinPath("header", "OK"),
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
