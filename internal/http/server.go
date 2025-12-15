package http

import (
	"log/slog"
	stdhttp "net/http"
)

type ServerOption func(*stdhttp.Server) error

func WithLogger(l *slog.Logger) ServerOption {
	logProxy := slog.NewLogLogger(l.Handler(), slog.LevelWarn)

	return func(srv *stdhttp.Server) error {
		srv.ErrorLog = logProxy

		return nil
	}
}

func WithRoute(p string, h stdhttp.Handler) ServerOption {
	return func(srv *stdhttp.Server) error {
		if mux, ok := srv.Handler.(*stdhttp.ServeMux); ok {
			mux.Handle(p, h)
		}

		return nil
	}
}

func NewServer(opts ...ServerOption) (*stdhttp.Server, error) {
	router := stdhttp.NewServeMux()
	srv := &stdhttp.Server{
		Handler: router,
	}

	for _, o := range opts {
		if err := o(srv); err != nil {
			return nil, err
		}
	}

	return srv, nil
}
