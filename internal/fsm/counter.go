package fsm

import (
	"io"
)

type countingReader struct {
	io.Reader
	n int
}

func (r *countingReader) Read(buf []byte) (int, error) {
	n, err := r.Reader.Read(buf)
	r.n += n

	return n, err
}
