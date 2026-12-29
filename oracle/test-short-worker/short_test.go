package shortworker

import (
	processors "runtime"
	checks "testing"
)

func TestShortWorker(t *checks.T) {
	if checks.Short() {
		t.Skip("short run")
		t.Error("execution continued after Skip")
	}
	first, second := processors.GOMAXPROCS(0), processors.GOMAXPROCS(0)
	if first != second {
		t.Errorf("query changed the worker limit from %d to %d", first, second)
	}
	if first > 1 {
		t.Logf("worker limit %d: early return", first)
		return
	}
	t.Logf("worker limit %d: reached work", second)
}
