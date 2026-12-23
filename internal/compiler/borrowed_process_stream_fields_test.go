package compiler

import "testing"

const borrowedProcessFieldShape = `package cmd
import (
	standardIO "io"
	process "os"
)
type streams struct {
	in standardIO.Reader
	out standardIO.Writer
	diagnostic standardIO.Writer
}
type sameShape interface { Read([]byte) (int, error) }
type other struct {
	reader sameShape
	asFile *process.File
	writer standardIO.Writer
}
func makeStreams() *streams {
	return (&streams{in: (process.Stdin), out: process.Stdout, diagnostic: process.Stderr})
}
func checks() {
	_ = process.Stdin
	_ = &other{reader:process.Stdin, asFile:process.Stdin, writer:process.Stdin}
	_ = streams{in:process.Stdin}
}
`

func TestBorrowedProcessFieldRolesUseExactTypedObjects(t *testing.T) {
	_, p, file, _ := checkedLocalContextTest(t, borrowedProcessFieldShape)
	proofs := borrowedProcessFieldUses(p, file)
	if len(proofs) != 3 {
		t.Fatalf("want only three typed private addressable stream fields; got %d", len(proofs))
	}
	roles := map[borrowedProcessFileRole]string{
		borrowedProcessStdin: "in",
		borrowedProcessStdout: "out",
		borrowedProcessStderr: "diagnostic",
	}
	var qualifiers = map[string]bool{}
	for _, proof := range proofs {
		if proof.field.Name() != roles[proof.role] || proof.owner.Obj().Name() != "streams" {
			t.Fatalf("wrong nominal stream role: %v -> %v", proof.value, proof.field)
		}
		qualifiers[proof.qualifier.Name()] = true
		delete(roles, proof.role)
	}
	if len(roles) != 0 || len(qualifiers) != 1 || !qualifiers["process"] {
		t.Fatal("missing stream roles from the actual aliased os binding")
	}
}
