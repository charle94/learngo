package command

// Command is a request that can be executed later.
type Command interface {
	Execute() string
}

type Receiver interface {
	Action() string
}

type concreteReceiver struct{}

func (concreteReceiver) Action() string { return "execute request" }

type grillReceiver struct{}

func (grillReceiver) Action() string { return "grill" }

type concreteCommand struct {
	r Receiver
}

func NewCommand(r Receiver) Command {
	return concreteCommand{r: r}
}

func NewRequestCommand() Command { return NewCommand(concreteReceiver{}) }
func NewGrillCommand() Command   { return NewCommand(grillReceiver{}) }

func (c concreteCommand) Execute() string {
	if c.r == nil {
		return ""
	}
	return c.r.Action()
}

// Invoker queues commands and runs them in order.
type Invoker struct {
	cmds []Command
}

func (i *Invoker) Add(c Command) {
	i.cmds = append(i.cmds, c)
}

func (i *Invoker) Execute() []string {
	out := make([]string, 0, len(i.cmds))
	for _, c := range i.cmds {
		out = append(out, c.Execute())
	}
	return out
}
