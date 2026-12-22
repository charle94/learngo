package state

import "testing"

func TestWorkStates(t *testing.T) {
	w := NewWork()
	cases := []struct {
		hour     int
		finished bool
		want     string
	}{
		{9, false, "morning: working well"},
		{13, false, "afternoon: still energetic"},
		{17, false, "overtime at 17"},
		{19, false, "overtime at 19"},
		{19, true, "work done"},
	}
	for _, tc := range cases {
		w.Finished = tc.finished
		if got := w.Time(tc.hour); got != tc.want {
			t.Fatalf("Time(%d) finished=%v = %q, want %q", tc.hour, tc.finished, got, tc.want)
		}
	}
}
