package log

import (
	"fmt"
	"log/slog"
)

type stringerValue struct {
	fmt.Stringer
}

// StringerValues provides a [slog.LogValuer] which calls
// String() on the provided value to extract the log representation.
func StringerValue(s fmt.Stringer) slog.LogValuer {
	result := &stringerValue{
		Stringer: s,
	}

	return result
}

func (v *stringerValue) LogValue() slog.Value {
	if v == nil {
		return slog.StringValue("nil")
	}

	return slog.StringValue(v.String())
}
