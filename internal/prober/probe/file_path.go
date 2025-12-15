package probe

import (
	"net"
	"os"
	"path/filepath"
)

type FilePath string

func (p FilePath) Or(other FilePath) FilePath {
	if p != "" {
		return p
	}

	return other
}

func (p FilePath) String() string {
	return string(p)
}

func (p FilePath) Join(other FilePath) FilePath {
	return FilePath(filepath.Join(string(p), string(other)))
}

func (p FilePath) JoinAbs(other FilePath) FilePath {
	if filepath.IsAbs(string(other)) {
		return other
	}

	return p.Join(other)
}

func (p FilePath) Parse(as ContentType) (any, os.FileInfo, error) {
	f, err := os.Open(string(p))
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	fi, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}

	v, err := as.ParseReader(f)
	if err != nil {
		return nil, nil, err
	}

	return v, fi, nil
}

func (p FilePath) Addr() net.Addr {
	result := &net.UnixAddr{
		Net:  "unix",
		Name: string(p),
	}

	return result
}
