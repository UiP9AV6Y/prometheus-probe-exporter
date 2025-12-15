package probe

import (
	"errors"
	"time"
)

var (
	ErrTimeoutInterval = errors.New("schedule interval must be greater or equal than the run timeout")

	DefaultInterval = 1 * time.Minute
	DefaultTimeout  = 30 * time.Second
)

type Schedule struct {
	RunInterval time.Duration `yaml:"interval,omitempty"`
	RunTimeout  time.Duration `yaml:"timeout,omitempty"`
}

func (s *Schedule) Interval() time.Duration {
	if s == nil || s.RunInterval <= 0 {
		return DefaultInterval
	}

	return s.RunInterval
}

func (s *Schedule) Timeout() time.Duration {
	if s == nil || s.RunTimeout <= 0 {
		return DefaultTimeout
	}

	return s.RunTimeout
}

func (s *Schedule) Validate() error {
	if s.RunTimeout > s.RunInterval {
		return ErrTimeoutInterval
	}

	return nil
}
