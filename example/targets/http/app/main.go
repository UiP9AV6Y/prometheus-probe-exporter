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

type handler struct {
	logger *slog.Logger
}

func (h *handler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("received unsupported request", "path", r.URL.Path)
	h.resp(w, "NOT_FOUND", http.StatusNotFound)
}

func (h *handler) Redirect(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("received redirect request", "path", r.URL.Path)
	http.Redirect(w, r, "/health", http.StatusMovedPermanently)
}

func (h *handler) Health(w http.ResponseWriter, r *http.Request) {
	_, min, _ := time.Now().Clock()
	if min%2 == 0 {
		h.logger.Info("received health request", "status", "OK")
		h.resp(w, "OK", http.StatusOK)
	} else {
		h.logger.Info("received health request", "status", "FAIL")
		h.resp(w, "FAIL", http.StatusInternalServerError)
	}
}

func (h *handler) Echo(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("X-Echo-HTTP-Method", r.Method)

	if ct := r.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}

	for k, vs := range r.Header {
		for _, v := range vs {
			w.Header().Add("X-Echo-"+k, v)
		}
	}

	io.Copy(w, r.Body)
}

func (h *handler) resp(w http.ResponseWriter, status string, code int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"status":%q}\n`, status)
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
	handler := &handler{
		logger: logger,
	}
	srv := &http.Server{
		Addr:    c.Addr,
		Handler: router,
	}

	router.HandleFunc("/", handler.NotFound)
	router.HandleFunc("/echo", handler.Echo)
	router.HandleFunc("/health", handler.Health)
	router.HandleFunc("/-/healthy", handler.Redirect)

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
