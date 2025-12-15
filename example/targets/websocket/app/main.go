//go:build examples
// +build examples

package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/websocket"
)

type config struct {
	Addr string
}

func (c *config) Validate() error {
	if _, _, err := net.SplitHostPort(c.Addr); err != nil {
		return err
	}

	return nil
}

type rpcRequest struct {
	ID     int    `json:"id"`
	Method string `json:"method,omitempty"`
}

type rpcError struct {
	Code    int    `json:"id"`
	Message string `json:"message,omitempty"`
}

type rpcResponse struct {
	ID     int      `json:"id"`
	Result any      `json:"result,omitempty"`
	Error  rpcError `json:"error,omitempty"`
}

type handler struct {
	logger  *slog.Logger
	upgrade *websocket.Upgrader
}

func (h *handler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("received unsupported request", "addr", r.RemoteAddr, "path", r.URL.Path)
	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}

func (h *handler) RPC(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrade.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("request upgrade failed", "addr", r.RemoteAddr, "err", err)
		http.Error(w, "request upgrade failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	origPing := conn.PingHandler()
	conn.SetPingHandler(func(data string) error {
		h.logger.Info("sending PING", "addr", r.RemoteAddr, "data", data)
		return origPing(data)
	})

	origPong := conn.PongHandler()
	conn.SetPongHandler(func(data string) error {
		h.logger.Info("receiving PONG", "addr", r.RemoteAddr, "data", data)
		return origPong(data)
	})

	if err := h.loop(conn); err == nil || websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
		h.logger.Info("client disconnected", "addr", r.RemoteAddr)
	} else {
		h.logger.Warn("unexpected close error", "addr", r.RemoteAddr, "err", err)
	}
}

func (h *handler) loop(c *websocket.Conn) error {
	for {
		var req rpcRequest
		err := c.ReadJSON(&req)
		if err != nil {
			return err
		}

		resp, err := h.dispatch(&req)
		if err != nil {
			return err
		}

		err = c.WriteJSON(resp)
		if err != nil {
			return err
		}
	}

	return nil
}

func (h *handler) dispatch(req *rpcRequest) (*rpcResponse, error) {
	resp := &rpcResponse{
		ID: req.ID,
	}
	hour, min, sec := time.Now().Clock()

	switch req.Method {
	case "time":
		h.logger.Info("received time request", "h", hour, "m", min, "s", sec)
		resp.Result = map[string]int{
			"h": hour,
			"m": min,
			"s": sec,
		}
	case "health":
		if min%2 == 0 {
			h.logger.Info("received health request", "status", "OK")
			resp.Result = map[string]string{
				"status": "OK",
			}
		} else {
			h.logger.Info("received health request", "status", "FAIL")
			resp.Result = map[string]string{
				"status": "FAIL",
			}
		}
	default:
		h.logger.Info("received unsupported method", "method", "req.Method")
		resp.Error = rpcError{
			Code:    http.StatusMethodNotAllowed,
			Message: fmt.Sprintf("no such method %q", req.Method),
		}
	}

	return resp, nil
}

func main() {
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}

func run(argv []string, o, e io.Writer) int {
	logger := slog.Default()
	c, err := parseConfig(argv, o, e)
	if err != nil {
		logger.Error("failed to parse config", "err", err)
		return 1
	} else if c == nil {
		return 0
	}

	router := http.NewServeMux()
	upgrade := &websocket.Upgrader{}
	handler := &handler{
		logger:  logger,
		upgrade: upgrade,
	}
	srv := &http.Server{
		Addr:    c.Addr,
		Handler: router,
	}

	router.HandleFunc("/", handler.NotFound)
	router.HandleFunc("/ws-rpc", handler.RPC)

	logger.Info("starting server", "addr", c.Addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("web server failed", "err", err)

		return 1
	}

	return 0
}

func parseConfig(argv []string, o, e io.Writer) (*config, error) {
	result := &config{}
	name := filepath.Base(argv[0])
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	h := fs.Bool("help", false, "show this message")

	fs.SetOutput(e)
	fs.StringVar(&result.Addr, "web.listen-address", ":8080", "server bind address")

	if err := fs.Parse(argv[1:]); err != nil {
		return nil, err
	}

	if *h {
		fs.SetOutput(o)
		fmt.Fprintf(fs.Output(), "Usage of %s:\n", fs.Name())
		fs.PrintDefaults()

		return nil, nil
	}

	return result, result.Validate()
}
