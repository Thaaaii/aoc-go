package file

import (
	"io"
	"os"
	"strings"
)

type Buffer struct {
	buffer []byte
}

func NewBuffer(path string) (*Buffer, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	buf, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return &Buffer{
		buffer: buf,
	}, nil
}

func (b *Buffer) ReadAll() string {
	return string(b.buffer)
}

func (b *Buffer) ReadLines() []string {
	return strings.Split(strings.TrimSpace(string(b.buffer)), "\n")
}

func (b *Buffer) Split(separator string) []string {
	return strings.Split(string(b.buffer), separator)
}

func (b *Buffer) Bytes() []byte {
	return b.buffer
}
