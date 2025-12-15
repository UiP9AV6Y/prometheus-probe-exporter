package http_test

import (
	"context"
	stdhttp "net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"

	"github.com/prometheus/common/config"
	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
)

func TestNewRequest(t *testing.T) {
	tests := map[string]struct {
		wantErr     bool
		wantRequest []string
		haveOptions []http.RequestOption
	}{
		"empty": {
			wantRequest: []string{
				"GET / HTTP/1.1",
				"Host: localhost",
				"User-Agent: " + http.DefaultUserAgent,
				"Accept-Encoding: gzip",
				"",
				"",
			},
		},
		"POST body": {
			wantRequest: []string{
				"POST / HTTP/1.1",
				"Host: localhost",
				"User-Agent: " + http.DefaultUserAgent,
				"Content-Length: 2",
				"Accept-Encoding: gzip",
				"",
				"{}",
			},
			haveOptions: []http.RequestOption{
				http.WithMethod(stdhttp.MethodPost),
				http.WithBody(config.NewInlineSecret("{}")),
			},
		},
		"POST nobody": {
			wantRequest: []string{
				"POST / HTTP/1.1",
				"Host: localhost",
				"User-Agent: " + http.DefaultUserAgent,
				"Content-Length: 0",
				"Accept-Encoding: gzip",
				"",
				"",
			},
			haveOptions: []http.RequestOption{
				http.WithMethod(stdhttp.MethodPost),
				http.WithBody(config.NewInlineSecret("")),
			},
		},
		"URL": {
			wantRequest: []string{
				"GET /test HTTP/1.1",
				"Host: 127.0.0.1:8080",
				"User-Agent: " + http.DefaultUserAgent,
				"Accept-Encoding: gzip",
				"",
				"",
			},
			haveOptions: []http.RequestOption{
				http.WithURL(&url.URL{
					Scheme:  "http",
					Host:    "127.0.0.1:8080",
					Path:    "/test",
					RawPath: "/test",
				}),
			},
		},
	}

	for name, test := range tests {
		run := func(t *testing.T) {
			got, err := http.NewRequest(context.Background(), test.haveOptions...)
			if test.wantErr {
				assert.Assert(t, err != nil)
			} else {
				assert.NilError(t, err)

				wantBody := strings.Join(test.wantRequest, "\r\n")
				gotBody, err := httputil.DumpRequestOut(got, true)
				assert.NilError(t, err)

				assert.Equal(t, string(gotBody), wantBody)
			}
		}

		t.Run(name, run)
	}
}
