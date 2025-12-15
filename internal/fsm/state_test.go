package fsm_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"
	"time"

	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/fsm"
)

func TestStateMachineSMTP(t *testing.T) {
	server := []byte(`220 smtp.example.com ESMTP Postfix
250 Hello relay.example.org, I am glad to meet you
221 Bye
`)
	subject := newSubject(server)

	queue := fsm.StateRunners{
		newReadPatternState(t, `^\d+\s+\w+`),
		fsm.WriteTemplateState(`HELO ${hostname}`),
		newReadPatternState(t, `^\d+\s+\w+`),
		fsm.WriteDataState(`QUIT`),
		fsm.ReadDataState(`221 Bye`),
	}
	got, err := queue.Run(context.Background(), subject)
	assert.NilError(t, err)

	assert.Equal(t, got.GetCapture("hostname"), "relay.example.org")
}

func TestStateMachineValKey(t *testing.T) {
	server := []byte(`PONG
"hello world"`)
	subject := newSubject(server)

	queue := fsm.StateRunners{
		fsm.WriteTemplateState(`PING`),
		fsm.ReadDataState(`PONG`),
		fsm.WriteDataState(`PING "hello world"`),
		newReadPatternState(t, `^\"?(?P<bulk>[^\"]+)\"?`),
	}
	got, err := queue.Run(context.Background(), subject)
	assert.NilError(t, err)

	assert.Equal(t, got.GetCapture("bulk"), "hello world")
}

func TestStateMachineTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("test introduces intentional timeout")
	}

	server := []byte(`PONG
PONG`)
	subject := newSubject(server)
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	queue := fsm.StateRunners{
		fsm.ReadDataState(`PONG`),
		newSleepState(2 * time.Second),
		fsm.WriteDataState(`PING`),
	}
	_, err := queue.Run(ctx, subject)
	assert.Assert(t, err != nil)
}

func newSleepState(d time.Duration) fsm.StateRunner {
	s := func(ctx context.Context, args fsm.Args) (fsm.Args, error) {
		select {
		case <-ctx.Done():
			return args, ctx.Err()
		case <-time.After(d):
			return args, fmt.Errorf("timeout after %s", d)
		}
	}

	return fsm.StateRunnerFunc(s)
}

func newReadPatternState(t *testing.T, p string) fsm.StateRunner {
	r, err := fsm.NewReadPatternState(p)
	assert.NilError(t, err)

	return r
}

func newSubject(server []byte) fsm.Args {
	return fsm.NewArgs(bytes.NewReader(server), io.Discard,
		fsm.WithCapture("hostname", "relay.example.org"))
}
