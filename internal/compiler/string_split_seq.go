package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

func stringSplitSeqFor(f *types.Func) bool {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "strings" || f.Name() != "SplitSeq" || f.Pkg().Scope().Lookup("SplitSeq") != f {
		return false
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != 2 || s.Results().Len() != 1 {
		return false
	}
	str := types.Typ[types.String]
	if !types.Identical(s.Params().At(0).Type(), str) || !types.Identical(s.Params().At(1).Type(), str) {
		return false
	}
	seq, ok := types.Unalias(s.Results().At(0).Type()).(*types.Named)
	if !ok || seq.Obj().Pkg() == nil || seq.Obj().Pkg().Path() != "iter" ||
		seq.Obj().Pkg().Scope().Lookup("Seq") != seq.Obj() || seq.TypeArgs().Len() != 1 || !types.Identical(seq.TypeArgs().At(0), str) {
		return false
	}
	return true
}

const stringSplitSeqFeature = "direct stock strings.SplitSeq ranges"

func (c *Compiler) collectSplitSeqRanges() {
	if !c.stockStringByte || c.pkgs["strings"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, f := range p.Files {
			file := c.fs.File(f.Pos())
			if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					n, ok := node.(*ast.RangeStmt)
					if !ok {
						return true
					}
					call, ok := ast.Unparen(n.X).(*ast.CallExpr)
					if !ok || n.Value != nil || len(call.Args) != 2 || call.Ellipsis.IsValid() || !stringSplitSeqFor(c.standardImportedFunc(p, call)) {
						return true
					}
					if n.Key != nil {
						if _, ok := n.Key.(*ast.Ident); !ok {
							return true
						}
					}
					if c.stringSplitSeqSites == nil {
						c.stringSplitSeqSites = make(map[*ast.RangeStmt]*ast.CallExpr)
					}
					c.stringSplitSeqSites[n] = call
					c.stringPartitionOrder = true
					return true
				})
			}
		}
	}
}

func (e Emitter) stringSplitSeqRange(n *ast.RangeStmt) *ast.CallExpr {
	if !e.production() || e.example || e.genericName != "" {
		return nil
	}
	return e.c.stringSplitSeqSites[n]
}

const stringSplitSeqRuntime = `
use crate::go_string::Str;

pub(crate) struct SplitSeq {
    source: Str,
    separator: Str,
    next: Option<usize>,
}

impl SplitSeq {
    pub(crate) fn new(source: Str, separator: Str) -> Self {
        Self {source, separator, next: Some(0)}
    }
}

impl Iterator for SplitSeq {
    type Item = Str;
    fn next(&mut self) -> Option<Str> {
        let start = self.next?;
        let input = &self.source.bytes()[start..];
        let sep = self.separator.bytes();
        if sep.is_empty() {
            if input.is_empty() { self.next = None; return None; }
            // Match Go's UTF-8 width, preserving malformed input as one raw
            // byte per yielded field instead of replacing any input bytes.
            let prefix = &input[..input.len().min(4)];
            let width = match std::str::from_utf8(prefix) {
                Ok(text) => text.chars().next().unwrap().len_utf8(),
                Err(err) if err.valid_up_to() > 0 =>
                    std::str::from_utf8(&prefix[..err.valid_up_to()]).unwrap()
                        .chars().next().unwrap().len_utf8(),
                Err(_) => 1,
            };
            let end = start + width;
            self.next = Some(end);
            return Some(self.source.view(Some(start), Some(end)));
        }
        if let Some(i) = input.windows(sep.len()).position(|w| w == sep) {
            let end = start + i;
            self.next = Some(end + sep.len());
            Some(self.source.view(Some(start),Some(end)))
        } else {
            self.next = None;
            Some(self.source.view(Some(start),None))
        }
    }
}
`
