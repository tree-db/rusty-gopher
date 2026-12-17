package tally

import "fmt"

func Pair(tag string, n int64) (int64, int64)    { fmt.Println("pair", tag, n); return n, n + 1 }
func Forward(tag string, n int64) (int64, int64) { return Pair(tag, n) }
func Mark(tag string, n int64) int64             { fmt.Println("mark", tag, n); return n }
func Join(a, b int64) int64                      { fmt.Println("join", a, b); return 100*a + b }

type Box struct{ X, Y int64 }

func Flip(b Box) (Box, bool) { b.X, b.Y = b.Y, b.X; return b, true }

func Label(s string, n int64) (string, int64) { return s, n }
