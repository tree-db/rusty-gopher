package compiler

import (
	"fmt"
	"strings"
	"syscall"
)

func (c *Compiler) spawnSignalText() string {
	var b strings.Builder
	b.WriteString("\nfn signal_text(x: i32) -> String { match x {\n")
	for i := 1; i <= 64; i++ {
		fmt.Fprintf(&b, "%d => %s.into(),\n", i, quote(syscall.Signal(i).String()))
	}
	b.WriteString("_ => format!(\"signal {}\", x),\n} }\n")
	return b.String()
}
