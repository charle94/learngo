package mediator

// Mediator routes messages between colleagues.
type Mediator interface {
	Add(c Colleague)
	Send(message string, from Colleague)
}

// Colleague can receive a notification.
type Colleague interface {
	Name() string
	Notify(message string)
}

type User struct {
	name     string
	mediator Mediator
	inbox    []string
}

func NewUser(name string, m Mediator) *User {
	return &User{name: name, mediator: m}
}

func (u *User) Name() string { return u.name }

func (u *User) Notify(message string) {
	u.inbox = append(u.inbox, message)
}

func (u *User) Inbox() []string {
	return append([]string(nil), u.inbox...)
}

func (u *User) Send(message string) {
	if u.mediator != nil {
		u.mediator.Send(message, u)
	}
}

type ChatRoom struct {
	members map[string]Colleague
}

func NewChatRoom() *ChatRoom {
	return &ChatRoom{members: make(map[string]Colleague)}
}

func (c *ChatRoom) Add(col Colleague) {
	c.members[col.Name()] = col
}

func (c *ChatRoom) Send(message string, from Colleague) {
	for _, m := range c.members {
		if m != from {
			m.Notify(message)
		}
	}
}
