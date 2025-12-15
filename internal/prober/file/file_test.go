package file_test

import (
	"context"
	"log/slog"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/file"
	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/prober/probe"
)

func TestProber(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)
	tests := map[string]struct {
		haveConfig *file.Config

		wantError string
	}{
		"empty": {
			haveConfig: &file.Config{
				Expect:   probe.Expect("size == 0"),
				FilePath: probe.FilePath("testdata/empty.txt"),
			},
		},
		"age": {
			haveConfig: &file.Config{
				Expect:   probe.Expect("age > duration('0s')"),
				FilePath: probe.FilePath("testdata/empty.txt"),
			},
		},
		"404": {
			haveConfig: &file.Config{
				Expect:   probe.Expect("exists == false"),
				FilePath: probe.FilePath("testdata/404.txt"),
			},
		},
		"JSON": {
			haveConfig: &file.Config{
				ContentType: probe.ContentTypeJSONMap,
				Expect:      probe.Expect(`content.status == "OK"`),
				FilePath:    probe.FilePath("testdata/health.json"),
			},
		},
		"text": {
			haveConfig: &file.Config{
				ContentType: probe.ContentTypePlainText,
				Expect:      probe.Expect(`content.startsWith("OK")`),
				FilePath:    probe.FilePath("testdata/health.txt"),
			},
		},
		"properties": {
			haveConfig: &file.Config{
				ContentType: probe.ContentTypePlainMap,
				Expect:      probe.Expect(`content.status == "success"`),
				FilePath:    probe.FilePath("testdata/health.properties"),
			},
		},
		"log file": {
			haveConfig: &file.Config{
				ContentType: probe.ContentTypePlainList,
				Expect:      probe.Expect(`content.exists(c, c.contains('backup completed without errors'))`),
				FilePath:    probe.FilePath("testdata/error.log"),
			},
		},
		"JSON decoding error": {
			haveConfig: &file.Config{
				ContentType: probe.ContentTypeJSONMap,
				FilePath:    probe.FilePath("testdata/not_json.txt"),
			},
			wantError: "invalid character",
		},
	}

	for name, test := range tests {
		run := func(t *testing.T) {
			subject, err := test.haveConfig.Prober(context.Background())
			assert.NilError(t, err)

			err = subject.Probe(context.Background(), logger)
			if test.wantError != "" {
				assert.ErrorContains(t, err, test.wantError)
			} else {
				assert.NilError(t, err)
			}
		}

		t.Run(name, run)
	}
}
