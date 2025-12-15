package probe

import (
	"context"
	"log/slog"
)

var NoOpProber = ProberFunc(noOpProbe)

// Strategy describes the strategy used for probing.
type Strategy string

func (s Strategy) String() string {
	return string(s)
}

// The ProberFunc type is an adapter to allow the use of ordinary functions
// // as probe executors. If f is a function with the appropriate signature,
// // ProberFunc(f) is a Prober that calls f.
type ProberFunc func(context.Context, *slog.Logger) error

// Probe calls f(ctx, l).
func (f ProberFunc) Probe(ctx context.Context, l *slog.Logger) error {
	return f(ctx, l)
}

type Prober interface {
	// Probe runs the monitoring implementation and returns
	// an error if the check failed.
	Probe(context.Context, *slog.Logger) error
}

func noOpProbe(_ context.Context, _ *slog.Logger) error {
	return nil
}
