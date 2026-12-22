package state

import "fmt"

// State decides how Work behaves at a given hour.
type State interface {
	Write(w *Work) string
}

type Work struct {
	Hour     int
	Finished bool
	current  State
}

func NewWork() *Work {
	return &Work{current: forenoon{}}
}

func (w *Work) Time(hour int) string {
	w.Hour = hour
	return w.current.Write(w)
}

func (w *Work) setState(s State) { w.current = s }

type forenoon struct{}

func (forenoon) Write(w *Work) string {
	if w.Hour < 12 {
		return "morning: working well"
	}
	w.setState(afternoon{})
	return w.current.Write(w)
}

type afternoon struct{}

func (afternoon) Write(w *Work) string {
	if w.Hour < 17 {
		return "afternoon: still energetic"
	}
	w.setState(evening{})
	return w.current.Write(w)
}

type evening struct{}

func (evening) Write(w *Work) string {
	if w.Finished {
		return "work done"
	}
	return fmt.Sprintf("overtime at %d", w.Hour)
}
