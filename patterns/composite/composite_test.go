package composite

import "testing"

func TestComposite(t *testing.T) {
	root := NewCompany("hq")
	if err := root.Add(NewHR("hq hr")); err != nil {
		t.Fatal(err)
	}
	east := NewCompany("east")
	if err := east.Add(NewHR("east hr")); err != nil {
		t.Fatal(err)
	}
	office := NewCompany("zhejiang")
	if err := east.Add(office); err != nil {
		t.Fatal(err)
	}
	if err := root.Add(east); err != nil {
		t.Fatal(err)
	}

	duties := root.Duty()
	if len(duties) != 2 {
		t.Fatalf("Duty count = %d, want 2: %v", len(duties), duties)
	}

	if err := root.Add(nil); err == nil {
		t.Fatal("Add(nil) succeeded")
	}
	if err := NewHR("leaf").Add(NewHR("x")); err == nil {
		t.Fatal("leaf Add succeeded")
	}
	if err := root.Remove("missing"); err == nil {
		t.Fatal("Remove missing succeeded")
	}
	if err := east.Remove("zhejiang"); err != nil {
		t.Fatal(err)
	}
}

func TestDisplayIncludesRoot(t *testing.T) {
	root := NewCompany("hq")
	lines := root.Display(0)
	if len(lines) != 1 || lines[0] != "hq" {
		t.Fatalf("Display = %v", lines)
	}
}
