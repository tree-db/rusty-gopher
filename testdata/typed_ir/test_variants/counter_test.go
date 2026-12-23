package counter

import "testing"

func TestOriginalStorage(t *testing.T) {
	if Value() != 6 { t.Fail() }
	if Advance() != 7 { t.Fail() }
	if t.Name() != "TestOriginalStorage" { t.Fail() }
}
