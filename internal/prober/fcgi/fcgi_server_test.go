package fcgi_test

import (
	"net"
	"net/http"
	"net/http/fcgi"
	"net/url"
)

func newLocalListener() (l net.Listener, err error) {
	l, err = net.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		return
	}

	l, err = net.Listen("tcp6", "[::1]:0")

	return
}

type server struct {
	URL *url.URL

	l net.Listener
}

func newServer(h http.Handler) (*server, error) {
	l, err := newLocalListener()
	if err != nil {
		return nil, err
	}

	u, err := url.Parse("http://" + l.Addr().String() + "/")
	if err != nil {
		return nil, err
	}

	result := &server{
		URL: u,
		l:   l,
	}

	go result.Serve(h)

	return result, nil
}

func (s *server) Serve(h http.Handler) error {
	return fcgi.Serve(s.l, h)
}

func (s *server) Close() error {
	return s.l.Close()
}
