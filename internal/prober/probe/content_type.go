package probe

import (
	"context"
	"fmt"
	"io"

	yaml "github.com/goccy/go-yaml"
	"github.com/google/cel-go/cel"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/decoding"
)

type celVarFactory func(string) cel.EnvOption

type ContentType int

const (
	ContentTypePlainText = iota
	ContentTypePlainList
	ContentTypePlainMap
	ContentTypeJSONText
	ContentTypeJSONList
	ContentTypeJSONMap
	ContentTypeYAMLText
	ContentTypeYAMLList
	ContentTypeYAMLMap
)

var contentTypes = map[string]ContentType{
	"":           ContentTypePlainText,
	"plain":      ContentTypePlainText,
	"text":       ContentTypePlainText,
	"plain+text": ContentTypePlainText,
	"list":       ContentTypePlainList,
	"plain+list": ContentTypePlainList,
	"map":        ContentTypePlainMap,
	"properties": ContentTypePlainMap,
	"plain+map":  ContentTypePlainMap,
	"json":       ContentTypeJSONMap,
	"json+map":   ContentTypeJSONMap,
	"json+list":  ContentTypeJSONList,
	"json+text":  ContentTypeJSONText,
	"yaml":       ContentTypeYAMLMap,
	"yaml+map":   ContentTypeYAMLMap,
	"yaml+list":  ContentTypeYAMLList,
	"yaml+text":  ContentTypeYAMLText,
}

var contentTypeNames = map[ContentType]string{
	ContentTypePlainMap:  "plain+map",
	ContentTypeJSONMap:   "json+map",
	ContentTypeYAMLMap:   "yaml+map",
	ContentTypePlainList: "plain+text",
	ContentTypeJSONList:  "json+list",
	ContentTypeYAMLList:  "yaml+list",
	ContentTypePlainText: "plain+text",
	ContentTypeJSONText:  "json+text",
	ContentTypeYAMLText:  "yaml+text",
}

var contentTypeVars = map[ContentType]celVarFactory{
	ContentTypePlainMap:  newCelMap,
	ContentTypePlainList: newCelList,
	ContentTypePlainText: newCelString,
	ContentTypeJSONMap:   newCelMap,
	ContentTypeJSONList:  newCelList,
	ContentTypeJSONText:  newCelString,
	ContentTypeYAMLMap:   newCelMap,
	ContentTypeYAMLList:  newCelList,
	ContentTypeYAMLText:  newCelString,
}

func (i ContentType) String() string {
	if n, ok := contentTypeNames[i]; ok {
		return n
	}

	return "unknown"
}

func ParseContentType(s string) (i ContentType, err error) {
	if t, ok := contentTypes[s]; ok {
		i = t
	} else {
		err = fmt.Errorf("invalid content-type %q", s)
	}

	return
}

func (i ContentType) IsAContentType() bool {
	_, ok := contentTypeNames[i]

	return ok
}

func (i ContentType) Validate() error {
	if !i.IsAContentType() {
		return fmt.Errorf("invalid content-type %d", i)
	}

	return nil
}

func (i ContentType) Or(other ContentType) ContentType {
	if i.IsAContentType() {
		return i
	}

	return other
}

func (i ContentType) CelVariable(n string) (cel.EnvOption, error) {
	if f, ok := contentTypeVars[i]; ok {
		return f(n), nil
	}

	return nil, fmt.Errorf("cel definition for %q is not available", i)
}

func (i ContentType) ParseReader(r io.Reader) (any, error) {
	switch i {
	case ContentTypePlainMap:
		return decoding.DecodePlainMap(r)
	case ContentTypePlainList:
		return decoding.DecodePlainList(r)
	case ContentTypePlainText:
		return decoding.DecodePlainText(r)
	case ContentTypeJSONMap:
		return decoding.DecodeJSONMap(r)
	case ContentTypeJSONList:
		return decoding.DecodeJSONList(r)
	case ContentTypeJSONText:
		return decoding.DecodeJSONText(r)
	case ContentTypeYAMLMap:
		return decoding.DecodeYAMLMap(r)
	case ContentTypeYAMLList:
		return decoding.DecodeYAMLList(r)
	case ContentTypeYAMLText:
		return decoding.DecodeYAMLText(r)
	default:
		return nil, fmt.Errorf("data unmarshalling not available for %q", i)
	}
}

func (i ContentType) MarshalYAML(_ context.Context) ([]byte, error) {
	return yaml.Marshal(i.String())
}

func (i *ContentType) UnmarshalYAML(b []byte) error {
	var s string
	if err := yaml.Unmarshal(b, &s); err != nil {
		return err
	}

	if e, err := ParseContentType(s); err != nil {
		return err
	} else {
		*i = e
	}

	return nil
}

func newCelString(n string) cel.EnvOption {
	return cel.Variable(n, cel.StringType)
}

func newCelMap(n string) cel.EnvOption {
	t := cel.MapType(cel.StringType, cel.DynType)

	return cel.Variable(n, t)
}

func newCelList(n string) cel.EnvOption {
	t := cel.ListType(cel.StringType)

	return cel.Variable(n, t)
}
