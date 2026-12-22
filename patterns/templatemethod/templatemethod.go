package templatemethod

// Template defines the steps of an algorithm. Run fills in the sequence.
type Template interface {
	StepA() string
	StepB() string
}

func Run(t Template) []string {
	return []string{t.StepA(), t.StepB(), "template done"}
}

type Base struct{}

func (Base) StepA() string { return "base A" }
func (Base) StepB() string { return "base B" }

type VariantA struct {
	Base
}

func (VariantA) StepA() string { return "variant A step A" }
func (VariantA) StepB() string { return "variant A step B" }
