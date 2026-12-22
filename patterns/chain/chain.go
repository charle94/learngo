package chain

// Handler processes a request or forwards it to the next handler.
type Handler interface {
	SetNext(h Handler)
	Handle(choice int) string
}

type handler1 struct {
	next Handler
}

func NewHandler1() Handler { return &handler1{} }

func (h *handler1) SetNext(next Handler) { h.next = next }

func (h *handler1) Handle(choice int) string {
	if choice > 0 && choice < 10 {
		return "handler1"
	}
	if h.next != nil {
		return h.next.Handle(choice)
	}
	return ""
}

type handler2 struct {
	next Handler
}

func NewHandler2() Handler { return &handler2{} }

func (h *handler2) SetNext(next Handler) { h.next = next }

func (h *handler2) Handle(choice int) string {
	if choice > 10 && choice < 20 {
		return "handler2"
	}
	if h.next != nil {
		return h.next.Handle(choice)
	}
	return ""
}
