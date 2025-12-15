package fsm

import (
	"bufio"
	"errors"
	"io"
	"log/slog"
)

var ErrNoDataRead = errors.New("no data for reading available")

type Args struct {
	cap map[string]string
	nl  []byte

	counter *countingReader
	scanner *bufio.Scanner
	writer  io.Writer

	logger *slog.Logger

	w, r int
}

type Option func(*Args)

func WithCapture(key, value string) Option {
	return func(c *Args) {
		c.cap[key] = value
	}
}

func WithLineEnding(nl []byte, split bufio.SplitFunc) Option {
	return func(c *Args) {
		c.scanner.Split(split)
		c.nl = nl
	}
}

func WithLogger(logger *slog.Logger) Option {
	return func(c *Args) {
		c.logger = logger
	}
}

func NewArgs(r io.Reader, w io.Writer, opts ...Option) Args {
	cap := map[string]string{}
	counter := &countingReader{
		Reader: r,
	}
	scanner := bufio.NewScanner(counter)
	result := Args{
		nl:      []byte{'\n'},
		cap:     cap,
		counter: counter,
		scanner: scanner,
		writer:  w,
		logger:  slog.Default(),
	}

	for _, o := range opts {
		o(&result)
	}

	return result
}

func (c *Args) Logger() *slog.Logger {
	return c.logger
}

func (c *Args) BytesWritten() int {
	return c.w
}

func (c *Args) BytesRead() int {
	return c.counter.n
}

func (c *Args) Read() ([]byte, error) {
	if c.scanner.Scan() {
		return c.scanner.Bytes(), nil
	}

	if err := c.scanner.Err(); err != nil {
		return nil, err
	}

	return nil, ErrNoDataRead
}

func (c *Args) Write(b []byte) error {
	if len(b) == 0 {
		return nil
	}

	if w, err := c.writer.Write(b); err != nil {
		c.w += w

		return err
	}

	if w, err := c.writer.Write(c.nl); err != nil {
		c.w += w

		return err
	}

	return nil
}

func (c *Args) GetCapture(s string) string {
	return c.cap[s]
}
