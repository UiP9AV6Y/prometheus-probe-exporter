package websocket

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	stdhttp "net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/log"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

type prober struct {
	tls   *tls.Config
	url   string
	hdrs  []http.HeaderOption
	proxy func(*stdhttp.Request) (*url.URL, error)
}

func (c *Config) Prober(ctx context.Context) (probe.Prober, error) {
	data := c.Clone()
	var err error
	result := &prober{
		proxy: c.Proxy.Proxy(),
	}

	url := *(data.HTTPRequest.URL.URL)
	if data.HTTPRequest.TLS != nil {
		url.Scheme = "wss"
	} else {
		url.Scheme = "ws"
	}
	result.url = url.String()

	result.tls, err = data.HTTPRequest.TLSConfig(ctx)
	if err != nil {
		return nil, err
	}

	result.hdrs, err = data.HTTPRequest.HeaderOptions()
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (p *prober) Probe(ctx context.Context, logger *slog.Logger) error {
	conn, err := p.connect(ctx, logger)
	if err != nil {
		return err
	}
	defer conn.Close()
	logger.Debug("connection succeeded", "local", log.StringerValue(conn.LocalAddr()), "remote", log.StringerValue(conn.RemoteAddr()))

	return p.exchange(ctx, conn, logger)
}

func (p *prober) exchange(ctx context.Context, conn *websocket.Conn, logger *slog.Logger) error {
	deadline := time.Now().Add(5 * time.Second)
	if dl, ok := ctx.Deadline(); ok {
		deadline = dl
	}

	healthChan := make(chan struct{})
	healthFunc := func(data string) error {
		logger.Debug("received websocket PONG", "data", data)
		healthChan <- struct{}{}
		return nil
	}
	keepAlive := func() {
		for {
			mt, p, err := conn.ReadMessage()
			logger.Debug("message received", "type", mt, "data", len(p))
			if err != nil {
				// we do not log anything here as this code will always be reached
				// once we shut down as reading message from a closed connection will fail.
				// this ensures this go routine does not leak as it cleans up after it self.
				return
			}
		}
	}

	conn.SetPongHandler(healthFunc)
	go keepAlive()

	err := conn.WriteControl(websocket.PingMessage, []byte{}, deadline)
	if err != nil {
		return err
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-healthChan:
		data := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
		if err := conn.WriteControl(websocket.CloseMessage, data, deadline); err != nil {
			return err
		}
	}

	return nil
}

func (p *prober) connect(ctx context.Context, logger *slog.Logger) (*websocket.Conn, error) {
	ws := &websocket.Dialer{
		Proxy: p.proxy,
	}

	dialer := &net.Dialer{}
	if dl, ok := ctx.Deadline(); ok {
		dialer.Deadline = dl
	}

	if p.tls == nil {
		logger.Debug("using plain WS connection dialup")
		ws.NetDialContext = dialer.DialContext
	} else {
		logger.Debug("using secure WSS connection dialup")

		ws.TLSClientConfig = p.tls
		ws.NetDialContext = dialer.DialContext
	}

	hdr, err := http.NewHeaders(ctx, p.hdrs...)
	if err != nil {
		return nil, err
	}

	conn, resp, err := ws.DialContext(ctx, p.url, hdr)
	if err != nil {
		return nil, err
	} else if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("bad response status code %d", resp.StatusCode)
	}

	return conn, nil
}
