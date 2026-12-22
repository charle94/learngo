package composite

import "fmt"

// Component is either a leaf department or a composite company.
type Component interface {
	Name() string
	Add(c Component) error
	Remove(name string) error
	Display(depth int) []string
	Duty() []string
}

type Company struct {
	name     string
	children map[string]Component
}

func NewCompany(name string) *Company {
	return &Company{name: name, children: make(map[string]Component)}
}

func (c *Company) Name() string { return c.name }

func (c *Company) Add(child Component) error {
	if child == nil {
		return fmt.Errorf("nil child")
	}
	c.children[child.Name()] = child
	return nil
}

func (c *Company) Remove(name string) error {
	if _, ok := c.children[name]; !ok {
		return fmt.Errorf("no child named %s", name)
	}
	delete(c.children, name)
	return nil
}

func (c *Company) Display(depth int) []string {
	out := []string{indent(depth) + c.name}
	for _, child := range c.children {
		out = append(out, child.Display(depth+1)...)
	}
	return out
}

func (c *Company) Duty() []string {
	var out []string
	for _, child := range c.children {
		out = append(out, child.Duty()...)
	}
	return out
}

type HRDepartment struct {
	name string
}

func NewHR(name string) *HRDepartment { return &HRDepartment{name: name} }

func (h *HRDepartment) Name() string { return h.name }

func (h *HRDepartment) Add(Component) error {
	return fmt.Errorf("leaf %s cannot add children", h.name)
}

func (h *HRDepartment) Remove(string) error {
	return fmt.Errorf("leaf %s cannot remove children", h.name)
}

func (h *HRDepartment) Display(depth int) []string {
	return []string{indent(depth) + h.name}
}

func (h *HRDepartment) Duty() []string {
	return []string{h.name + ": recruit and train"}
}

func indent(depth int) string {
	s := ""
	for i := 0; i < depth; i++ {
		s += "-"
	}
	return s
}
