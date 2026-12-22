package embedding

import "testing"

func TestStudentHello(t *testing.T) {
	s := NewStudent()
	if got := s.Hello(); got != "student" {
		t.Fatalf("Hello() = %q, want %q", got, "student")
	}

	h := Human{Say: "hi"}
	if got := h.Hello(); got != "hi" {
		t.Fatalf("Human.Hello() = %q, want %q", got, "hi")
	}
}
