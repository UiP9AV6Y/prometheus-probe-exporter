package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	stdhttp "net/http"
	"net/url"
	"strings"

	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/version"
)

var (
	DefaultURL       = "http://localhost"
	DefaultUserAgent = fmt.Sprintf("Probe-Exporter/%s", version.Version())
)

var validMethods = map[string]struct{}{
	stdhttp.MethodGet:     struct{}{},
	stdhttp.MethodHead:    struct{}{},
	stdhttp.MethodPost:    struct{}{},
	stdhttp.MethodPut:     struct{}{},
	stdhttp.MethodPatch:   struct{}{},
	stdhttp.MethodDelete:  struct{}{},
	stdhttp.MethodConnect: struct{}{},
	stdhttp.MethodOptions: struct{}{},
	stdhttp.MethodTrace:   struct{}{},
}

type RequestOption func(*stdhttp.Request) error

func WithMethod(m string) RequestOption {
	return func(req *stdhttp.Request) error {
		if m == "" {
			m = stdhttp.MethodGet
		} else {
			m = strings.ToUpper(m)
		}

		if _, ok := validMethods[m]; !ok {
			return fmt.Errorf("invalid HTTP method %q", m)
		}

		req.Method = m

		return nil
	}
}

func WithURL(u *url.URL) RequestOption {
	return func(req *stdhttp.Request) error {
		req.URL = u
		req.Host = u.Host
		req.Header.Set(HeaderHost, u.Host)

		return nil
	}
}

func WithHeaders(h map[string][]config.SecretReader) RequestOption {
	return RequestHeaderOption(WithHTTPHeaders(h))
}

func WithBasicAuth(u, p config.SecretReader) RequestOption {
	return RequestHeaderOption(WithBasicAuthHeader(u, p))
}

func WithAuthorization(scheme string, c config.SecretReader) RequestOption {
	return RequestHeaderOption(WithAuthorizationHeader(scheme, c))
}

func WithBody(b config.SecretReader) RequestOption {
	return func(req *stdhttp.Request) (err error) {
		var body string
		if b != nil {
			body, err = b.Fetch(req.Context())
			if err != nil {
				return
			}
		}

		if body != "" {
			v := strings.NewReader(body)
			req.Body = io.NopCloser(v)
			req.GetBody = func() (io.ReadCloser, error) {
				r := strings.NewReader(body)
				return io.NopCloser(r), nil
			}
			req.ContentLength = int64(v.Len())
		} else {
			req.Body = stdhttp.NoBody
			req.GetBody = func() (io.ReadCloser, error) {
				return stdhttp.NoBody, nil
			}
			req.ContentLength = 0
		}

		return
	}
}

func IsValidMethod(m string) (ok bool) {
	_, ok = validMethods[m]

	return
}

func NewRequest(ctx context.Context, opts ...RequestOption) (*stdhttp.Request, error) {
	req, err := stdhttp.NewRequestWithContext(ctx, http.MethodGet, DefaultURL, nil)
	if err != nil {
		return nil, err
	}

	for _, o := range opts {
		if err := o(req); err != nil {
			return nil, err
		}
	}

	if req.UserAgent() == "" {
		req.Header.Set(HeaderUserAgent, DefaultUserAgent)
	}

	return req, nil
}
