package probertest

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
)

type HTTPHandler struct {
	prefix string
	logger *slog.Logger
}

func NewHTTPHandler(prefix string, logger *slog.Logger) *HTTPHandler {
	if prefix == "" {
		prefix = "/"
	} else if prefix[0] != '/' {
		prefix = "/" + prefix
	}

	if prefix[len(prefix)-1] != '/' {
		prefix = prefix + "/"
	}

	result := &HTTPHandler{
		prefix: prefix,
		logger: logger,
	}

	return result
}

func (s *HTTPHandler) Prefix() string {
	return s.prefix
}

func (s *HTTPHandler) Header(rw http.ResponseWriter, req *http.Request) {
	status := "OK"
	if s := req.PathValue("status"); s != "" {
		status = s
	}

	s.logger.Info("processing header request", "status", status)
	rw.Header().Set("X-Health-Status", status)
	rw.WriteHeader(http.StatusNoContent)
}

func (s *HTTPHandler) Body(rw http.ResponseWriter, req *http.Request) {
	enc := json.NewEncoder(rw)
	status := map[string]string{
		"status": "OK",
	}
	if s := req.PathValue("status"); s != "" {
		status["status"] = s
	}

	s.logger.Info("processing body request", "status", status["status"])
	rw.Header().Set("Content-Type", "application/json; charset=utf-8")
	rw.WriteHeader(http.StatusOK)

	if err := enc.Encode(status); err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
	}
}

func (s *HTTPHandler) Code(rw http.ResponseWriter, req *http.Request) {
	var code int
	if s := req.PathValue("status"); s == "" {
		code = http.StatusOK
	} else if c, err := strconv.ParseInt(s, 10, 32); err != nil {
		code = http.StatusBadRequest
	} else {
		code = int(c)
	}

	s.logger.Info("processing status code request", "code", code)
	rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	rw.WriteHeader(code)

	if code != http.StatusNoContent {
		fmt.Fprintln(rw, http.StatusText(code))
	}
}

func (s *HTTPHandler) Handler() http.Handler {
	handler := http.NewServeMux()
	handler.HandleFunc(s.prefix+"header/{status}", s.Header)
	handler.HandleFunc(s.prefix+"body/{status}", s.Body)
	handler.HandleFunc(s.prefix+"code/{status}", s.Code)

	return handler
}
