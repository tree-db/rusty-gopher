package compiler

import "testing"

func TestClosedStartupErrorfOwnsTheActualTypedStringerBoundary(t *testing.T) {
	const source = `package main
import (
	"fmt"
	"strings"
)
type Flags struct { Name string; Values []int }
func (f *Flags) String() string {
	var b strings.Builder
	f.write(&b)
	return b.String()
}
func (f *Flags) write(b *strings.Builder) {
	if f.Name != "" {
		b.WriteString(f.Name)
	} else if len(f.Values) > 0 {
		b.WriteByte('a')
	}
}
type Kind int
func (k Kind) String() string {
	switch k {
	case 1, 2:
		return "known"
	default:
		panic(k)
	}
}
func empty(f *Flags) error {
	if f.Name != "" {
		return nil
	} else if len(f.Values) > 0 {
		return nil
	} else {
		return fmt.Errorf("empty: %s", f)
	}
}
func enum(k Kind) error { return fmt.Errorf("nominal: %s", k) }
func exact(s string) error { return fmt.Errorf("quoted: %q", s) }
`
	probe := func(t *testing.T, body string, command bool) *startupFmtStringerPlan {
		t.Helper()
		c, p := testExplicitInitPackage(t, body)
		c.stockStringByte, c.standardFmtErrors = true, true
		return c.prepareStartupErrorfImport(p, p.Files[0], p.Files[0].Imports[0], command)
	}
	t.Run("same false receiver guards and recursive nominal panic", func(t *testing.T) {
		ticket := probe(t, source, true)
		if ticket == nil || len(ticket.calls) != 2 || len(ticket.panics) != 1 {
			t.Fatalf("native Stringer proof did not retain exact method and panic sites: %#v", ticket)
		}
	})
	t.Run("library has no completed terminal panic boundary", func(t *testing.T) {
		if probe(t, source, false) != nil {
			t.Fatal("command-only Stringer proof leaked into a library")
		}
	})
	for name, extra := range map[string]string{
		"missing false branch": "func other(f *Flags) error { return fmt.Errorf(\"unchecked: %s\", f) }\n",
		"intervening mutation": "func other(f *Flags) error { if f.Name != \"\" { return nil } else if len(f.Values) > 0 { return nil } else { f.Values = []int{3}; return fmt.Errorf(\"unchecked: %s\", f) } }\n",
		"other text verb":       "func other(f *Flags) error { return fmt.Errorf(\"unchecked: %q\", f) }\n",
		"function value":        "var other = fmt.Errorf\n",
	} {
		t.Run(name, func(t *testing.T) {
			if probe(t, source+extra, true) != nil {
				t.Fatal("partially proved physical fmt import was admitted")
			}
		})
	}
}
