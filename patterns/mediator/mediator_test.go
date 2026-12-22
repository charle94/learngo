package mediator

import (
	"reflect"
	"testing"
)

func TestChatRoom(t *testing.T) {
	room := NewChatRoom()
	a := NewUser("ming", room)
	b := NewUser("li", room)
	c := NewUser("hua", room)
	room.Add(a)
	room.Add(b)
	room.Add(c)

	a.Send("hello")
	b.Send("who is hua")

	if got := a.Inbox(); !reflect.DeepEqual(got, []string{"who is hua"}) {
		t.Fatalf("ming inbox = %v", got)
	}
	if got := b.Inbox(); !reflect.DeepEqual(got, []string{"hello"}) {
		t.Fatalf("li inbox = %v", got)
	}
	if got := c.Inbox(); !reflect.DeepEqual(got, []string{"hello", "who is hua"}) {
		t.Fatalf("hua inbox = %v", got)
	}
}
