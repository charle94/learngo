package strategy

import (
	"errors"
	"math"
)

var (
	ErrNeedDiscount = errors.New("discount strategy needs a rate")
	ErrNeedReturn   = errors.New("return strategy needs a threshold and a rebate")
	ErrUnknown      = errors.New("unknown cash strategy")
)

// Cash computes the amount due.
type Cash interface {
	Accept(money float64) float64
}

type Normal struct{}

func (Normal) Accept(money float64) float64 { return money }

type Discount struct {
	Rate float64
}

func (d Discount) Accept(money float64) float64 { return d.Rate * money }

// Return subtracts Rebate for every full Threshold spent.
type Return struct {
	Threshold float64
	Rebate    float64
}

func (r Return) Accept(money float64) float64 {
	if r.Threshold <= 0 || money < r.Threshold {
		return money
	}
	return money - math.Floor(money/r.Threshold)*r.Rebate
}

type Context struct {
	cash Cash
}

func New(name string, data ...float64) (Context, error) {
	switch name {
	case "normal":
		return Context{cash: Normal{}}, nil
	case "discount":
		if len(data) < 1 {
			return Context{}, ErrNeedDiscount
		}
		return Context{cash: Discount{Rate: data[0]}}, nil
	case "return":
		if len(data) < 2 {
			return Context{}, ErrNeedReturn
		}
		return Context{cash: Return{Threshold: data[0], Rebate: data[1]}}, nil
	default:
		return Context{}, ErrUnknown
	}
}

func (c Context) Result(money float64) float64 {
	if c.cash == nil {
		return money
	}
	return c.cash.Accept(money)
}
