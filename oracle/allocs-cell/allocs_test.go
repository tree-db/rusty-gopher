package cellsink

import "testing"

func TestPackageSink(t *testing.T) {
	calls := 0
	average := testing.AllocsPerRun(4, func() {
		calls++
		sink = makeCell(int64(calls + 64))
		if calls == 2 {
			sink = makeCell(120)
		}
	})
	if calls != 5 || average != 1 || *sink != 69 {
		t.Fatalf("calls=%d average=%.0f sink=%d", calls, average, *sink)
	}
	t.Logf("calls=%d average=%.0f sink=%d", calls, average, *sink)
}
