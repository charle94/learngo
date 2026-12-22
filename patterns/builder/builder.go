package builder

// Person is the product assembled by a Builder.
type Person struct {
	Head     string
	Body     string
	ArmLeft  string
	ArmRight string
	LegLeft  string
	LegRight string
}

// Builder constructs a Person one part at a time.
type Builder interface {
	BuildHead()
	BuildBody()
	BuildArmLeft()
	BuildArmRight()
	BuildLegLeft()
	BuildLegRight()
	Person() Person
}

type thinBuilder struct {
	p Person
}

func NewThinBuilder() Builder { return &thinBuilder{} }

func (b *thinBuilder) BuildHead()     { b.p.Head = "thin head" }
func (b *thinBuilder) BuildBody()     { b.p.Body = "thin body" }
func (b *thinBuilder) BuildArmLeft()  { b.p.ArmLeft = "thin left arm" }
func (b *thinBuilder) BuildArmRight() { b.p.ArmRight = "thin right arm" }
func (b *thinBuilder) BuildLegLeft()  { b.p.LegLeft = "thin left leg" }
func (b *thinBuilder) BuildLegRight() { b.p.LegRight = "thin right leg" }
func (b *thinBuilder) Person() Person { return b.p }

type fatBuilder struct {
	p Person
}

func NewFatBuilder() Builder { return &fatBuilder{} }

func (b *fatBuilder) BuildHead()     { b.p.Head = "fat head" }
func (b *fatBuilder) BuildBody()     { b.p.Body = "fat body" }
func (b *fatBuilder) BuildArmLeft()  { b.p.ArmLeft = "fat left arm" }
func (b *fatBuilder) BuildArmRight() { b.p.ArmRight = "fat right arm" }
func (b *fatBuilder) BuildLegLeft()  { b.p.LegLeft = "fat left leg" }
func (b *fatBuilder) BuildLegRight() { b.p.LegRight = "fat right leg" }
func (b *fatBuilder) Person() Person { return b.p }

// Director runs a builder through the same construction sequence.
type Director struct {
	b Builder
}

func (d *Director) Set(b Builder) { d.b = b }

func (d *Director) Build() Person {
	d.b.BuildHead()
	d.b.BuildBody()
	d.b.BuildArmLeft()
	d.b.BuildArmRight()
	d.b.BuildLegLeft()
	d.b.BuildLegRight()
	return d.b.Person()
}
