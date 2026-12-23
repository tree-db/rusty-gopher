package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

//go:embed runtime/json_v1_live_input_window.rs
var jsonV1LiveInputWindow []byte

//go:embed runtime/json_v1_live_input_file.rs
var jsonV1LiveInputFile []byte

//go:embed runtime/json_v1_live_input_io.rs
var jsonV1LiveInputIO []byte

//go:embed runtime/json_v1_live_input_status.rs
var jsonV1LiveInputStatus []byte

func jsonV1ExactStdin(info *types.Info, plan *jsonV1NumberedSource) *ast.Ident {
	if plan == nil {
		return nil
	}
	s, _ := ast.Unparen(plan.reader).(*ast.SelectorExpr)
	if s == nil {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	if id == nil || info.Selections[s] != nil {
		return nil
	}
	pkg, _ := info.Uses[id].(*types.PkgName)
	value, _ := info.Uses[s.Sel].(*types.Var)
	if pkg == nil || pkg.Imported().Path() != "os" || value == nil ||
		value.Pkg() != pkg.Imported() || value.Pkg().Scope().Lookup("Stdin") != value {
		return nil
	}
	ptr, _ := types.Unalias(value.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || value.Pkg().Scope().Lookup("File") != n.Obj() {
		return nil
	}
	return id
}

func (c *Compiler) registerJSONV1StdinFile(p *Package, file *ast.File, plans []*jsonV1NumberedSource) {
	if len(plans) == 0 {
		return
	}
	allowed := make(map[*ast.Ident]bool)
	for _, plan := range plans {
		id := jsonV1ExactStdin(p.Info, plan)
		if id == nil {
			return
		}
		allowed[id] = true
	}
	clean := true
	ast.Inspect(file, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if x, ok := p.Info.Uses[id].(*types.PkgName); ok && x.Imported().Path() == "os" && !allowed[id] {
				clean = false
			}
		}
		return clean
	})
	if !clean {
		return
	}
	for _, im := range file.Imports {
		if im.Path.Value != "\"os\"" || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
			continue
		}
		if c.jsonV1StdinImports == nil {
			c.jsonV1StdinImports = make(map[*ast.ImportSpec]bool)
		}
		c.jsonV1StdinImports[im] = true
		for _, plan := range plans {
			plan.stdin = true
			c.installJSONV1NumberedSource(plan)
		}
	}
}

func replaceJSONV1Live(rt, old, next string) string {
	if strings.Count(rt, old) != 1 {
		fail("stdlib-profile", "wrong exact live JSON I/O runtime anchor")
	}
	return strings.Replace(rt, old, next, 1)
}

func (c *Compiler) jsonV1LiveReaderRuntime(rt []byte) []byte {
	if len(c.jsonV1StdinImports) == 0 && c.borrowedProcessIO == nil {
		return rt
	}
	if c.nativeBufioLiveJSONIdentity() {
		return jsonV1LiveSharedBufioReader(rt)
	}
	s := replaceJSONV1Live(string(rt),
		"pub struct Reader(Option<Rc<dyn Fn(Slice<u8>) -> ReadResult>>);",
		"pub struct Reader(Option<Rc<dyn Fn(Slice<u8>) -> ReadResult>>, Option<crate::go_live_input_file::LiveInputFile>);")
	s = replaceJSONV1Live(s, "pub fn from_fn(f: impl Fn(Slice<u8>) -> ReadResult + 'static) -> Self {\n        Self(Some(Rc::new(f)))",
		"pub fn from_fn(f: impl Fn(Slice<u8>) -> ReadResult + 'static) -> Self {\n        Self(Some(Rc::new(f)), None)")
	s = replaceJSONV1Live(s, "fn is_eof(err: &GError)", "pub(crate) fn is_eof(err: &GError)")
	return append([]byte(s), jsonV1LiveInputIO...)
}

func (c *Compiler) jsonV1LiveErrorRuntime(s string) string {
	if len(c.jsonV1StdinImports) == 0 && c.liveLogicalInput == nil {
		if c.borrowedProcessIO != nil {
			return c.borrowedProcessPathErrorRuntime(s)
		}
		return s
	}
	s = replaceJSONV1Live(s, "    Text(Rc<Str>),\n",
		"    Text(Rc<Str>),\n    JsonV1Syntax(crate::go_json_v1_stream::SyntaxError),\n    OsPath(OsPath),\n")
	s = replaceJSONV1Live(s, "            Self::Text(s) => s.as_ref().clone(),",
		"            Self::Text(s) => s.as_ref().clone(),\n            Self::JsonV1Syntax(e) => e.display(),\n            Self::OsPath(e) => e.display(),")
	s = replaceJSONV1Live(s, "pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {",
		"pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {\n            Self::JsonV1Syntax(_) | Self::OsPath(_) => None,")
	s = replaceJSONV1Live(s, "            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),",
		"            (Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),\n            (Self::JsonV1Syntax(l), Self::JsonV1Syntax(r)) => l.same(r),\n            (Self::OsPath(l), Self::OsPath(r)) => l.same(r),")
	return s + exactLiveFileErrnoTable(c.heapGoRoot) + c.borrowedProcessStatusSource()
}

func (c *Compiler) jsonV1NumberedRuntimeForSource(top *strings.Builder, r []byte) []byte {
	if len(c.jsonV1StdinImports) == 0 {
		return r
	}
	top.WriteString("mod go_live_input_file;\n")
	c.files["src/go_live_input_file.rs"] = c.borrowedProcessFileSource()
	s := replaceJSONV1Live(string(r), "    window: RecordDecoder,", "    window: NumberedWindow,")
	s = replaceJSONV1Live(s, "window: RecordDecoder::new(input),", "window: NumberedWindow::Closed(RecordDecoder::new(input)),")
	return append([]byte(s), jsonV1LiveInputWindow...)
}

func jsonV1LiveSharedBufioReader(rt []byte) []byte {
	s := replaceJSONV1Live(string(rt), "fn is_eof(err: &GError)", "pub(crate) fn is_eof(err: &GError)")
	// A Go Reader has only one concrete identity. The File or Bufio object
	// fits the same downcastable slot; wrapping in Bufio doesn't make the
	// outer reader a File even though its underlying input is one.
	bridge := replaceJSONV1Live(string(jsonV1LiveInputIO),
		"Self(Some(std::rc::Rc::new(move |dst: Slice<u8>| {",
		"Self::from_fn(move |dst: Slice<u8>| {")
	bridge = replaceJSONV1Live(bridge, "})), Some(file))", "}).with_identity(file)")
	bridge = replaceJSONV1Live(bridge, "self.1.clone()",
		"self.identity::<crate::go_live_input_file::LiveInputFile>().cloned()")
	return append([]byte(s), bridge...)
}
