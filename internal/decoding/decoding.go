package decoding

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"

	yaml "github.com/goccy/go-yaml"
)

func DecodeJSONMap(r io.Reader) (map[string]any, error) {
	var v map[string]any
	dec := json.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodeJSONList(r io.Reader) ([]any, error) {
	var v []any
	dec := json.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodeJSONText(r io.Reader) (string, error) {
	var v string
	dec := json.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return "", err
	}

	return v, nil
}

func DecodeYAMLMap(r io.Reader) (map[string]any, error) {
	var v map[string]any
	dec := yaml.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodeYAMLList(r io.Reader) ([]any, error) {
	var v []any
	dec := yaml.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodeYAMLText(r io.Reader) (string, error) {
	var v string
	dec := yaml.NewDecoder(r)

	if err := dec.Decode(&v); err != nil {
		return "", err
	}

	return v, nil
}

func DecodePlainMap(r io.Reader) (map[string]string, error) {
	v := make(map[string]string)
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := s.Text()
		// ignore empty lines, comments and INI section headers
		if line == "" || line[0] == '#' || line[0] == '[' {
			continue
		}

		if k, i, ok := strings.Cut(line, "="); ok && k != "" {
			v[k] = i
		}
	}

	if err := s.Err(); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodePlainList(r io.Reader) ([]string, error) {
	v := []string{}
	s := bufio.NewScanner(r)
	for s.Scan() {
		v = append(v, s.Text())
	}

	if err := s.Err(); err != nil {
		return nil, err
	}

	return v, nil
}

func DecodePlainText(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
