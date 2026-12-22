package templatemethod

import (
	"reflect"
	"testing"
)

func TestRun(t *testing.T) {
	cases := []struct {
		name string
		tmpl Template
		want []string
	}{
		{"base", Base{}, []string{"base A", "base B", "template done"}},
		{"variant", VariantA{}, []string{"variant A step A", "variant A step B", "template done"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Run(tc.tmpl); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Run = %v, want %v", got, tc.want)
			}
		})
	}
}
