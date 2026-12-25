package desk

func Probe() {
	a := &panel{values: [2]uint32{10, 20}}
	b := &panel{values: [2]uint32{40, 50}}
	left, right := hold(a), hold(b)
	orig, origOK := left.full.(*panel)
	println("retained", left.writeOK, left.sizeOK, left.richOK, left.current.At(0), left.extent.Size(),
		any(left.current) == any(left.change), any(left.current) == any(left.full),
		any(left.current) == any(right.current), origOK, orig == a)

	x, y := pair(left.current, left.change, 0, 17)
	u, v := pair(left.current, right.change, 0, 71)
	println("alias", x, y, u, v, a.values[0], b.values[0])

	sampled := sample(left).At(repoint(left, right.current, left.change))
	now, nowOK := left.current.(*panel)
	old, oldOK := left.full.(*panel)
	println("sample", sampled, left.current.At(1), left.full.At(1), a.values[1], b.values[1],
		nowOK, now == b, oldOK, old == a,
		any(left.current) == any(left.change), any(left.current) == any(right.current))

	disabled := holdWithGate(a, false)
	check, found := disabled.current.(rich)
	println("gate", disabled.writeOK, disabled.sizeOK, disabled.richOK,
		disabled.full == nil, found, any(check) == any(disabled.change), disabled.current.At(0))

	var weak *panel
	var typed reader = weak
	var none reader
	typedHeld := hold(typed)
	noneHeld := hold(none)
	typedPtr, typedOK := typedHeld.full.(*panel)
	noneWriter, noneOK := none.(writer)
	println("nil", typed == nil, typedHeld.change == nil, typedHeld.full == nil, typedOK, typedPtr == nil,
		typedHeld.current.At(0), typedHeld.extent.Size(), any(typed) == any(typedHeld.full),
		noneHeld.current == nil, noneHeld.change == nil, noneOK, noneWriter == nil)

	one := hold(&simple{value: 91})
	missing, missingOK := one.current.(*panel)
	println("optional", one.current.At(0), one.writeOK, one.sizeOK, one.richOK,
		one.change == nil, one.extent == nil, one.full == nil, missingOK, missing == nil)
}
