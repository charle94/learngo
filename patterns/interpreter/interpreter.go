package interpreter

import (
	"fmt"
	"strconv"
	"strings"
)

// Expression evaluates itself in the interpreter.
type Expression interface {
	Interpret() (int, error)
}

type number struct {
	n int
}

func (n number) Interpret() (int, error) { return n.n, nil }

type add struct {
	left, right Expression
}

func (a add) Interpret() (int, error) {
	l, err := a.left.Interpret()
	if err != nil {
		return 0, err
	}
	r, err := a.right.Interpret()
	if err != nil {
		return 0, err
	}
	return l + r, nil
}

type sub struct {
	left, right Expression
}

func (s sub) Interpret() (int, error) {
	l, err := s.left.Interpret()
	if err != nil {
		return 0, err
	}
	r, err := s.right.Interpret()
	if err != nil {
		return 0, err
	}
	return l - r, nil
}

// Parse builds an expression tree from reverse Polish notation,
// for example "3 4 + 2 -".
func Parse(input string) (Expression, error) {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty expression")
	}
	var stack []Expression
	for _, tok := range fields {
		switch tok {
		case "+", "-":
			if len(stack) < 2 {
				return nil, fmt.Errorf("operator %s needs two operands", tok)
			}
			right := stack[len(stack)-1]
			left := stack[len(stack)-2]
			stack = stack[:len(stack)-2]
			if tok == "+" {
				stack = append(stack, add{left, right})
			} else {
				stack = append(stack, sub{left, right})
			}
		default:
			n, err := strconv.Atoi(tok)
			if err != nil {
				return nil, fmt.Errorf("invalid token %q", tok)
			}
			stack = append(stack, number{n})
		}
	}
	if len(stack) != 1 {
		return nil, fmt.Errorf("expression has leftover operands")
	}
	return stack[0], nil
}
