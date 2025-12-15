package http

import (
	stdhttp "net/http"
)

type RedirectHandler func(_ *stdhttp.Request, _ []*stdhttp.Request) error

var RedirectDisabled RedirectHandler

func init() {
	RedirectDisabled = func(_ *stdhttp.Request, _ []*stdhttp.Request) error {
		return stdhttp.ErrUseLastResponse
	}
}

func RedirectLimited(limit int) RedirectHandler {
	return func(r *stdhttp.Request, via []*stdhttp.Request) error {
		if chain := len(via); chain > limit {
			return stdhttp.ErrUseLastResponse
		}

		return nil
	}
}
