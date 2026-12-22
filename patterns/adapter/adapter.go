package adapter

// Player is the interface the client expects.
type Player interface {
	Attack() string
	Defense() string
}

type Forward struct {
	Name string
}

func (f Forward) Attack() string  { return "forward attack " + f.Name }
func (f Forward) Defense() string { return "forward defense " + f.Name }

type Center struct {
	Name string
}

func (c Center) Attack() string  { return "center attack " + c.Name }
func (c Center) Defense() string { return "center defense " + c.Name }

// ForeignCenter uses a different interface: Strike and Guard.
type ForeignCenter struct {
	Name string
}

func (f ForeignCenter) Strike() string { return "foreign strike " + f.Name }
func (f ForeignCenter) Guard() string  { return "foreign guard " + f.Name }

// Translator adapts ForeignCenter to Player.
type Translator struct {
	ForeignCenter
}

func (t Translator) Attack() string  { return t.Strike() }
func (t Translator) Defense() string { return t.Guard() }
