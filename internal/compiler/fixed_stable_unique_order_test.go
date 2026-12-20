package compiler

import "testing"

func TestBoundedStableScanEnablesNativeOrderFence(t *testing.T) {
	c := &Compiler{}
	e := Emitter{c: c}
	if e.needsNativeOrderFence() {
		t.Fatal("unrelated graphs should not gain the stable-scan fence")
	}

	// collectGenericCalls sets this after proving the bounded call, before
	// any package is emitted. Ordinary sibling checks must see it then.
	c.usesFixedStableUnique = true
	if !e.needsNativeOrderFence() {
		t.Fatal("a collected stable scan must enable ordinary order checks before emission")
	}
}
