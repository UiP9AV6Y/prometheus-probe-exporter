package probe

import (
	"context"
	"time"
)

type Scheduler interface {
	Interval() time.Duration
	Timeout() time.Duration
}

type Builder interface {
	Prober(context.Context) (Prober, error)
}

func GetInterval(i interface{}) time.Duration {
	if s, ok := i.(Scheduler); ok {
		return s.Interval()
	}

	return 5 * time.Second
}

func GetTimeout(i interface{}) time.Duration {
	if s, ok := i.(Scheduler); ok {
		return s.Timeout()
	}

	return 5 * time.Second
}
