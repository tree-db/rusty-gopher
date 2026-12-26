package compiler

import "testing"

// A distinct maintained scalar-storage runtime case. The source
// identity test independently proves nominal IDs; this case observes
// ordinary record values, copies and mutations, not reflection or
// nominal identity inferred from equal physical layouts.
func TestTypedIRLocalGenericRecordScalarStorageRuntime(t *testing.T){
    const source = `package main

func summarize[A ~int | ~uint16](seed A, delta int) (int, int, int, int, int) {
    type Stamp[B any] struct { outer A; inner B }
    type Other[B any] struct { outer A; inner B }
    type Phantom[B any] struct { count int }

    original := Stamp[A]{outer:seed, inner:seed}
    saved := original
    integer := Stamp[int]{outer:seed, inner:11}
    small := Stamp[uint16]{outer:seed, inner:13}
    other := Other[A]{outer:seed, inner:seed}
    ghost := Phantom[A]{count:int(seed)}
    ghostInt := Phantom[int]{count:delta}

    original.outer = original.outer + A(delta)
    original.inner = original.inner + A(2*delta)
    return int(original.outer), int(saved.outer), int(original.inner), int(saved.inner),
        integer.inner + int(small.inner) + int(other.inner) + ghost.count + ghostInt.count
}

func main() {
    a,b,c,d,e := summarize[int](3,2)
    if a==5 && b==3 && c==7 && d==3 && e==32 {
        println("int-first",a,b,c,d,e)
    }
    a,b,c,d,e = summarize[uint16](5,3)
    if a==8 && b==5 && c==11 && d==5 && e==37 {
        println("uint16",a,b,c,d,e)
    }
    a,b,c,d,e = summarize[int](8,1)
    if a==9 && b==8 && c==10 && d==8 && e==41 {
        println("int-repeat",a,b,c,d,e)
    }
}
`
    // The existing pinned ordinary production comparison requires
    // three successful native rows (each authored guard above checks
    // all five expected values), then matches the entire stdout/stderr
    // from independently generated Go-free Rust debug and release.
    typedIRNumericProductionParity(t,"example.test/localgenericstorageparity",source,3)
}
