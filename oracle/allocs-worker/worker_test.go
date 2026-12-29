package workersetting

import (
	"runtime"
	"testing"
)

func TestWorkerSetting(t *testing.T) {
	if got := runtime.GOMAXPROCS(0); got != 3 {
		t.Errorf("worker setting=%d", got)
	}
	t.Logf("worker setting=%d", runtime.GOMAXPROCS(0))
}
