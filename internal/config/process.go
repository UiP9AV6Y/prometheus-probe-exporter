package config

import (
	"github.com/prometheus/common/config"
)

type Validator interface {
	Validate() error
}

type configProcessor struct {
	dir string
}

func newConfigProcessor(dir string) *configProcessor {
	result := &configProcessor{
		dir: dir,
	}

	return result
}

func (p *configProcessor) Struct(v interface{}) error {
	if subject, ok := v.(config.DirectorySetter); ok {
		subject.SetDirectory(p.dir)
	}

	if subject, ok := v.(Validator); ok {
		return subject.Validate()
	}

	return nil
}
