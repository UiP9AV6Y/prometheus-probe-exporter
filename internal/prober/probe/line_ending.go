package probe

import (
	"bufio"
	"fmt"

	yaml "github.com/goccy/go-yaml"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/ioutil"
)

type LineEnding int

const (
	LineEndingLF = iota
	LineEndingCR
	LineEndingCRLF
	LineEndingNULL
)

var lineendings = map[string]LineEnding{
	"":      LineEndingLF,
	"nul":   LineEndingNULL,
	"nil":   LineEndingNULL,
	"null":  LineEndingNULL,
	"zero":  LineEndingNULL,
	"crlf":  LineEndingCRLF,
	"cr+lf": LineEndingCRLF,
	"cr":    LineEndingCR,
	"lf":    LineEndingLF,
}

var lineendingNames = map[LineEnding]string{
	LineEndingNULL: "null",
	LineEndingCRLF: "crlf",
	LineEndingCR:   "cr",
	LineEndingLF:   "lf",
}

var lineendingSplit = map[LineEnding]bufio.SplitFunc{
	LineEndingNULL: ioutil.ScanNULL,
	LineEndingCRLF: ioutil.ScanCRLF,
	LineEndingCR:   ioutil.ScanLFCR,
	LineEndingLF:   ioutil.ScanCRLF,
}

func (i LineEnding) String() string {
	if n, ok := lineendingNames[i]; ok {
		return n
	}

	return "null"
}

func ParseLineEnding(s string) (i LineEnding, err error) {
	if t, ok := lineendings[s]; ok {
		i = t
	} else {
		err = fmt.Errorf("invalid line ending %q", s)
	}

	return
}

func (i LineEnding) IsALineEnding() bool {
	_, ok := lineendingNames[i]

	return ok
}

func (i LineEnding) Validate() error {
	if !i.IsALineEnding() {
		return fmt.Errorf("invalid line ending %d", i)
	}

	return nil
}

func (i LineEnding) Or(other LineEnding) LineEnding {
	if i.IsALineEnding() {
		return i
	}

	return other
}

func (i LineEnding) SplitFunc() (bufio.SplitFunc, error) {
	if f, ok := lineendingSplit[i]; ok {
		return f, nil
	}

	return nil, fmt.Errorf("no split function available for %q", i)
}

func (i LineEnding) Bytes() []byte {
	switch i {
	case LineEndingCRLF:
		return []byte{'\r', '\n'}
	case LineEndingCR:
		return []byte{'\r'}
	case LineEndingLF:
		return []byte{'\n'}
	case LineEndingNULL:
		return []byte{0}
	default:
		return []byte{}
	}
}

func (i LineEnding) MarshalYAML() ([]byte, error) {
	return yaml.Marshal(i.String())
}

func (i *LineEnding) UnmarshalYAML(b []byte) error {
	var s string
	if err := yaml.Unmarshal(b, &s); err != nil {
		return err
	}

	if e, err := ParseLineEnding(s); err != nil {
		return err
	} else {
		*i = e
	}

	return nil
}
