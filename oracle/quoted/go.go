// This oracle is built by Go, never passed to the translator.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	q "example.org/quoted-replay/cmd/internal/quoted"
)

func decode(s string) string {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func failure(e error) string {
	if e == nil {
		return "-"
	}
	return fmt.Sprintf("+%x", e.Error())
}

func list(xs []string) string {
	out := fmt.Sprintf("%t:%d:%d", xs == nil, len(xs), cap(xs))
	var b strings.Builder
	b.WriteString(out)
	for _, x := range xs {
		fmt.Fprintf(&b, ":%x", x)
	}
	return b.String()
}

func flagCase(s string) {
	// A copied slice header aliases the old store, while a copied pointer
	// refers to the variable itself. On rejection Set must leave both intact.
	f := make(q.Flag, 2, 5)
	f[0], f[1] = "start", "'\""
	alias := &f
	old := f
	err := alias.Set(s)
	fmt.Printf("F;%s;%s;%x", failure(err), list(f), f.String())
	old[0] = "saved"
	fmt.Printf(";%s", list(*alias))
	if len(f) > 0 {
		f[0] = "current"
	}
	fmt.Printf(";%s;%s\n", list(old), list(*alias))
}

func nilStorePanics() (p bool) {
	defer func() { p = recover() != nil }()
	var f *q.Flag
	_ = f.Set("a")
	return false
}

func main() {
	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		row := scan.Text()
		switch row[0] {
		case 'S':
			xs, e := q.Split(decode(row[2:]))
			fmt.Printf("S;%s;%s\n", failure(e), list(xs))
		case 'J':
			var args []string
			if row[1] == '+' {
				args = []string{}
			}
			if row[1] == ':' {
				for _, x := range strings.Split(row[2:], ",") {
					args = append(args, decode(x))
				}
			}
			out, e := q.Join(args)
			fmt.Printf("J;%s;%x\n", failure(e), out)
		case 'F':
			flagCase(decode(row[2:]))
		case 'N':
			var f *q.Flag
			fmt.Printf("N;%x;%s;%t\n", f.String(), failure(f.Set("'")), nilStorePanics())
		default:
			panic("bad record")
		}
	}
	if err := scan.Err(); err != nil {
		panic(err)
	}
}
