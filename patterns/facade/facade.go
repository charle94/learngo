package facade

type subsystemOne struct{}

func (subsystemOne) MethodOne() string { return "one" }

type subsystemTwo struct{}

func (subsystemTwo) MethodTwo() string { return "two" }

type subsystemThree struct{}

func (subsystemThree) MethodThree() string { return "three" }

// Facade hides the three subsystems behind two methods.
type Facade struct {
	one   subsystemOne
	two   subsystemTwo
	three subsystemThree
}

func New() Facade { return Facade{} }

func (f Facade) MethodA() string {
	return f.one.MethodOne() + "+" + f.two.MethodTwo()
}

func (f Facade) MethodB() string {
	return f.three.MethodThree()
}
