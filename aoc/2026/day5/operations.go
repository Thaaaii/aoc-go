package day5

import (
	"fmt"
	"strconv"
	"strings"
)

type operation interface {
	apply(num string) (string, error)
}

func parseOperation(op string) (operation, error) {
	reader := newReader(op)
	firstTokenType, firstToken := reader.nextToken()
	switch firstTokenType {
	case number:
		if nextTokenType, _ := reader.nextToken(); nextTokenType == transform {
			nextTokenType, numberToken := reader.nextToken()
			if nextTokenType != number {
				return nil, fmt.Errorf("expected token to be a number, but found %s", numberToken)
			}

			return &transformOp{firstToken, numberToken}, nil
		}

		return &appendOp{firstToken}, nil
	case multiplication:
		nextTokenType, numberToken := reader.nextToken()
		if nextTokenType != number {
			return nil, fmt.Errorf("expected token to be a number, but found %s", numberToken)
		}

		num, err := strconv.Atoi(numberToken)
		if err != nil {
			return nil, err
		}

		return &multiplicationOp{num}, nil
	case division:
		nextTokenType, numberToken := reader.nextToken()
		if nextTokenType != number {
			return nil, fmt.Errorf("expected token to be a number, but found %s", numberToken)
		}

		num, err := strconv.Atoi(numberToken)
		if err != nil {
			return nil, err
		}

		return &divisionOp{num}, nil
	case shift:
		return &shiftOp{}, nil
	case octal:
		return &octalOp{}, nil
	default:
		return nil, fmt.Errorf("invalid input while parsing operations with type %d and value %s", firstTokenType, firstToken)
	}
}

type appendOp struct {
	number string
}

func (a *appendOp) apply(num string) (string, error) {
	if num == "0" {
		return a.number, nil
	}

	return num + a.number, nil
}

type multiplicationOp struct {
	number int
}

func (m *multiplicationOp) apply(num string) (string, error) {
	intVal, err := strconv.Atoi(num)
	if err != nil {
		return "", nil
	}

	return strconv.Itoa(intVal * m.number), nil
}

type divisionOp struct {
	number int
}

func (d *divisionOp) apply(num string) (string, error) {
	intVal, err := strconv.Atoi(num)
	if err != nil {
		return "", nil
	}

	return strconv.Itoa(intVal / d.number), nil
}

type transformOp struct {
	from string
	to   string
}

func (t *transformOp) apply(num string) (string, error) {
	return strings.ReplaceAll(num, t.from, t.to), nil
}

type octalOp struct{}

func (o *octalOp) apply(num string) (string, error) {
	intVal, err := strconv.Atoi(num)
	if err != nil {
		return "", err
	}

	octString := strconv.FormatInt(int64(intVal), 8)
	intVal, err = strconv.Atoi(octString)
	if err != nil {
		return "", err
	}

	return strconv.FormatInt(int64(intVal), 10), nil
}

type shiftOp struct{}

func (s *shiftOp) apply(num string) (string, error) {
	if len(num) == 1 {
		return "0", nil
	}

	return num[:len(num)-1], nil
}
