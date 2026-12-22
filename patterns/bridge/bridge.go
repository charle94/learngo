package bridge

import "errors"

var ErrNoSoftware = errors.New("phone has no software installed")

// Software is the implementation side of the bridge.
type Software interface {
	Run() string
}

// Phone is the abstraction side of the bridge.
type Phone interface {
	SetSoftware(s Software)
	Run() (string, error)
}

type Game struct{}

func (Game) Run() string { return "game" }

type AddressBook struct{}

func (AddressBook) Run() string { return "address book" }

type Nokia struct {
	soft Software
}

func (n *Nokia) SetSoftware(s Software) { n.soft = s }

func (n *Nokia) Run() (string, error) {
	if n.soft == nil {
		return "", ErrNoSoftware
	}
	return "nokia: " + n.soft.Run(), nil
}

type Motorola struct {
	soft Software
}

func (m *Motorola) SetSoftware(s Software) { m.soft = s }

func (m *Motorola) Run() (string, error) {
	if m.soft == nil {
		return "", ErrNoSoftware
	}
	return "motorola: " + m.soft.Run(), nil
}
