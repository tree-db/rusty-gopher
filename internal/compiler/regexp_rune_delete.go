package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode/utf8"
)

// A single nonempty run of a single rune class has no captures or
// zero-width behavior. Substituting an empty string deletes exactly
// the matching runes, whatever the lengths of individual matches.
func regexpRuneDeleteRanges(pattern string) []rune {
	if len(pattern) > maxRegexpPattern {
		return nil
	}
	tree, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil || tree.Op != syntax.OpPlus || tree.Flags&syntax.NonGreedy != 0 ||
		len(tree.Sub) != 1 {
		return nil
	}
	child := tree.Sub[0]
	if child.Op != syntax.OpCharClass || child.Flags&syntax.FoldCase != 0 ||
		len(child.Rune) < 2 || len(child.Rune)%2 != 0 || len(child.Rune) > 4096 {
		return nil
	}
	var prev rune = -1
	for i := 0; i < len(child.Rune); i += 2 {
		lo, hi := child.Rune[i], child.Rune[i+1]
		if lo <= prev || hi < lo || hi > utf8.MaxRune {
			return nil
		}
		prev = hi
	}
	return child.Rune
}

// The existing stock regexp graph proves successful compilation, identity,
// and nonescape of the local receiver. This extension has one dynamic read,
// a local string in a direct, single-result return, and no sibling effects.
func (e Emitter) planRegexpRuneClassDelete(stmt ast.Stmt, call *ast.CallExpr, re *regexp.Regexp, method string) (regexLiteral, bool) {
	no := regexLiteral{}
	if method != "ReplaceAllString" || len(call.Args) != 2 || call.Ellipsis.IsValid() ||
		!types.Identical(e.p.Info.TypeOf(call), types.Typ[types.String]) {
		return no, false
	}
	ret, ok := stmt.(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || ast.Unparen(ret.Results[0]) != call {
		return no, false
	}
	replacement, ok := regexString(e.p, call.Args[1], 0)
	if !ok || replacement != "" {
		return no, false
	}
	id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok {
		return no, false
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
		!types.Identical(v.Type(), types.Typ[types.String]) {
		return no, false
	}
	if spans := regexpRuneDeleteRanges(re.String()); spans != nil {
		return regexLiteral{runeDelete: spans}, true
	}
	return no, false
}

func (e Emitter) emitRegexpRuneClassDelete(call *ast.CallExpr, class []rune) string {
	var spans strings.Builder
	for i := 0; i < len(class); i += 2 {
		fmt.Fprintf(&spans, "(%d,%d),", class[i], class[i+1])
	}
	return "crate::go_regexp_rune_delete::delete_in(" +
		e.eval(call.Args[0], types.Typ[types.String]) + ", &[" + spans.String() + "])"
}

func (c *Compiler) emitRegexpRuneDelete(top *strings.Builder) {
	if c.literalRegexp == nil {
		return
	}
	for _, op := range c.literalRegexp.values {
		if op.runeDelete != nil {
			top.WriteString("pub(crate) mod go_regexp_rune_delete;\n")
			c.files["src/go_regexp_rune_delete.rs"] = []byte(regexpRuneDeleteRuntime)
			c.emitGo1263Licenses()
			return
		}
	}
}

const regexpRuneDeleteRuntime = `
use crate::go_string::Str;

// Ranges come from the authenticated Go regexp parser. Offsets come from
// the established Go-compatible UTF-8 decoder. Never re-encode kept runes;
// their original string bytes are observable, including RuneError input.
pub(crate) fn delete_in(src: Str, ranges: &[(i32, i32)]) -> Str {
    let bytes = src.bytes();
    let mut scan = src.char_indices().peekable();
    let mut last = 0;
    let mut out = Vec::new();
    while let Some((at, rune)) = scan.next() {
        let i = ranges.partition_point(|&(_, hi)| hi < rune);
        if ranges.get(i).is_some_and(|&(lo, _)| lo <= rune) {
            out.extend_from_slice(&bytes[last..at]);
            last = scan.peek().map_or(bytes.len(), |&(offset, _)| offset);
        }
    }
    drop(scan);
    if last == 0 {
        return src;
    }
    out.extend_from_slice(&bytes[last..]);
    Str::new(&out)
}
`
