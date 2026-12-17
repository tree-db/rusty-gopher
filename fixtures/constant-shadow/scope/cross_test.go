package scope_test

import (
	source "example.invalid/constant-shadow/scope"
	"testing"
)

const Public = 31

func foreignScope(Public int) int { return Public }

func TestCrossPackage(t *testing.T) {
	if foreignScope(12) != 12 || Public != 31 || source.Public != 23 || source.Parameter(source.Public) != 23 {
		t.Fatal("test package and imported declarations must keep distinct identities")
	}
}
