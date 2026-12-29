package cores

import "testing"

func TestARunTakesFourCoresOnlyWhenTheyAreToSpare(t *testing.T) {
	for _, each := range []struct {
		when    string
		cores   int
		load    float64
		limited bool
		want    int
	}{
		{"a quiet computer", 12, 1.5, false, 4},
		{"a busy one", 12, 9, false, 2},
		{"one asked for far more than it has", 12, 300, false, 2},
		{"a container with little memory", 12, 0, true, 2},
		{"a single core", 1, 0, false, 1},
	} {
		if got := sparedOf(each.cores, each.load, each.limited); got != each.want {
			t.Errorf("%s: %d cores, not %d", each.when, got, each.want)
		}
	}
}
