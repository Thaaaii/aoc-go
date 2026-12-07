package day5

import (
	"github.com/Thaaaii/aoc-go/pkg/ascii"
)

type tokenType int

const (
	unknown tokenType = iota
	eof
	number
	division
	multiplication
	octal
	shift
	transform
)

type operationReader struct {
	reader *ascii.Reader
}

func newReader(input string) *operationReader {
	r := &operationReader{
		reader: ascii.NewReader(input),
	}

	return r
}

func (r *operationReader) nextToken() (tokenType, string) {
	var tType tokenType
	var token string

	switch r.reader.CurrentChar() {
	case '*':
		tType = multiplication
	case '/':
		tType = division
	case '-':
		r.reader.ReadChar()
		tType = transform
	case 0:
		tType = eof
	default:
		if ascii.IsLetter(r.reader.CurrentChar()) {
			word := r.reader.ReadWord()
			if word == "oct" {
				tType = octal
			} else if word == "bksp" {
				tType = shift
			}

			return tType, word
		} else if ascii.IsDigit(r.reader.CurrentChar()) {
			return number, r.reader.ReadNumber()
		}
	}

	r.reader.ReadChar()

	return tType, token
}
