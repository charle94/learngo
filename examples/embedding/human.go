package embedding

// Speaker is a small interface used to show embedding.
type Speaker interface {
	Hello() string
}

type Human struct {
	Say string
}

func (h Human) Hello() string {
	return h.Say
}

type Student struct {
	Human
}

func NewStudent() Speaker {
	return Student{Human: Human{Say: "student"}}
}
