package file

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/google/cel-go/cel"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

const (
	CelVariableContent = "content"
	CelVariableExists  = "exists"
	CelVariableSize    = "size"
	CelVariableAge     = "age"
)

func (c *Config) Prober(_ context.Context) (probe.Prober, error) {
	data := c.Clone()
	celVar, err := data.ContentType.CelVariable(CelVariableContent)
	if err != nil {
		return nil, err
	}

	prg, err := data.Expect.CelProgram(
		cel.Variable(CelVariableExists, cel.BoolType),
		cel.Variable(CelVariableSize, cel.IntType),
		cel.Variable(CelVariableAge, cel.DurationType),
		celVar,
	)
	if err != nil {
		return nil, err
	}

	fail := fmt.Errorf("expectation %q not met for %q", data.Expect, data.FilePath)
	get := func(_ context.Context, logger *slog.Logger) (probe.CelInput, error) {
		var exists bool
		var size int64
		var age time.Duration

		logger.Debug("inspecting file", "path", data.FilePath)
		content, fi, err := data.FilePath.Parse(data.ContentType)
		if err == nil {
			exists = true
			size = fi.Size()
			age = time.Since(fi.ModTime())
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}

		logger.Debug("file probe complete", "path", data.FilePath, "exists", exists, "size", size, "age", age)
		input := map[string]any{
			CelVariableContent: content,
			CelVariableExists:  exists,
			CelVariableSize:    size,
			CelVariableAge:     age,
		}

		return input, nil
	}
	eval := probe.CelProgramEvaluator(prg, fail)

	return probe.NewCelInputPober(get, eval), nil
}
