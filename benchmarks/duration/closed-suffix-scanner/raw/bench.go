package main

import (
	"fmt"
	d "github.com/xhit/go-str2duration/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var sink uint64

func input(key string) string {
	switch key {
	case "zero":
		return "0"
	case "short":
		return "250ms"
	case "micro":
		return "1µs2μs"
	case "negative":
		return "-1.5h"
	case "components":
		return "1h2m3.004005006s"
	case "repeat4":
		return strings.Repeat("1ns", 4)
	case "repeat32":
		return strings.Repeat("1ns", 32)
	case "repeat256":
		return strings.Repeat("1ns", 256)
	case "malformed":
		return "1\xff"
	}
	panic("unknown tape")
}

//go:noinline
func sample(raw string) (uint64, uint64) {
	n, e := d.ParseDuration(raw)
	if e != nil {
		return uint64(n), 1
	}
	return uint64(n), 0
}
func main() {
	if len(os.Args) != 4 {
		panic("mode shape count required")
	}
	mode, key := os.Args[1], os.Args[2]
	n, e := strconv.Atoi(os.Args[3])
	if e != nil || n < 1 {
		panic("bad count")
	}
	raw := input(key)
	for i := 0; i < 100; i++ {
		a, b := sample(raw)
		sink ^= a + b
	}
	var before, after runtime.MemStats
	if mode == "alloc" {
		runtime.GC()
		runtime.ReadMemStats(&before)
	}
	begin := time.Now()
	var acc uint64
	for i := 0; i < n; i++ {
		a, b := sample(raw)
		acc = acc*31 + a + (b << 61)
	}
	ns := time.Since(begin).Nanoseconds()
	if mode == "alloc" {
		runtime.ReadMemStats(&after)
	}
	sink = acc
	switch mode {
	case "alloc":
		fmt.Println(after.Mallocs-before.Mallocs, after.TotalAlloc-before.TotalAlloc, sink)
	case "time":
		fmt.Println(ns, sink)
	case "check":
		a, b := sample(raw)
		fmt.Println(a, b)
	default:
		panic("bad mode")
	}
}
