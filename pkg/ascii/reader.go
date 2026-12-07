package ascii

type Reader struct {
	input        string
	readPosition int
	position     int
	ch           byte
}

func NewReader(input string) *Reader {
	l := &Reader{input: input}
	l.ReadChar()

	return l
}

func (l *Reader) CurrentChar() byte {
	return l.ch
}

func (l *Reader) ReadChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition++
}

func (l *Reader) ReadWord() string {
	position := l.position
	for IsLetter(l.ch) {
		l.ReadChar()
	}

	return l.input[position:l.position]
}

func (l *Reader) ReadNumber() string {
	position := l.position
	for IsDigit(l.ch) {
		l.ReadChar()
	}

	return l.input[position:l.position]
}
