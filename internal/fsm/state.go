package fsm

import "context"

type StateRunner interface {
	Run(context.Context, Args) (Args, error)
}

type StateRunnerFunc func(context.Context, Args) (Args, error)

func (f StateRunnerFunc) Run(ctx context.Context, args Args) (Args, error) {
	return f(ctx, args)
}

type StateRunners []StateRunner

func (r StateRunners) Run(ctx context.Context, args Args) (Args, error) {
	args.Logger().Debug("running states", "states", len(r))
	for _, state := range r {
		err := ctx.Err()
		if err != nil {
			return args, err
		}

		args, err = state.Run(ctx, args)
		if err != nil {
			return args, err
		}
	}

	return args, nil
}
