//go:build examples
// +build examples

package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type config struct {
	Addr string

	MsgLimit   uint
	MsgTimeout uint
}

func (c *config) Validate() error {
	if _, _, err := net.SplitHostPort(c.Addr); err != nil {
		return err
	}

	return nil
}

type handler struct {
	logger *slog.Logger

	msgLimit   int64
	msgTimeout time.Duration
}

func (h *handler) Handle(c net.Conn) {
	h.logger.Info("handling connection", "addr", c.RemoteAddr())
	defer func() {
		_ = c.Close()
		h.logger.Info("connection closed", "addr", c.RemoteAddr())
	}()

	err := c.SetReadDeadline(time.Now().Add(h.msgTimeout))
	if err != nil {
		h.logger.Warn("unable to set connection read timeout", "timeout", h.msgTimeout, "err", err)
		return
	}

	var i int
	r := &io.LimitedReader{
		R: c,
		N: h.msgLimit,
	}
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		fields := strings.Fields(strings.TrimSpace(scan.Text()))
		if len(fields) == 0 {
			continue
		} else if err := scan.Err(); err != nil {
			h.logger.Info("reached end of client input")
			return
		}

		cmd := strings.ToUpper(fields[0])
		switch cmd {
		case "PING":
			i, err = h.Ping(c)
		case "HEALTH":
			i, err = h.Health(c)
		case "TIME":
			i, err = h.Time(c)
		case "ECHO":
			i, err = h.Echo(c, fields[1:])
		case "WHOAMI":
			i, err = h.WhoAmI(c, c.RemoteAddr())
		default:
			i, err = h.UnknownCommand(c, cmd)
		}
		if err != nil {
			h.logger.Warn("unable to process command", "cmd", cmd, "err", err)
			return
		} else {
			h.logger.Info("response sent", "cmd", cmd, "bytes", i)
		}

		err = c.SetReadDeadline(time.Now().Add(h.msgTimeout))
		if err != nil {
			h.logger.Warn("unable to extend connection read timeout", "timeout", h.msgTimeout, "err", err)
			return
		}

		r.N = h.msgLimit
	}
}

func (h *handler) Ping(w io.Writer) (int, error) {
	h.logger.Info("received ping request")
	return fmt.Fprintf(w, "%s\n", "PONG")
}

func (h *handler) Health(w io.Writer) (int, error) {
	_, min, _ := time.Now().Clock()
	if min%2 == 0 {
		h.logger.Info("received health request", "status", "OK")
		return fmt.Fprintf(w, "%s\n", "OK")
	} else {
		h.logger.Info("received health request", "status", "FAIL")
		return fmt.Fprintf(w, "%s\n", "FAIL")
	}
}

func (h *handler) Time(w io.Writer) (int, error) {
	h.logger.Info("received time request")
	return fmt.Fprintf(w, "%s\n", time.Now())
}

func (h *handler) Echo(w io.Writer, args []string) (int, error) {
	h.logger.Info("received echo request", "args", len(args))
	return fmt.Fprintf(w, "%s\n", strings.Join(args, " "))
}

func (h *handler) WhoAmI(w io.Writer, a net.Addr) (int, error) {
	h.logger.Info("received ident request")
	return fmt.Fprintf(w, "%s\n", a)
}

func (h *handler) UnknownCommand(w io.Writer, c string) (int, error) {
	h.logger.Info("received unknown request", "cmd", c)
	return fmt.Fprintf(w, "no such command %q\n", c)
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

	logger.Info("starting server", "addr", c.Addr)
	l, err := net.Listen("tcp", c.Addr)
	if err != nil {
		logger.Error("unable to bind to address", "err", err)
		return 1
	}
	defer l.Close()

	handler := &handler{
		logger:     logger,
		msgLimit:   int64(c.MsgLimit),
		msgTimeout: time.Duration(c.MsgTimeout) * time.Second,
	}
	for {
		c, err := l.Accept()
		if err != nil {
			logger.Warn("unable to accept connection", "err", err)
			continue
		}

		go handler.Handle(c)
	}

	return 0
}

func parseConfig(argv []string, o, e io.Writer) (*config, error) {
	result := &config{}
	name := filepath.Base(argv[0])
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	h := fs.Bool("help", false, "show this message")

	fs.SetOutput(e)
	fs.StringVar(&result.Addr, "server.listen-address", ":8080", "server bind address")
	fs.UintVar(&result.MsgLimit, "message.length-limit", 16, "max message size")
	fs.UintVar(&result.MsgTimeout, "message.wait-timeout", 16, "max time in seconds to wait for data")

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
