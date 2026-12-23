package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// A physical call to the stock one-path ReadFile, a direct error guard,
// and each exact string conversion of the unescaped successful bytes.
// The plan is a contribution to a complete os-import owner; it neither
// registers that import nor activates native file or error handling.
type preparedTextFileRead struct {
	call      *ast.CallExpr
	binding   *ast.AssignStmt
	path      ast.Expr
	contents  *types.Var
	status    *types.Var
	guard     *ast.IfStmt
	returnErr *ast.ReturnStmt
	text      map[*ast.CallExpr]bool
}

func textFileReadBody(p *Package, n ast.Node, parents map[ast.Node]ast.Node) *ast.FuncDecl {
	for ; n != nil; n = parents[n] {
		switch d := n.(type) {
		case *ast.FuncLit:
			return nil
		case *ast.FuncDecl:
			obj, _ := p.Info.Defs[d.Name].(*types.Func)
			if obj == nil || obj.Pkg() != p.Type || d.Body == nil || d.Name.Name == "init" {
				return nil
			}
			sig, _ := obj.Type().(*types.Signature)
			if sig != nil && sig.TypeParams().Len() == 0 && sig.RecvTypeParams().Len() == 0 {
				return d
			}
			return nil
		}
	}
	return nil
}

func provePreparedTextFileRead(p *Package, sel *ast.SelectorExpr, parents map[ast.Node]ast.Node) *preparedTextFileRead {
	host := fixtureOuter(sel, parents)
	call, _ := parents[host].(*ast.CallExpr)
	if call == nil || call.Fun != host || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	host = fixtureOuter(call, parents)
	binding, _ := parents[host].(*ast.AssignStmt)
	if binding == nil || binding.Tok != token.DEFINE || len(binding.Lhs) != 2 ||
		len(binding.Rhs) != 1 || binding.Rhs[0] != host {
		return nil
	}
	body := textFileReadBody(p, binding, parents)
	block, _ := parents[binding].(*ast.BlockStmt)
	if body == nil || block == nil {
		return nil
	}
	bytes := nativeInputDef(p, binding.Lhs[0])
	status := nativeInputDef(p, binding.Lhs[1])
	errType := types.Universe.Lookup("error").Type()
	if bytes == nil || bytes.Name() == "_" || status == nil || status.Name() == "_" ||
		!goBytes(bytes.Type()) || !types.Identical(status.Type(), errType) {
		return nil
	}
	i := slices.Index(block.List, ast.Stmt(binding))
	if i < 0 || i+1 == len(block.List) {
		return nil
	}
	guard, _ := block.List[i+1].(*ast.IfStmt)
	if guard == nil || guard.Init != nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	cond, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.NEQ {
		return nil
	}
	use := nativeInputIdent(cond.X)
	if use == nil || p.Info.Uses[use] != status ||
		p.Info.Uses[nativeInputIdent(cond.Y)] != types.Universe.Lookup("nil") {
		return nil
	}
	ret, _ := guard.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	retUse := nativeInputIdent(ret.Results[0])
	if retUse == nil || p.Info.Uses[retUse] != status {
		return nil
	}

	textUses := make(map[*ast.CallExpr]bool)
	for id, obj := range p.Info.Uses {
		switch obj {
		case status:
			if id != use && id != retUse {
				return nil
			}
		case bytes:
			x := fixtureOuter(id, parents)
			cast, _ := parents[x].(*ast.CallExpr)
			if cast == nil || len(cast.Args) != 1 || cast.Args[0] != x || cast.Ellipsis.IsValid() ||
				p.Info.Uses[nativeInputIdent(cast.Fun)] != types.Universe.Lookup("string") ||
				!p.Info.Types[cast.Fun].IsType() || !types.Identical(p.Info.TypeOf(cast), types.Typ[types.String]) ||
				textFileReadBody(p, cast, parents) != body {
				return nil
			}
			textUses[cast] = true
		}
	}
	if len(textUses) == 0 {
		return nil
	}
	return &preparedTextFileRead{
		call: call, binding: binding, path: call.Args[0], contents: bytes, status: status,
		guard: guard, returnErr: ret, text: textUses,
	}
}

func nativeReadFileSignature(t types.Type) bool {
	sig, _ := t.(*types.Signature)
	return sig != nil && sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 1 && sig.Results().Len() == 2 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) &&
		goBytes(sig.Results().At(0).Type()) &&
		types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

func pinnedProcessReadFileSources(root string) bool {
	return pinnedProcessStockSource(root, "src/os/file.go", 30167,
		"85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139")
}

