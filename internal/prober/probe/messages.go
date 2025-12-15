package probe

import (
	"strings"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/fsm"
)

type Message struct {
	Expect string `yaml:"expect,omitempty"`
	Send   string `yaml:"send,omitempty"`
}

type Messages []Message

func (m Messages) StateRunners() (fsm.StateRunners, error) {
	states := make([]fsm.StateRunner, 0, len(m)*2)
	for _, x := range m {
		if x.Expect != "" {
			if !strings.Contains(x.Expect, `(?`) { // no capture group
			} else if re, err := fsm.NewReadPatternState(x.Expect); err != nil {
				return nil, err
			} else {
				states = append(states, re)
			}
		}

		if x.Send != "" {
			if !strings.Contains(x.Send, `$`) { // no variable expansion
				states = append(states, fsm.WriteDataState(x.Send))
			} else {
				states = append(states, fsm.WriteTemplateState(x.Send))
			}
		}
	}

	return states, nil
}
