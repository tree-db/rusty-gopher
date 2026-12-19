package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// %%[2]s is a literal percent and text, not an indexed directive.
func exampleHasIndex(format string) bool {
	for i := 0; i+1 < len(format); i++ {
		if format[i] == '%' {
			i++
			if format[i] == '[' {
				return true
			}
		}
	}
	return false
}

// An original stdout Example may use the ordinary positional printf
// language below. It has no flags, widths, precision, formatting method
// dispatch or omitted arguments. Go evaluates every operand in source
// order, once, before interpreting the format; thereafter [N] selects an
// already evaluated operand and makes N+1 the next automatic position.
func (e Emitter) indexedExamplePrintf(n *ast.CallExpr, format string) string {
	args := n.Args[1:]
	if len(args) == 0 || len(args) > 16 {
		e.reject(n, "indexed Example fmt.Printf requires 1–16 direct operands")
	}
	e.checkSiblingTrapOrder(args, "indexed Example fmt.Printf arguments mix calls with potentially trapping operands")
	var pre, body strings.Builder
	for i, x := range args {
		fmt.Fprintf(&pre, "let _g_ix_arg%d = %s; ", i, e.eval(x, nil))
	}
	used := make([]bool, len(args))
	body.WriteString("let mut _g_ix_out = Vec::<u8>::new(); ")
	auto := 0
	for i := 0; i < len(format); {
		if format[i] != '%' {
			start := i
			for i < len(format) && format[i] != '%' {
				i++
			}
			fmt.Fprintf(&body, "_g_ix_out.extend_from_slice(%s); ", rustByteLiteral(format[start:i]))
			continue
		}
		i++
		if i < len(format) && format[i] == '%' {
			body.WriteString("_g_ix_out.push(b'%'); ")
			i++
			continue
		}
		if i < len(format) && format[i] == '[' {
			i++
			k := 0
			if i >= len(format) || format[i] < '1' || format[i] > '9' {
				e.reject(n, "indexed Example fmt.Printf requires a positive decimal argument index")
			}
			for i < len(format) && format[i] >= '0' && format[i] <= '9' {
				k = k*10 + int(format[i]-'0')
				if k > len(args) {
					e.reject(n, "indexed Example fmt.Printf argument index is outside the supplied operands")
				}
				i++
			}
			if i >= len(format) || format[i] != ']' {
				e.reject(n, "indexed Example fmt.Printf requires a closing argument bracket")
			}
			auto = k - 1
			i++
		}
		if i >= len(format) || format[i] != 'd' && format[i] != 's' || auto >= len(args) {
			e.reject(n, "indexed Example fmt.Printf supports bare %d, %s and %% with matching argument indices")
		}
		x := args[auto]
		t := e.p.Info.TypeOf(x)
		ref := fmt.Sprintf("_g_ix_arg%d", auto)
		b, plain := t.(*types.Basic)
		if goBytes(t) {
			e.c.noteByteContentsArgument(x)
			if format[i] == 's' {
				fmt.Fprintf(&body, "%s.with_values(|b| _g_ix_out.extend_from_slice(b)); ", ref)
			} else {
				e.c.usesExampleByteSlice = true
				fmt.Fprintf(&body, "_g_ix_out.extend_from_slice(crate::go_example::render_bytes(&%s).bytes()); ", ref)
			}
		} else if format[i] == 'd' && plain && b.Info()&types.IsInteger != 0 {
			e.basic(t, x)
			fmt.Fprintf(&body, "_g_ix_out.extend_from_slice(%s.to_string().as_bytes()); ", ref)
		} else if format[i] == 's' && plain && b.Info()&types.IsString != 0 {
			fmt.Fprintf(&body, "_g_ix_out.extend_from_slice(%s.bytes()); ", ref)
		} else {
			e.reject(x, "indexed Example fmt.Printf requires builtin integers for %d and builtin strings for %s, or byte slices")
		}
		used[auto] = true
		auto++
		i++
	}
	for j, seen := range used {
		if !seen {
			e.reject(args[j], "indexed Example fmt.Printf requires every operand to be used")
		}
	}
	return "{ " + pre.String() + body.String() + "crate::go_example::append(&_g_ix_out); }\n"
}
