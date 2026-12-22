package factory

// Worker can sweep and wash.
type Worker interface {
	Kind() string
	Sweep() string
	Wash() string
}

type Undergraduate struct{}

func (Undergraduate) Kind() string  { return "undergraduate" }
func (Undergraduate) Sweep() string { return "undergraduate sweep" }
func (Undergraduate) Wash() string  { return "undergraduate wash" }

type Volunteer struct{}

func (Volunteer) Kind() string  { return "volunteer" }
func (Volunteer) Sweep() string { return "volunteer sweep" }
func (Volunteer) Wash() string  { return "volunteer wash" }

// Factory creates one kind of Worker. The caller picks the factory.
type Factory interface {
	Create() Worker
}

type UndergraduateFactory struct{}

func (UndergraduateFactory) Create() Worker { return Undergraduate{} }

type VolunteerFactory struct{}

func (VolunteerFactory) Create() Worker { return Volunteer{} }
