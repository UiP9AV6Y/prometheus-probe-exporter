package probe

import (
	"errors"
	"fmt"

	config_secrets "github.com/UiP9AV6Y/go-config-secrets"
	"github.com/prometheus/common/config"
)

var (
	ErrAmbiguousVariable = errors.New("variable must define only one of value, file, or ref")
	ErrEmptyVariable     = errors.New("variable cannot be defined empty")
)

type Variable struct {
	Value config.Secret `yaml:"value,omitempty"`
	File  string        `yaml:"file,omitempty"`
	Ref   string        `yaml:"ref,omitempty"`
}

func (v *Variable) Validate() error {
	if v.Value != "" {
		if v.File != "" {
			return ErrAmbiguousVariable
		}

		if v.Ref != "" {
			return ErrAmbiguousVariable
		}
	} else if v.File != "" {
		if v.Ref != "" {
			return ErrAmbiguousVariable
		}
	} else if v.Ref == "" {
		return ErrEmptyVariable
	}

	return nil
}

func (v *Variable) SetDirectory(dir string) {
	v.File = config.JoinDir(dir, v.File)
}

func (v *Variable) SecretReader() config.SecretReader {
	if v.Value != "" {
		return config.NewInlineSecret(string(v.Value))
	}

	if v.File != "" {
		return config.NewFileSecret(v.File)
	}

	if v.Ref != "" {
		return config_secrets.NewRefSecret(v.Ref, config_secrets.Default())
	}

	return nil
}

func (v *Variable) IsZero() bool {
	return v.Value == "" && v.File == "" && v.Ref == ""
}

type Variables map[string]Variable

func (v Variables) SetDirectory(dir string) {
	for _, v := range v {
		v.SetDirectory(dir)
	}
}

func (v Variables) Validate() error {
	for k, v := range v {
		if err := v.Validate(); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}

	return nil
}

func (v Variables) SecretReaders() (map[string]config.SecretReader, error) {
	result := make(map[string]config.SecretReader, len(v))
	for k, i := range v {
		if r := i.SecretReader(); r != nil {
			result[k] = r
		}
	}

	return result, nil
}
