package dice

import "testing"

func TestDieSidesAndString(t *testing.T) {
	for d, want := range map[Die]string{D6: "D6", D8: "D8", D10: "D10", D12: "D12", D20: "D20", Die(99): "Invalid", Die(-1): "Invalid"} {
		if got := d.String(); got != want {
			t.Errorf("Die(%d).String() = %q, want %q", d, got, want)
		}
	}
	if Die(99).Roll() != 0 {
		t.Error("invalid die should roll 0")
	}
}

func TestRollsStayInRange(t *testing.T) {
	for range 1000 {
		if r := D20.Roll(); r < 1 || r > 20 {
			t.Fatalf("D20 rolled %d", r)
		}
		dice, score := RollAbilityScore()
		lowest, sum := 6, 0
		for _, v := range dice {
			sum += v
			lowest = min(lowest, v)
		}
		if score != sum-lowest || score < 3 || score > 18 {
			t.Fatalf("RollAbilityScore() = %v, %d", dice, score)
		}
	}
}
