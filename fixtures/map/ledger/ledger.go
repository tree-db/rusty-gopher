package ledger

import "fmt"

type Box struct {
	M map[string]int
	A []int
}

func New() Box                         { return Box{M: map[string]int{"old": 81}, A: []int{0}} }
func Host(b Box) map[string]int        { fmt.Println("host"); return b.M }
func Key() string                      { fmt.Println("key"); return "new" }
func Reset(b Box) int                  { fmt.Println("rhs"); clear(b.M); b.A[0] = 44; return 29 }
func Commit(b Box)                     { Host(b)[Key()] = Reset(b) }
func Read(b Box, k string) (int, bool) { v, ok := (b.M[k]); return v, ok }
func Hint() int                        { fmt.Println("hint"); return -3 }
