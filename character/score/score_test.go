package score

import "testing"

func TestModifier(t *testing.T) {
	cases := map[int]int{1: -5, 3: -4, 8: -1, 9: -1, 10: 0, 11: 0, 15: 2, 20: 5, 30: 10}
	for s, want := range cases {
		got, err := Modifier(s)
		if err != nil || got != want {
			t.Errorf("Modifier(%d) = %d, %v; want %d", s, got, err, want)
		}
	}
	for _, s := range []int{0, 31} {
		if _, err := Modifier(s); err == nil {
			t.Errorf("Modifier(%d) should fail", s)
		}
	}
	if ModifierString(0) != "" || ModifierString(14) != "+2" || ModifierString(8) != "-1" {
		t.Error("ModifierString formatting is wrong")
	}
}
