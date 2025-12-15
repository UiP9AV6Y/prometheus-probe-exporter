package ioutil

import (
	"bufio"
)

func dropLF(data []byte) []byte {
	l := len(data)
	if i := l - 1; i >= 0 && data[i] == '\n' {
		return data[0:i]
	}

	return data
}

func ScanLFCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	for i := 0; i < len(data); i++ {
		if data[i] == '\r' {
			return i + 1, dropLF(data[0:i]), nil
		}
	}

	if atEOF {
		return len(data), dropLF(data), nil
	}

	return 0, nil, nil
}

func ScanCRLF(data []byte, atEOF bool) (int, []byte, error) {
	return bufio.ScanLines(data, atEOF)
}

func ScanNULL(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	for i := 0; i < len(data); i++ {
		if data[i] == 0 {
			return i + 1, data[:i], nil
		}
	}

	if atEOF {
		return len(data), data, nil
	}

	return 0, nil, nil
}
