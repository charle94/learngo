package bridge

import (
	"errors"
	"testing"
)

func TestBridge(t *testing.T) {
	cases := []struct {
		name  string
		phone Phone
		soft  Software
		want  string
	}{
		{"nokia game", &Nokia{}, Game{}, "nokia: game"},
		{"nokia contacts", &Nokia{}, AddressBook{}, "nokia: address book"},
		{"motorola game", &Motorola{}, Game{}, "motorola: game"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.phone.SetSoftware(tc.soft)
			got, err := tc.phone.Run()
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("Run = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBridgeMissingSoftware(t *testing.T) {
	_, err := (&Nokia{}).Run()
	if !errors.Is(err, ErrNoSoftware) {
		t.Fatalf("Run error = %v, want %v", err, ErrNoSoftware)
	}
}
