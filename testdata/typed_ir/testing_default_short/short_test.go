package unit

import "testing"

var initialized = initialValue()

func initialValue() int {
	return 3
}

func init() {
	initialized += 4
}

func shortProfile() bool {
	return testing.Short()
}

func TestDefaultShort(t *testing.T) {
	if initialized != 7 {
		t.Error("package initialization was not complete")
	}
	if testing.Short() || shortProfile() {
		t.Error("ordinary test profile unexpectedly selected short mode")
	}
	t.Run("child", func(child *testing.T) {
		if shortProfile() {
			child.Error("child unexpectedly selected short mode")
		}
	})
}
