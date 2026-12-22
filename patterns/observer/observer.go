package observer

// Observer is notified when the subject changes.
type Observer interface {
	Update()
	State() string
	Name() string
}

// Subject holds observers.
type Subject interface {
	Attach(o Observer)
	Detach(o Observer)
	Notify()
}

type ConcreteSubject struct {
	state     string
	observers []Observer
}

func (s *ConcreteSubject) SetState(state string) {
	s.state = state
	s.Notify()
}

func (s *ConcreteSubject) State() string { return s.state }

func (s *ConcreteSubject) Attach(o Observer) {
	s.observers = append(s.observers, o)
}

func (s *ConcreteSubject) Detach(o Observer) {
	out := s.observers[:0]
	for _, cur := range s.observers {
		if cur != o {
			out = append(out, cur)
		}
	}
	s.observers = out
}

func (s *ConcreteSubject) Notify() {
	for _, o := range s.observers {
		o.Update()
	}
}

type ConcreteObserver struct {
	name    string
	state   string
	subject *ConcreteSubject
}

func NewObserver(name string, s *ConcreteSubject) *ConcreteObserver {
	return &ConcreteObserver{name: name, subject: s}
}

func (o *ConcreteObserver) Update() {
	if o.subject != nil {
		o.state = o.subject.State()
	}
}

func (o *ConcreteObserver) State() string { return o.state }
func (o *ConcreteObserver) Name() string  { return o.name }
