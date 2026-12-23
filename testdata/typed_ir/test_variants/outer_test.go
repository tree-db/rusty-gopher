package counter_test

import (
	"testing"
	"example.test/generic-test-harness"
)

func TestExternalStorage(t *testing.T) {
	if counter.Value() != 7 { t.Fail() }
	if !t.Run("child one", func(child *testing.T) {
		if child.Name() != "TestExternalStorage/child_one" { child.Fail() }
		if counter.Advance() != 8 { child.Fail() }
	}) { t.Fail() }
	if counter.Value() != 8 { t.Fail() }
}
