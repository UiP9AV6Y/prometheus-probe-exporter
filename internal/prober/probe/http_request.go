package probe

import (
	"context"
	"crypto/tls"
	"errors"
	stdnet "net"
	stdhttp "net/http"
	"net/url"
	"strconv"
	"strings"

	config_secrets "github.com/UiP9AV6Y/go-config-secrets"
	"github.com/prometheus/common/config"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/net"
)

const (
	DefaultHTTPSchema = "http"
	DefaultHTTPPath   = "/"
)

var (
	ErrHTTPTLSRequired = errors.New("TLS config is required for secure URL scheme")
)

type HTTPRequest struct {
	URL config.URL        `yaml:"url,omitempty"`
	TLS *config.TLSConfig `yaml:"tls,omitempty"`

	Method  string         `yaml:"method,omitempty"`
	Headers config.Headers `yaml:"headers,omitempty"`
	Body    Variable       `yaml:"body,omitempty"`

	Authorization *config.Authorization `yaml:"authorization,omitempty"`
	BasicAuth     *config.BasicAuth     `yaml:"basic_auth,omitempty"`
}

func NewHTTPRequest(method string, target *url.URL, body Variable) HTTPRequest {
	t := *target
	u := config.URL{
		URL: &t,
	}
	result := HTTPRequest{
		Method: method,
		URL:    u,
		Body:   body,
	}

	return result
}

func FlattenHTTPHeaders(h map[string][]string) map[string]string {
	result := make(map[string]string, len(h))
	for k, v := range h {
		if len(v) == 0 || v[0] == "" {
			continue
		}

		result[k] = v[0]
	}

	return result
}

func (u *HTTPRequest) SetDirectory(dir string) {
	if u == nil {
		return
	}

	if u.TLS != nil {
		u.TLS.SetDirectory(dir)
	}

	u.Body.SetDirectory(dir)
}

func (u *HTTPRequest) Validate() error {
	if u == nil {
		return nil
	}

	if u.URL.URL != nil {
		if u.URL.URL.Scheme == "https" {
			if u.TLS == nil {
				return ErrHTTPTLSRequired
			}
		} else if u.URL.URL.Scheme != "http" {
			return errors.New("unsupported HTTP URL scheme: " + u.URL.URL.Scheme)
		}
	}

	return nil
}

func (u *HTTPRequest) Clone() *HTTPRequest {
	var result *HTTPRequest
	if u != nil {
		result = &(*u)
	}

	if result.URL.URL == nil {
		result.URL.URL = &url.URL{
			Host: DefaultNetworkHostPort,
			Path: DefaultHTTPPath,
		}

		if result.TLS != nil {
			result.URL.URL.Scheme = "https"
		} else {
			result.URL.URL.Scheme = "http"
		}
	}

	return result
}

func (u *HTTPRequest) Scheme() string {
	if u == nil {
		return DefaultHTTPSchema
	} else if u.URL.URL == nil {
		if u.TLS == nil {
			return "http"
		}

		return "https"
	} else if u.URL.URL.Scheme == "" {
		return DefaultHTTPSchema
	}

	return u.URL.URL.Scheme
}

func (u *HTTPRequest) Path() string {
	if u == nil || u.URL.URL == nil || u.URL.URL.Path == "" {
		return DefaultHTTPPath
	}

	return u.URL.URL.Path
}

func (u *HTTPRequest) HostPort() string {
	if u == nil || u.URL.URL == nil || u.URL.URL.Host == "" {
		return DefaultNetworkHostPort
	}

	return u.URL.URL.Host
}

func (u *HTTPRequest) Addr() (stdnet.Addr, error) {
	var zone string
	host := DefaultNetworkHost
	port := DefaultNetworkPort
	if h, p, err := stdnet.SplitHostPort(u.HostPort()); err != nil {
		return nil, err
	} else {
		if hv, zv, err := net.SplitHostZone(h); err != nil {
			return nil, err
		} else {
			host = hv
			zone = zv
		}

		if pv, err := strconv.ParseInt(p, 10, 64); err != nil {
			return nil, err
		} else {
			port = int(pv)
		}
	}

	return net.NewTCPAddr(host, zone, port), nil
}

func (u *HTTPRequest) TLSConfig(ctx context.Context) (*tls.Config, error) {
	if u == nil || u.TLS == nil {
		return nil, nil
	}

	return config.NewTLSConfigWithContext(ctx, u.TLS)
}

func (u *HTTPRequest) HTTPMethod() string {
	if u == nil {
		return stdhttp.MethodGet
	} else if u.Method != "" {
		return strings.ToUpper(u.Method)
	} else if !u.Body.IsZero() {
		return stdhttp.MethodPost
	}

	return stdhttp.MethodGet
}

func (u *HTTPRequest) HeaderOptions() ([]http.HeaderOption, error) {
	if u == nil {
		return []http.HeaderOption{}, nil
	}

	result := make([]http.HeaderOption, 0, 3)

	if u.Headers.Headers != nil {
		h := http.HeaderSecretReaders(u.Headers.Headers, config_secrets.Default())
		result = append(result, http.WithHTTPHeaders(h))
	}

	if u.BasicAuth != nil {
		u, p := http.BasicAuthSecretReader(u.BasicAuth, config_secrets.Default())
		result = append(result, http.WithBasicAuthHeader(u, p))
	}

	if u.Authorization != nil {
		c := http.AuthorizationSecretReader(u.Authorization, config_secrets.Default())
		result = append(result, http.WithAuthorizationHeader(u.Authorization.Type, c))
	}

	return result, nil
}

func (u *HTTPRequest) RequestOptions() ([]http.RequestOption, error) {
	if u == nil {
		return []http.RequestOption{}, nil
	}

	result := make([]http.RequestOption, 0, 7)
	result = append(result, http.WithMethod(u.HTTPMethod()))
	result = append(result, http.WithURL(u.URL.URL))
	result = append(result, http.WithBody(u.Body.SecretReader()))

	if len(u.Headers.Headers) > 0 {
		h := http.HeaderSecretReaders(u.Headers.Headers, config_secrets.Default())
		result = append(result, http.WithHeaders(h))
	}

	if u.BasicAuth != nil {
		u, p := http.BasicAuthSecretReader(u.BasicAuth, config_secrets.Default())
		result = append(result, http.WithBasicAuth(u, p))
	}

	if u.Authorization != nil {
		c := http.AuthorizationSecretReader(u.Authorization, config_secrets.Default())
		result = append(result, http.WithAuthorization(u.Authorization.Type, c))
	}

	return result, nil
}
