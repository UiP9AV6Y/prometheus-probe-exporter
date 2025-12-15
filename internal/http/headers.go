package http

import (
	"context"
	"encoding/base64"
	"fmt"
	stdhttp "net/http"
	"net/textproto"

	"github.com/prometheus/common/config"
)

var (
	HeaderHost          = textproto.CanonicalMIMEHeaderKey("Host")
	HeaderOrigin        = textproto.CanonicalMIMEHeaderKey("Origin")
	HeaderUserAgent     = textproto.CanonicalMIMEHeaderKey("User-Agent")
	HeaderAuthorization = textproto.CanonicalMIMEHeaderKey("Authorization")

	AuthSchemeBasic  = "Basic"
	AuthSchemeBearer = "Bearer"
)

type HeaderOption func(context.Context, stdhttp.Header) error

func RequestHeaderOption(o HeaderOption) RequestOption {
	return func(req *stdhttp.Request) error {
		return o(req.Context(), req.Header)
	}
}

func WithHTTPHeaders(h map[string][]config.SecretReader) HeaderOption {
	return func(ctx context.Context, t stdhttp.Header) error {
		if len(h) == 0 {
			return nil
		}

		for k, secrets := range h {
			for _, s := range secrets {
				if s == nil {
					continue
				}

				if v, err := s.Fetch(ctx); err != nil {
					return err
				} else {
					t.Add(k, v)
				}
			}
		}

		return nil
	}
}

func WithBasicAuthHeader(u, p config.SecretReader) HeaderOption {
	return func(ctx context.Context, h stdhttp.Header) (err error) {
		var username string
		if u != nil {
			username, err = u.Fetch(ctx)
			if err != nil {
				return fmt.Errorf("unable to read basic auth username: %w", err)
			}
		}

		var password string
		if p != nil {
			password, err = p.Fetch(ctx)
			if err != nil {
				return fmt.Errorf("unable to read basic auth password: %w", err)
			}
		}

		credentials := basicAuth(username, password)
		h.Set(HeaderAuthorization, AuthSchemeBasic+" "+credentials)

		return
	}
}

func WithAuthorizationHeader(scheme string, c config.SecretReader) HeaderOption {
	if scheme == "" {
		scheme = AuthSchemeBearer
	}

	return func(ctx context.Context, h stdhttp.Header) (err error) {
		var credentials string
		if c != nil {
			credentials, err = c.Fetch(ctx)
			if err != nil {
				return fmt.Errorf("unable to read authorization credentials: %w", err)
			}
		}

		h.Set(HeaderAuthorization, scheme+" "+credentials)

		return
	}
}

func NewHeaders(ctx context.Context, opts ...HeaderOption) (stdhttp.Header, error) {
	h := make(stdhttp.Header)

	for _, o := range opts {
		if err := o(ctx, h); err != nil {
			return nil, err
		}
	}

	if h.Get(HeaderUserAgent) == "" {
		h.Set(HeaderUserAgent, DefaultUserAgent)
	}

	return h, nil
}

// src/net/http/client.go
func basicAuth(username, password string) string {
	auth := username + ":" + password
	return base64.StdEncoding.EncodeToString([]byte(auth))
}
