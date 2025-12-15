package probe

import (
	"context"
	"log/slog"

	"github.com/google/cel-go/cel"
	"github.com/google/cel-go/common/types"
)

type CelInput map[string]any

type CelInputProvider func(context.Context, *slog.Logger) (CelInput, error)

type CelInputEvaluator func(context.Context, *slog.Logger, CelInput) error

func NewCelInputPober(prov CelInputProvider, eval CelInputEvaluator) Prober {
	f := func(ctx context.Context, logger *slog.Logger) error {
		input, err := prov(ctx, logger)
		if err != nil {
			return err
		}
		logger.Debug("cel program inputs received", "inputs", len(input))

		return eval(ctx, logger, input)
	}

	return ProberFunc(f)
}

func CelProgramEvaluator(prg cel.Program, fail error) CelInputEvaluator {
	run := func(ctx context.Context, logger *slog.Logger, input CelInput) error {
		var act map[string]any = input
		out, _, err := prg.ContextEval(ctx, act)
		if err != nil {
			return err
		}
		logger.Debug("program evaluation completed", "result", out.Value())

		b, ok := out.(types.Bool)
		if ok && bool(b) {
			return nil
		}

		return fail
	}

	return CelInputEvaluator(run)
}
