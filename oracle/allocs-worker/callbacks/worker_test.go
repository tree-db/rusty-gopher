package callbacks

import (
	"runtime"
	"testing"
)

func TestWorkerNormal(t *testing.T) {
	defer func() {
		if got := recover(); got != nil {
			payload := got.(string)
			restored := runtime.GOMAXPROCS(0)
			t.Errorf("unexpected panic=%s restored=%d", payload, restored)
		}
	}()
	before := runtime.GOMAXPROCS(0)
	inside := 0
	calls := 0
	average := testing.AllocsPerRun(4, func() {
		inside = runtime.GOMAXPROCS(0)
		calls++
		if inside != 1 {
			panic("normal callback ran outside one worker")
		}
	})
	after := runtime.GOMAXPROCS(0)
	if inside != 1 || before != after || calls != 5 || average != 0 {
		t.Errorf("normal workers=%d/%d/%d calls=%d average=%.0f", before, inside, after, calls, average)
	}
	t.Logf("normal workers=%d/%d/%d calls=%d average=%.0f", before, inside, after, calls, average)
}

func TestWorkerPanic(t *testing.T) {
	defer func() {
		if got := recover(); got != nil {
			payload := got.(string)
			restored := runtime.GOMAXPROCS(0)
			subsequent := runtime.GOMAXPROCS(0)
			t.Logf("panic payload=%s restored=%d subsequent=%d", payload, restored, subsequent)
		}
	}()
	before := runtime.GOMAXPROCS(0)
	t.Logf("panic before=%d", before)
	calls := 0
	_ = testing.AllocsPerRun(4, func() {
		inside := runtime.GOMAXPROCS(0)
		calls++
		if inside != 1 {
			panic("panic callback ran outside one worker")
		}
		if calls == 3 {
			panic("worker literal")
		}
	})
	t.Errorf("panic callback returned")
}
