package simplefactory

import (
	"errors"
	"fmt"
)

var (
	ErrUnknownOp = errors.New("unknown operation")
	ErrNoData    = errors.New("operation needs at least one operand")
	ErrDivZero   = errors.New("division by zero")
)

// Operation computes a result from its operands.
type Operation interface {
	Result() (float64, error)
}

type numbers struct {
	data []float64
}

type Add struct{ numbers }
type Sub struct{ numbers }
type Mul struct{ numbers }
type Div struct{ numbers }

func (a Add) Result() (float64, error) {
	var sum float64
	for _, v := range a.data {
		sum += v
	}
	return sum, nil
}

func (s Sub) Result() (float64, error) {
	if len(s.data) == 0 {
		return 0, ErrNoData
	}
	result := s.data[0]
	for _, v := range s.data[1:] {
		result -= v
	}
	return result, nil
}

func (m Mul) Result() (float64, error) {
	result := 1.0
	for _, v := range m.data {
		result *= v
	}
	return result, nil
}

func (d Div) Result() (float64, error) {
	if len(d.data) == 0 {
		return 0, ErrNoData
	}
	result := d.data[0]
	for _, v := range d.data[1:] {
		if v == 0 {
			return 0, ErrDivZero
		}
		result /= v
	}
	return result, nil
}

// New returns an Operation for name: "+", "-", "*", or "/".
func New(name string, data ...float64) (Operation, error) {
	switch name {
	case "+", "add":
		return Add{numbers{data}}, nil
	case "-", "sub":
		return Sub{numbers{data}}, nil
	case "*", "mul":
		return Mul{numbers{data}}, nil
	case "/", "div":
		return Div{numbers{data}}, nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownOp, name)
	}
}

var registry = map[string]func(...float64) Operation{}

func Register(name string, f func(...float64) Operation) {
	registry[name] = f
}

func NewRegistered(name string, data ...float64) (Operation, error) {
	f, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownOp, name)
	}
	return f(data...), nil
}

func init() {
	Register("+", func(data ...float64) Operation { return Add{numbers{data}} })
	Register("-", func(data ...float64) Operation { return Sub{numbers{data}} })
	Register("*", func(data ...float64) Operation { return Mul{numbers{data}} })
	Register("/", func(data ...float64) Operation { return Div{numbers{data}} })
}
