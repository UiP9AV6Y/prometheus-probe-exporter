package http_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/UiP9AV6Y/go-config-secrets/secretsfunc"
	"github.com/prometheus/common/config"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/http"
)

func TestHeaderSecretReaders(t *testing.T) {
	tests := map[string]struct {
		wantRdr map[string][]string

		haveHdr map[string]config.Header
		haveSec config.SecretManager
	}{
		"empty": {},
		"one of each": {
			haveHdr: map[string]config.Header{
				"test": config.Header{
					Values: []string{
						"value",
					},
					Secrets: []config.Secret{
						"secret",
					},
					Files: []string{
						"testdata/secrets/bac.txt",
					},
				},
			},
			haveSec: secretsfunc.New(strings.ToUpper),
			wantRdr: map[string][]string{
				"test": []string{"value", "SECRET", "hello"},
			},
		},
		"missing secret manager": {
			haveHdr: map[string]config.Header{
				"test": config.Header{
					Secrets: []config.Secret{
						"secret",
					},
				},
			},
		},
	}

	for name, test := range tests {
		run := func(t *testing.T) {
			got, err := http.HeaderSecretReaders(test.haveHdr, test.haveSec)
			assert.NilError(t, err)
			assert.Assert(t, equalSecretReaders(got, test.wantRdr))
		}

		t.Run(name, run)
	}
}

func equalSecretReaders(actual map[string][]config.SecretReader, expected map[string][]string) cmp.Comparison {
	return func() cmp.Result {
		if a, e := len(actual), len(expected); a != e {
			msg := fmt.Sprintf("expected readers (length %d) to have length %d", a, e)
			return cmp.ResultFailure(msg)
		}

		for k, want := range expected {
			got, ok := actual[k]
			if !ok {
				msg := fmt.Sprintf("expected readers to contain %q", k)
				return cmp.ResultFailure(msg)
			}

			if a, e := len(got), len(want); a != e {
				msg := fmt.Sprintf("expected reader %q (length %d) to have length %d", k, a, e)
				return cmp.ResultFailure(msg)
			}

			for _, v := range got {
				value, err := v.Fetch(context.Background())
				if err != nil {
					return cmp.ResultFromError(err)
				} else if !slices.Contains(want, value) {
					msg := fmt.Sprintf("expected reader %q to contain %q", k, v)
					return cmp.ResultFailure(msg)
				}
			}
		}

		return cmp.ResultSuccess
	}
}
