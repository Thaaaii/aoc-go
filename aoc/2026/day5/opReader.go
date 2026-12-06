package day5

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
	input        string
	readPosition int
	position     int
	ch           byte
}

func newReader(input string) *operationReader {
	r := &operationReader{input: input}
	r.readChar()

	return r
}

func (r *operationReader) nextToken() (tokenType, string) {
	var tType tokenType
	var token string

	switch r.ch {
	case '*':
		tType = multiplication
	case '/':
		tType = division
	case '-':
		r.readChar()
		tType = transform
	case 0:
		tType = eof
	default:
		if isLetter(r.ch) {
			word := r.readWord()
			if word == "oct" {
				tType = octal
			} else if word == "bksp" {
				tType = shift
			}

			return tType, word
		} else if isDigit(r.ch) {
			return number, r.readNumber()
		}
	}

	r.readChar()

	return tType, token
}

func (r *operationReader) readChar() {
	if r.readPosition >= len(r.input) {
		r.ch = 0
	} else {
		r.ch = r.input[r.readPosition]
	}

	r.position = r.readPosition
	r.readPosition++
}

func (r *operationReader) readWord() string {
	position := r.position
	for isLetter(r.ch) {
		r.readChar()
	}

	return r.input[position:r.position]
}

func (r *operationReader) readNumber() string {
	position := r.position
	for isDigit(r.ch) {
		r.readChar()
	}

	return r.input[position:r.position]
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
