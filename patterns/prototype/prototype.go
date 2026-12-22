package prototype

// Profile is a value that can clone itself.
type Profile struct {
	Name     string
	Age      int
	WorkYear int
	Company  string
}

func (p Profile) Clone() Profile {
	return p
}
