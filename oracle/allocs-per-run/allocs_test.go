package allocs

import "testing"

func TestAllocationCost(t *testing.T) {
	n := 4
	calls := 0
	var kept *int64
	warm := testing.AllocsPerRun(n, func() {
		calls++
		if calls == 1 {
			kept = makeCell(int64(calls + 64))
		}
	})
	if warm != 0 || calls != 5 || *kept != 65 {
		t.Errorf("warm=%v calls=%d kept=%d", warm, calls, *kept)
	}
	calls = 0
	measured := testing.AllocsPerRun(n, func() {
		calls++
		kept = makeCell(int64(calls + 64))
		if calls == 2 {
			kept = makeCell(120)
		}
	})
	if measured != 1 || calls != 5 || *kept != 69 {
		t.Errorf("measured=%v calls=%d kept=%d", measured, calls, *kept)
	}
	t.Logf("warm=%.0f measured=%.0f calls=%d kept=%d", warm, measured, calls, *kept)
}

func TestAlternateRunCount(t *testing.T) {
	runs := 3
	calls := 0
	var kept *int64
	average := testing.AllocsPerRun(runs, func() {
		calls++
		if calls > 1 {
			kept = makeCell(int64(calls))
		}
	})
	if average != 1 || calls != 4 || *kept != 4 {
		t.Errorf("measured=%v calls=%d kept=%d", average, calls, *kept)
	}
	t.Logf("measured=%.0f calls=%d kept=%d", average, calls, *kept)
}

func TestByteConversionCopies(t *testing.T) {
	left := []byte("日本語")
	right := []byte("日本語")
	alias := left
	left[0] = 7
	if alias[0] != 7 || right[0] != 230 {
		t.Errorf("alias=%d separate=%d", alias[0], right[0])
	}
}
