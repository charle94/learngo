package decorator

// Person can describe what they are wearing.
type Person interface {
	Show() string
}

type person struct {
	name string
}

func NewPerson(name string) Person {
	return person{name: name}
}

func (p person) Show() string { return p.name }

// Clothes wraps a Person and adds one garment.
type Clothes struct {
	item string
	next Person
}

func NewClothes(item string, next Person) Clothes {
	return Clothes{item: item, next: next}
}

func (c Clothes) Show() string {
	if c.next == nil {
		return c.item
	}
	return c.item + ", " + c.next.Show()
}
