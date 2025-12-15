package fcgi

import (
	"bytes"
	"io"
	"net/http"
)

// responseRecorder is a cheap reimplementation of [httptest.ResponseRecorder]
type responseRecorder struct {
	code   int
	header http.Header
	body   *bytes.Buffer
}

func newResponseWriter() *responseRecorder {
	result := &responseRecorder{
		code:   http.StatusOK,
		header: make(http.Header),
		body:   new(bytes.Buffer),
	}

	return result
}

func (w *responseRecorder) StatusCode() int {
	return w.code
}

func (w *responseRecorder) Body() io.Reader {
	return w.body
}

func (w *responseRecorder) ContentLength() int {
	return w.body.Len()
}

// Header implements [http.ResponseWriter]
func (w *responseRecorder) Header() http.Header {
	return w.header
}

// Write implements [http.ResponseWriter]
func (w *responseRecorder) Write(b []byte) (int, error) {
	return w.body.Write(b)
}

// WriteHeader implements [http.ResponseWriter]
func (w *responseRecorder) WriteHeader(statusCode int) {
	w.code = statusCode
}
