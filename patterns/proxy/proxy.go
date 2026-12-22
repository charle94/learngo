package proxy

// Gift is the subject interface.
type Gift interface {
	GiveDolls() string
	GiveFlowers() string
}

type Pursuit struct {
	Girl string
}

func (p Pursuit) GiveDolls() string   { return p.Girl + ": dolls" }
func (p Pursuit) GiveFlowers() string { return p.Girl + ": flowers" }

// Proxy stands in for Pursuit and forwards gift calls.
type Proxy struct {
	real Pursuit
}

func NewProxy(girl string) Proxy {
	return Proxy{real: Pursuit{Girl: girl}}
}

func (p Proxy) GiveDolls() string   { return p.real.GiveDolls() }
func (p Proxy) GiveFlowers() string { return p.real.GiveFlowers() }
