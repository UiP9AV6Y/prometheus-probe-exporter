package health

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
)

const (
	StatusSuccess = "OK"
	StatusFailure = "FAIL"
)

type Handler struct {
	logger *slog.Logger
	ready  atomic.Bool
}

func NewHandler(logger *slog.Logger) (*Handler, error) {
	result := &Handler{
		logger: logger,
	}

	return result, nil
}

func (h *Handler) Activate() {
	h.ready.Store(true)
}

func (h *Handler) ReadyRoute(prefix string) (string, http.Handler) {
	return prefix + "/ready", http.HandlerFunc(h.ServeReady)
}

func (h *Handler) ServeReady(w http.ResponseWriter, r *http.Request) {
	var code int
	var status string
	if h.ready.Load() {
		code = http.StatusOK
		status = StatusSuccess
	} else {
		code = http.StatusServiceUnavailable
		status = StatusFailure
	}

	w.WriteHeader(code)
	if _, err := fmt.Fprintln(w, status); err != nil {
		h.logger.Error("unable to respond to ready request", "addr", r.RemoteAddr, "err", err)
	} else {
		h.logger.Info("received ready request", "addr", r.RemoteAddr)
	}
}

func (h *Handler) HealthyRoute(prefix string) (string, http.Handler) {
	return prefix + "/healthy", http.HandlerFunc(h.ServeHealthy)
}

func (h *Handler) ServeHealthy(w http.ResponseWriter, r *http.Request) {
	status := StatusSuccess

	w.WriteHeader(http.StatusOK)
	if _, err := fmt.Fprintln(w, status); err != nil {
		h.logger.Error("unable to respond to health request", "addr", r.RemoteAddr, "err", err)
	} else {
		h.logger.Info("received health request", "addr", r.RemoteAddr)
	}
}
