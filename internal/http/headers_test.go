package http_test

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"slices"
	"testing"

	"github.com/prometheus/common/config"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
)

func TestNewHeaders(t *testing.T) {
	tests := map[string]struct {
		wantErr     bool
		wantHeader  stdhttp.Header
		haveOptions []http.HeaderOption
	}{
		"empty": {
			wantHeader: stdhttp.Header{
				"User-Agent": []string{http.DefaultUserAgent},
			},
		},
		"empty input": {
			wantHeader: stdhttp.Header{
				"User-Agent": []string{http.DefaultUserAgent},
			},
			haveOptions: []http.HeaderOption{
				http.WithHTTPHeaders(
					map[string][]config.SecretReader{
						"Empty-Input": []config.SecretReader{},
					},
				),
			},
		},
		"empty fetch": {
			wantHeader: stdhttp.Header{
				"User-Agent":  []string{http.DefaultUserAgent},
				"Empty-Fetch": []string{""},
			},
			haveOptions: []http.HeaderOption{
				http.WithHTTPHeaders(
					map[string][]config.SecretReader{
						"Empty-Fetch": []config.SecretReader{
							config.NewInlineSecret(""),
						},
					},
				),
			},
		},
		"multiple values": {
			wantHeader: stdhttp.Header{
				"User-Agent":      []string{http.DefaultUserAgent},
				"Multiple-Keys":   []string{"1", "2"},
				"Multiple-Values": []string{"3", "4"},
			},
			haveOptions: []http.HeaderOption{
				http.WithHTTPHeaders(
					map[string][]config.SecretReader{
						"Multiple-Keys": []config.SecretReader{
							config.NewInlineSecret("1"),
							config.NewInlineSecret("2"),
						},
						"Multiple-Values": []config.SecretReader{
							config.NewInlineSecret("3"),
							config.NewInlineSecret("4"),
						},
					},
				),
			},
		},
		"empty basic auth": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Basic Og=="},
			},
			haveOptions: []http.HeaderOption{
				http.WithBasicAuthHeader(
					config.NewInlineSecret(""),
					config.NewInlineSecret(""),
				),
			},
		},
		"empty basic username": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Basic OnBhc3N3b3Jk"},
			},
			haveOptions: []http.HeaderOption{
				http.WithBasicAuthHeader(
					config.NewInlineSecret(""),
					config.NewInlineSecret("password"),
				),
			},
		},
		"empty basic password": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Basic dXNlcm5hbWU6"},
			},
			haveOptions: []http.HeaderOption{
				http.WithBasicAuthHeader(
					config.NewInlineSecret("username"),
					config.NewInlineSecret(""),
				),
			},
		},
		"basic auth": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Basic dXNlcm5hbWU6cGFzc3dvcmQ="},
			},
			haveOptions: []http.HeaderOption{
				http.WithBasicAuthHeader(
					config.NewInlineSecret("username"),
					config.NewInlineSecret("password"),
				),
			},
		},
		"empty authorization": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Bearer "},
			},
			haveOptions: []http.HeaderOption{
				http.WithAuthorizationHeader(
					"",
					config.NewInlineSecret(""),
				),
			},
		},
		"empty bearer authorization": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Bearer "},
			},
			haveOptions: []http.HeaderOption{
				http.WithAuthorizationHeader(
					"Bearer",
					config.NewInlineSecret(""),
				),
			},
		},
		"authorization": {
			wantHeader: stdhttp.Header{
				"User-Agent":    []string{http.DefaultUserAgent},
				"Authorization": []string{"Bearer FOOBAR"},
			},
			haveOptions: []http.HeaderOption{
				http.WithAuthorizationHeader(
					"Bearer",
					config.NewInlineSecret("FOOBAR"),
				),
			},
		},
	}

	for name, test := range tests {
		run := func(t *testing.T) {
			got, err := http.NewHeaders(context.Background(), test.haveOptions...)
			if test.wantErr {
				assert.Assert(t, err != nil)
			} else {
				assert.NilError(t, err)
				assert.Assert(t, equalHeaders(got, test.wantHeader))
			}
		}

		t.Run(name, run)
	}
}

func equalHeaders(actual, expected stdhttp.Header) cmp.Comparison {
	return func() cmp.Result {
		if a, e := len(actual), len(expected); a != e {
			msg := fmt.Sprintf("expected headers (length %d) to have length %d", a, e)
			return cmp.ResultFailure(msg)
		}

		for k, want := range expected {
			got, ok := actual[k]
			if !ok {
				msg := fmt.Sprintf("expected headers to contain %q", k)
				return cmp.ResultFailure(msg)
			}

			if a, e := len(got), len(want); a != e {
				msg := fmt.Sprintf("expected header %q (length %d) to have length %d", k, a, e)
				return cmp.ResultFailure(msg)
			}

			for _, v := range want {
				if !slices.Contains(got, v) {
					msg := fmt.Sprintf("expected header %q to contain %q", k, v)
					return cmp.ResultFailure(msg)
				}
			}
		}

		return cmp.ResultSuccess
	}
}
