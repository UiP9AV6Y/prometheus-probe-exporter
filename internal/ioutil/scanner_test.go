package ioutil_test

import (
	"bufio"
	"bytes"
	"testing"

	"gotest.tools/v3/assert"

	"github.com/UiP9AV6Y/prometheus-probe-exporter/internal/ioutil"
)

var lineSubject = [][]byte{
	[]byte("Lorem ipsum dolor sit amet, consectetur adipiscing elit."),
	[]byte("Morbi auctor malesuada magna, a tempor orci ultricies vitae."),
	[]byte("Vivamus sollicitudin eros eget nibh sagittis congue."),
	[]byte("Donec at sagittis justo."),
	[]byte("In dictum ex at malesuada pharetra."),
	[]byte("Donec nec nulla volutpat tellus egestas bibendum."),
	[]byte("Quisque porttitor mi non nulla tincidunt cursus."),
	[]byte("Mauris eu tortor non quam interdum maximus."),
	[]byte("Aliquam et pulvinar metus, sit amet facilisis velit."),
	[]byte("Nulla tellus nisl, rhoncus eu pulvinar vitae, interdum vel justo."),
	[]byte("Praesent venenatis vestibulum felis, eget laoreet orci vehicula vitae."),
}

func TestScanNULLTrailing(t *testing.T) {
	subject := newScanner([]byte{0}, true)
	subject.Split(ioutil.ScanNULL)

	testScanner(t, subject)
}

func TestScanNULLPending(t *testing.T) {
	subject := newScanner([]byte{0}, false)
	subject.Split(ioutil.ScanNULL)

	testScanner(t, subject)
}

func TestScanCRTrailing(t *testing.T) {
	subject := newScanner([]byte{'\r'}, true)
	subject.Split(ioutil.ScanLFCR)

	testScanner(t, subject)
}

func TestScanCRPending(t *testing.T) {
	subject := newScanner([]byte{'\r'}, false)
	subject.Split(ioutil.ScanLFCR)

	testScanner(t, subject)
}

func TestScanLFTrailing(t *testing.T) {
	subject := newScanner([]byte{'\n'}, true)
	subject.Split(ioutil.ScanCRLF)

	testScanner(t, subject)
}

func TestScanLFPending(t *testing.T) {
	subject := newScanner([]byte{'\n'}, false)
	subject.Split(ioutil.ScanCRLF)

	testScanner(t, subject)
}

func TestScanCRLFTrailing(t *testing.T) {
	subject := newScanner([]byte{'\r', '\n'}, true)
	subject.Split(ioutil.ScanCRLF)

	testScanner(t, subject)
}

func TestScanCRLFPending(t *testing.T) {
	subject := newScanner([]byte{'\r', '\n'}, false)
	subject.Split(ioutil.ScanCRLF)

	testScanner(t, subject)
}

func TestScanLFCRTrailing(t *testing.T) {
	subject := newScanner([]byte{'\n', '\r'}, true)
	subject.Split(ioutil.ScanLFCR)

	testScanner(t, subject)
}

func TestScanLFCRPending(t *testing.T) {
	subject := newScanner([]byte{'\n', '\r'}, false)
	subject.Split(ioutil.ScanLFCR)

	testScanner(t, subject)
}

func testScanner(t *testing.T, subject *bufio.Scanner) {
	for _, want := range lineSubject {
		assert.Assert(t, subject.Scan(), "scanner advanced reader")
		assert.Equal(t, subject.Text(), string(want))
	}

	assert.Assert(t, !subject.Scan(), "scanner reached EOF")
	assert.NilError(t, subject.Err())
}

func newScanner(sep []byte, trailingSep bool) *bufio.Scanner {
	var lines [][]byte
	if trailingSep {
		lines = append(lineSubject, []byte{})
	} else {
		lines = lineSubject
	}

	data := bytes.Join(lines, sep)
	subject := bytes.NewReader(data)

	return bufio.NewScanner(subject)
}
