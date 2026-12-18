package fields

import "testing"

func TestRead(t *testing.T) {
	if Mark() != 818200 {
		t.Fatal("live record fields, independent snapshots and aliases")
	}
	if Through() != 6 || PublicRead() != 42 {
		t.Fatal("fallback")
	}
	s := explicitOnly{x: 3}
	s.tick()
	if NoWitness(&s) != 4 {
		t.Fatal("test method call cannot widen production policy")
	}
}