// An exact physical binding may of course also contain other os uses.
// An independent complete-use seal must account for those before
// approving an import. This walk only accounts for the ReadFile sites.
func collectPreparedTextFileReads(p *Package, file *ast.File, spec *ast.ImportSpec) map[*ast.SelectorExpr]*preparedTextFileRead {
	if p == nil || p.Type == nil || p.Info == nil || file == nil || spec == nil ||
		!slices.Contains(p.Files, file) || !slices.Contains(file.Imports, spec) {
		return nil
	}
	binding := testImportObject(p, spec)
	if binding == nil || binding.Pkg() != p.Type || binding.Name() == "." || binding.Name() == "_" ||
		binding.Imported() == nil || binding.Imported().Path() != "os" {
		return nil
	}
	stock, _ := binding.Imported().Scope().Lookup("ReadFile").(*types.Func)
	if stock == nil || stock.Pkg() != binding.Imported() || !nativeReadFileSignature(stock.Type()) {
		return nil
	}
	parents := parentNodes(file)
	out := make(map[*ast.SelectorExpr]*preparedTextFileRead)
	for n := range ast.Preorder(file) {
		sel, _ := n.(*ast.SelectorExpr)
		if sel == nil || p.Info.Selections[sel] != nil ||
			p.Info.Uses[nativeInputIdent(sel.X)] != binding || p.Info.Uses[sel.Sel] != stock {
			continue
		}
		proof := provePreparedTextFileRead(p, sel, parents)
		if proof == nil {
			return nil
		}
		out[sel] = proof
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Called only after the matched physical os startup import and native
// File/error ABI are installed. Retry/EOF decisions remain on the same
// real file description; the original error check still owns the result.
// The scoped temporary string is unobserved until the certified original
// conversion. No Go-visible byte slice header is synthesized.
func (e Emitter) renderPreparedTextRead(site *preparedTextFileRead) string {
	if site == nil {
		return ""
	}
	e.c.usesSlice = true
	e.c.usesSlicesGrow = true
	name, err := e.object(site.contents, site.contents.Name()), e.object(site.status, site.status.Name())
	return "let (" + name + ", " + err + ") = match crate::go_live_input_file::read_text_after_proved_contents_use(" +
		e.eval(site.path, types.Typ[types.String]) + ") { " +
		"Ok(value) => (value, None), " +
		"Err(err) => (crate::go_string::Str::default(), crate::go_error::new_os_path(err)), };\n"
}

func (e Emitter) renderPreparedTextReadConversion(site *preparedTextFileRead, cast *ast.CallExpr) string {
	if site == nil || !site.text[cast] {
		return ""
	}
	return e.object(site.contents, site.contents.Name()) + ".clone()"
}

// Append only for a completed matching file role under the pinned runtime:
// os.ReadFile -> statOrZero -> readFileContents. Grow is the existing
// Go 1.26.3 heap-profile operation, even though capacity can only affect
// the read windows here, never an original user-visible slice header.
const processReadFileTextRuntime = `
pub(crate) fn read_text_after_proved_contents_use(name: Str) -> Result<Str, FilePathError> {
    use crate::go_slice::Slice;

    let file = LiveInputFile::open_prepared_read_only(name)?;
    let stat_size = file.0.file.borrow().as_ref()
        .and_then(|f| f.metadata().ok()).map(|m| m.len() as i64).unwrap_or(0);
    let zero_size = stat_size == 0;
    const MIN: usize = 512;
    let initial = stat_size.wrapping_add(1).max(MIN as i64) as usize;
    let mut data = Slice::<u8>::make(0, Some(initial));
    loop {
        let len = data.len() as usize;
        let remain = data.cap() as usize - len;
        let mut scratch = vec![0u8; remain.min(1 << 30)];
        let n = match file.read(&mut scratch) {
            FileRead::Count(n) => n,
            FileRead::Eof => return Ok(data.with_values(Str::new)),
            // In the exact owner chart the partial byte data cannot be
            // reached on this branch. Preserve the original tagged error.
            FileRead::Error(error) => return Err(error),
        };
        let end = len + n;
        scratch.truncate(n);
        let tail = data.view(Some(len), Some(end), None);
        let _ = tail.copy_from(Slice::literal(scratch));
        data = data.view(None, Some(end), None);
        let spare = data.cap() as usize - end;
        if spare == 0 || (zero_size && spare < MIN) {
            data = data.grow(MIN as i64, 1, false);
        }
    }
}
`
