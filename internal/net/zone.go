package net

import (
	"errors"
	"strings"
)

var ErrTooManyZoneDelimiters = errors.New("too many zone delimiters in address")

func SplitHostZone(hostzone string) (string, string, error) {
	i := strings.LastIndexByte(hostzone, '%')
	if i < 0 {
		return hostzone, "", nil
	}

	host := hostzone[:i]
	if strings.IndexByte(host, '%') >= 0 {
		return "", "", ErrTooManyZoneDelimiters
	}

	zone := hostzone[i+1:]

	return host, zone, nil
}
