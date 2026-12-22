package memento

// Memento stores an originator snapshot. The state field is unexported
// so only this package can read it.
type Memento struct {
	state string
}

type Originator struct {
	State string
}

func (o *Originator) Save() Memento {
	return Memento{state: o.State}
}

func (o *Originator) Restore(m Memento) {
	o.State = m.state
}

func (o *Originator) Show() string {
	return o.State
}

// Caretaker keeps a saved memento.
type Caretaker struct {
	m Memento
}

func (c *Caretaker) Keep(m Memento) { c.m = m }

func (c *Caretaker) Memento() Memento { return c.m }
