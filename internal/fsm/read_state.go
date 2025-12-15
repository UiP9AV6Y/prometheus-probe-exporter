package fsm

import (
	"context"
	"fmt"
	"regexp"
)

type ReadPatternState struct {
	re *regexp.Regexp
}

func NewReadPatternState(p string) (*ReadPatternState, error) {
	re, err := regexp.Compile(p)
	if err != nil {
		return nil, err
	}

	result := &ReadPatternState{
		re: re,
	}

	return result, nil
}

func (s *ReadPatternState) Run(_ context.Context, args Args) (Args, error) {
	data, err := args.Read()
	if err != nil {
		return args, err
	}

	args.Logger().Debug("read pattern state completed")
	matches := s.re.FindSubmatch(data)
	if matches == nil {
		return args, fmt.Errorf("read message did not match pattern; want=%q, got=%q", s.re.String(), string(data))
	}

	caps := s.re.SubexpNames()
	args.Logger().Debug("extracting read pattern captures", "caps", len(caps))
	for i, k := range caps {
		if k == "" {
			continue
		}

		args.cap[k] = string(matches[i])
	}

	return args, nil
}

type ReadDataState string

func (s ReadDataState) Run(_ context.Context, args Args) (Args, error) {
	data, err := args.Read()
	if err != nil {
		return args, err
	}

	args.Logger().Debug("read data state completed")
	if want, got := string(s), string(data); want != got {
		return args, fmt.Errorf("read message did not match expectation; want=%q, got=%q", want, data)
	}

	return args, nil
}
