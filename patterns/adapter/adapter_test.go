package adapter

import "testing"

func TestPlayers(t *testing.T) {
	cases := []struct {
		name    string
		player  Player
		attack  string
		defense string
	}{
		{"forward", Forward{Name: "a"}, "forward attack a", "forward defense a"},
		{"center", Center{Name: "b"}, "center attack b", "center defense b"},
		{"translator", Translator{ForeignCenter{Name: "yao"}}, "foreign strike yao", "foreign guard yao"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.player.Attack(); got != tc.attack {
				t.Fatalf("Attack = %q, want %q", got, tc.attack)
			}
			if got := tc.player.Defense(); got != tc.defense {
				t.Fatalf("Defense = %q, want %q", got, tc.defense)
			}
		})
	}
}
