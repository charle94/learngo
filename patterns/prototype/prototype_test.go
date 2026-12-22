package prototype

import "testing"

func TestClone(t *testing.T) {
	orig := Profile{Name: "x", Age: 20, WorkYear: 1, Company: "acme"}
	clone := orig.Clone()
	clone.Name = "y"
	orig.Name = "z"

	if orig.Name != "z" {
		t.Fatalf("orig.Name = %q, want z", orig.Name)
	}
	if clone.Name != "y" {
		t.Fatalf("clone.Name = %q, want y", clone.Name)
	}
	if clone.Age != 20 || clone.Company != "acme" {
		t.Fatalf("clone lost fields: %+v", clone)
	}
}
