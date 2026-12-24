package main

import "sync/atomic"

type adder interface{ Add(int64) int64 }
type swapper interface{ Swap(bool) bool }

func retainAdd[T adder](receiver T) func(int64) int64 {
	return receiver.Add
}

func retainSwap[T swapper](receiver T) func(bool) bool {
	return receiver.Swap
}

type meter struct{ atomic.Int64 }
type meterPointer struct{ *atomic.Int64 }
type meterRoute struct{ *meterPointer }

type flagPointer struct{ *atomic.Bool }

func main() {
	var value meter
	value.Store(3)
	saved := retainAdd(&value)
	next := saved(4)
	println(next, value.Load())

	var first, second atomic.Int64
	first.Store(10)
	second.Store(20)
	holder := meterPointer{&first}
	route := meterRoute{&holder}
	saved = retainAdd(route)
	holder.Int64 = &second
	next = saved(2)
	println(next, first.Load(), route.Load())

	var firstFlag, secondFlag atomic.Bool
	firstFlag.Store(true)
	flag := flagPointer{&firstFlag}
	swap := retainSwap(flag)
	flag.Bool = &secondFlag
	previous := swap(false)
	println(previous, firstFlag.Load(), flag.Load())
	flag.Store(true)
	println(flag.Load(), secondFlag.Load())
}
