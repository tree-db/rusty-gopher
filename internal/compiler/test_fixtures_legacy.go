//go:build !go1.24

package compiler

func (c *Compiler) loadTestFixtures(_ string, _ string) {
	fail("test-fixtures", "fixture snapshots require Go 1.24 or later")
}
