package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/doc"
	"go/types"
	"sort"
	"strings"
)

type testExample struct{ wanted string }

// Apply the same runnable-output discovery as cmd/go; not every function
// whose name starts with Example is an executable documentation test.
func (c *Compiler) collectTestExamples() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			if !strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			funcs := map[string]*ast.FuncDecl{}
			for _, d := range f.Decls {
				if n, ok := d.(*ast.FuncDecl); ok && n.Recv == nil {
					funcs[n.Name.Name] = n
				}
			}
			for _, d := range doc.Examples(f) {
				if d.Output == "" && !d.EmptyOutput {
					continue
				}
				n := funcs["Example"+d.Name]
				if n == nil {
					c.bad(f.Pos(), "example", "missing Go example declaration")
				}
				fn, ok := p.Info.Defs[n.Name].(*types.Func)
				if !ok {
					c.bad(n.Pos(), "example", "invalid Go example root")
				}
				sig := fn.Type().(*types.Signature)
				if n.Body == nil || sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.TypeParams().Len() != 0 || d.Unordered {
					c.bad(n.Pos(), "example", "only ordered same-package Example roots without parameters or returns are supported")
				}
				if c.testExamples == nil {
					c.testExamples = map[*types.Func]testExample{}
				}
				c.testExamples[fn] = testExample{strings.TrimSpace(d.Output)}
			}
		}
	}
	if len(c.testExamples) == 0 {
		return
	}
	// The Rust test is a harness entry, not a general Go callable:
	// an ordinary call would not redirect stdout and assert the transcript.
	for _, key := range c.keys() {
		var refs []*ast.Ident
		for id, obj := range c.pkgs[key].Info.Uses {
			if fn, ok := obj.(*types.Func); ok {
				if _, harness := c.testExamples[fn]; harness {
					refs = append(refs, id)
				}
			}
		}
		sort.Slice(refs, func(i, j int) bool { return refs[i].Pos() < refs[j].Pos() })
		if len(refs) != 0 {
			c.bad(refs[0].Pos(), "example", "runnable Example must not be invoked as an ordinary function")
		}
	}
}

func (e Emitter) examplePrintf(s *ast.ExprStmt) string {
	if !e.example {
		return ""
	}
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok {
		return ""
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return ""
	}
	pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	fn, isFn := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || !isFn || pkg.Imported() != fn.Pkg() || fn.Pkg().Path() != "fmt" || e.c.pkgs["fmt"] != nil || fn.Name() != "Printf" {
		return ""
	}
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		e.reject(n, "Example fmt.Printf requires direct arguments and a constant format")
	}
	v := e.p.Info.Types[n.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		e.reject(n, "Example fmt.Printf requires a constant format")
	}
	f := constant.StringVal(v)
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		i++
		if i == len(f) || !strings.ContainsRune("%dxs", rune(f[i])) {
			e.reject(n, "Example fmt.Printf supports unadorned %d, %x, %s and %%")
		}
	}
	return "crate::go_example::append(&" + e.formatBytes(n, true) + ");\n"
}

func (c *Compiler) emitExamples(top *strings.Builder) {
	if len(c.testExamples) == 0 {
		return
	}
	const before = "pub fn line(values: &[Str]) {\n"
	const after = before + "    #[cfg(test)]\n    if crate::go_example::capture_line(values) { return; }\n"
	src := string(c.files["src/go_string.rs"])
	if strings.Count(src, before) != 1 {
		fail("example", "unexpected stdout adapter shape")
	}
	c.files["src/go_string.rs"] = []byte(strings.Replace(src, before, after, 1))
	runtime := exampleRuntime
	if c.usesExampleIntSlice {
		runtime += exampleIntSliceRuntime
	}
	c.files["src/go_example.rs"] = []byte(runtime)
	top.WriteString("#[cfg(test)] mod go_example;\n")
}

func formatExampleBytes(s string) string {
	var b strings.Builder
	b.WriteString("&[")
	for i := 0; i < len(s); i++ {
		fmt.Fprintf(&b, "%d,", s[i])
	}
	b.WriteString("]")
	return b.String()
}

const exampleRuntime = `
use std::cell::RefCell;
use crate::go_string::Str;

std::thread_local! {
    static OUT: RefCell<Option<Vec<u8>>> = const { RefCell::new(None) };
}
pub(crate) fn append(b: &[u8]) {
    OUT.with(|out| out.borrow_mut().as_mut().expect("Example stdout not captured").extend_from_slice(b));
}
pub(crate) fn capture_line(values: &[Str]) -> bool {
    OUT.with(|slot| {
        let mut v=slot.borrow_mut();
        let Some(out)=v.as_mut() else {return false};
        for (i,s) in values.iter().enumerate(){
            if i!=0 {out.push(b' ');}
            out.extend_from_slice(s.bytes());
        }
        out.push(b'\n');
        true
    })
}
struct Clear;
impl Drop for Clear {
    fn drop(&mut self) {OUT.with(|out| {out.borrow_mut().take();});}
}
// Go's strings.TrimSpace on raw bytes: trim the Unicode White_Space
// scalars, without interpreting or rewriting invalid UTF-8 at either end.
const SPACE: &[&[u8]] = &[
    b"\t",b"\n",b"\x0b",b"\x0c",b"\r",b" ","\u{85}".as_bytes(),"\u{a0}".as_bytes(),
    "\u{1680}".as_bytes(),"\u{2000}".as_bytes(),"\u{2001}".as_bytes(),"\u{2002}".as_bytes(),
    "\u{2003}".as_bytes(),"\u{2004}".as_bytes(),"\u{2005}".as_bytes(),"\u{2006}".as_bytes(),
    "\u{2007}".as_bytes(),"\u{2008}".as_bytes(),"\u{2009}".as_bytes(),"\u{200a}".as_bytes(),
    "\u{2028}".as_bytes(),"\u{2029}".as_bytes(),"\u{202f}".as_bytes(),"\u{205f}".as_bytes(),"\u{3000}".as_bytes()
];
fn trim_space(mut b: &[u8]) -> &[u8] {
    while let Some(s)=SPACE.iter().find(|s| b.starts_with(s)){b=&b[s.len()..];}
    while let Some(s)=SPACE.iter().find(|s| b.ends_with(s)){b=&b[..b.len()-s.len()];}
    b
}
pub(crate) fn run(body: impl FnOnce(), expected: &[u8]) {
    OUT.with(|out| {
        let mut out=out.borrow_mut();
        assert!(out.is_none(),"nested Example capture");
        *out=Some(Vec::new());
    });
    let _guard=Clear;
    body();
    let bytes=OUT.with(|out| out.borrow_mut().take().unwrap());
    assert_eq!(trim_space(&bytes),expected,"Go Example stdout differs");
}
`

// Exact default fmt.Println formatting for []int in native examples only.
const exampleIntSliceRuntime = `
pub(crate) fn render_ints(values: &crate::go_slice::Slice<i64>) -> Str {
    use std::fmt::Write as _;
    values.with_values(|items| {
        let mut out = String::from("[");
        for (i, value) in items.iter().enumerate() {
            if i != 0 { out.push(' '); }
            write!(&mut out, "{}", value).unwrap();
        }
        out.push(']');
        Str::new(out.as_bytes())
    })
}
`
