package abstractfactory

import "testing"

func TestFactories(t *testing.T) {
	cases := []struct {
		name    string
		factory Factory
	}{
		{"sql", SQLFactory{}},
		{"access", AccessFactory{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := tc.factory.CreateUser()
			d := tc.factory.CreateDepartment()
			if u.Get() != 0 || d.Get() != 0 {
				t.Fatal("new records should start at 0")
			}
			u.Insert(7)
			d.Insert(3)
			if u.Get() != 7 {
				t.Fatalf("user Get = %d, want 7", u.Get())
			}
			if d.Get() != 3 {
				t.Fatalf("department Get = %d, want 3", d.Get())
			}
		})
	}
}
