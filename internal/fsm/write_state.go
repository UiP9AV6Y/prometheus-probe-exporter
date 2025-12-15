package fsm

import (
	"context"
	"os"
)

type WriteTemplateState string

func (s WriteTemplateState) Run(_ context.Context, args Args) (Args, error) {
	data := os.Expand(string(s), args.GetCapture)
	if err := args.Write([]byte(data)); err != nil {
		return args, err
	}

	args.Logger().Debug("writing template completed")

	return args, nil
}

type WriteDataState string

func (s WriteDataState) Run(_ context.Context, args Args) (Args, error) {
	if err := args.Write([]byte(s)); err != nil {
		return args, err
	}

	args.Logger().Debug("writing data completed")

	return args, nil
}
