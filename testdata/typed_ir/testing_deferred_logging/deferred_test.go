package unit

import "testing"

func receiver(t *testing.T, effects *int) *testing.T {
	*effects = *effects*10 + 1
	return t
}

func argument(effects *int, value int) int {
	*effects = *effects*10 + 2
	return value
}

func registerLogs(t *testing.T) {
	effects := 0
	defer func() {
		if effects != 121212 {
			t.Error("deferred operands evaluated again")
		}
	}()
	defer receiver(t, &effects).Log("plain", argument(&effects, 0), "first")
	for i := 1; i <= 2; i++ {
		word := "before"
		defer receiver(t, &effects).Logf("formatted %d %q", argument(&effects, i), word)
		word = "after"
	}
	if effects != 121212 {
		t.Error("deferred operands were not sampled at registration")
	}
	t.Log("body", effects)
}

func TestDeferredLogging(t *testing.T) {
	registerLogs(t)
	t.Log("after")
}
