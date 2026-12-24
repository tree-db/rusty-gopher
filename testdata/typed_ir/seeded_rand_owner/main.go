package main

import "math/rand"

func main() {
	source := rand.NewSource(-12)
	alias := source
	source64 := alias.(rand.Source64)
	first := rand.New(source)
	second := rand.New(source64)
	pointerAlias := first

	referenceSource := rand.NewSource(-12)
	reference64 := referenceSource.(rand.Source64)
	reference := rand.New(referenceSource)

	println(source == alias, source == referenceSource)
	println(first == pointerAlias, first == second)
	println(first.Uint64(), reference.Uint64())
	println(second.Intn(17), reference.Intn(17))
	println(source.Int63(), referenceSource.Int63())
	println(source64.Uint64(), reference64.Uint64())
	println(first.Int63n(11), reference.Int63n(11))
	first.Uint64() // discarded result must still consume the actual word
	reference.Uint64()
	println(second.Intn(32), reference.Intn(32))

	alias.Seed(5) // same source; existing wrappers keep the owner
	referenceSource.Seed(5)
	println(first.Uint64(), reference.Uint64())
	println(second.Int63n(19), reference.Int63n(19))

	second.Seed(21)
	reference.Seed(21)
	println(first.Intn(37), reference.Intn(37))
	println(source64.Uint64(), reference64.Uint64())
}
