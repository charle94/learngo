package decorator

import "testing"

func TestDecorator(t *testing.T) {
	p := NewPerson("xiaoming")
	shirt := NewClothes("shirt", p)
	pants := NewClothes("pants", shirt)

	cases := []struct {
		name string
		p    Person
		want string
	}{
		{"bare", p, "xiaoming"},
		{"shirt", shirt, "shirt, xiaoming"},
		{"pants over shirt", pants, "pants, shirt, xiaoming"},
		{"nil next", Clothes{item: "hat"}, "hat"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.Show(); got != tc.want {
				t.Fatalf("Show = %q, want %q", got, tc.want)
			}
		})
	}
}
