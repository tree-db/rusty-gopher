package main

import "sync/atomic"

type meter struct{ atomic.Int64 }
type meterRoute struct{ *meter }

type flagHolder struct{ *atomic.Bool }
type flagRoute struct{ *flagHolder }

func main() {
	var value meter
	value.Store(3)
	retained := value.Add
	next := retained(4)
	println(next, value.Load())

	var first, second meter
	first.Store(10)
	second.Store(20)
	route := meterRoute{&first}
	add := (route.Add)
	route.meter = &second
	next = add(2)
	println(next, first.Load(), (route.Load)())

	var firstFlag, secondFlag atomic.Bool
	firstFlag.Store(true)
	holder := flagHolder{&firstFlag}
	through := flagRoute{&holder}
	swap := through.Swap
	holder.Bool = &secondFlag
	old := swap(false)
	println(old, firstFlag.Load(), through.Load())
	through.Store(true)
	println(through.Load(), secondFlag.Load())
}
