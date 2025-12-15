//go:build examples
// +build examples

package main

import (
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

type config struct {
	File     string
	Interval uint
	Append   bool
}

func (c *config) Validate() error {
	dir := filepath.Dir(c.File)
	i, err := os.Stat(dir)
	if err != nil {
		return err
	} else if !i.IsDir() {
		return fmt.Errorf("path already exists and is not a directory: %s", dir)
	}

	return nil
}

type handler struct {
	logger *slog.Logger
}

func (h *handler) Handle(w io.Writer, now time.Time) (err error) {
	h.logger.Info("handling health update")
	_, min, _ := now.Clock()
	if min%2 == 0 {
		h.logger.Info("reporting health status", "status", "OK")
		_, err = fmt.Fprintf(w, "{%q: %d, %q: %q}\n", "time", now.Unix(), "status", "OK")
	} else {
		h.logger.Info("reporting health status", "status", "FAIL")
		_, err = fmt.Fprintf(w, "{%q: %d, %q: %q}\n", "time", now.Unix(), "status", "FAIL")
	}

	return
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

	logger.Info("starting health reporter", "file", c.File)
	l, err := os.Create(c.File)
	if err != nil {
		logger.Error("unable to open file", "err", err)
		return 1
	}
	defer l.Close()

	handler := &handler{
		logger: logger,
	}
	now := time.Now()
	ticker := time.NewTicker(time.Duration(c.Interval) * time.Second)
	defer ticker.Stop()
	for {
		if !c.Append {
			if err := resetFile(l); err != nil {
				logger.Error("unable to reset write head", "err", err)
				return 1
			}
		}

		if err := handler.Handle(l, now); err != nil {
			logger.Error("unable to report health", "err", err)
			return 1
		}

		now = <-ticker.C
	}

	return 0
}

func resetFile(f *os.File) error {
	if err := f.Truncate(0); err != nil {
		return err
	}

	if _, err := f.Seek(0, 0); err != nil {
		return err
	}

	return nil
}

func parseConfig(argv []string, o, e io.Writer) (*config, error) {
	result := &config{}
	name := filepath.Base(argv[0])
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	h := fs.Bool("help", false, "show this message")

	fs.SetOutput(e)
	fs.StringVar(&result.File, "file.output", "/tmp/health.json", "health output file")
	fs.UintVar(&result.Interval, "file.interval", 50, "health reporting interval in seconds")
	fs.BoolVar(&result.Append, "file.append", false, "append reports to file")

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
