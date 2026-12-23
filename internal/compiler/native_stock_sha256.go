package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const nativeSHA256Feature = "native stock SHA-256 digest"

type nativeSHA256Stage struct {
	slot        *types.Var
	input       ast.Expr
	stringInput bool
}

type nativeSHA256Plan struct {
	imports map[*ast.ImportSpec]bool
	starts  map[*ast.AssignStmt]*types.Var
	writes  map[*ast.CallExpr]nativeSHA256Stage
	sums    map[*ast.CallExpr]*types.Var
	prints  map[*ast.CallExpr]bool
}

func newNativeSHA256Plan() *nativeSHA256Plan {
	return &nativeSHA256Plan{
		imports: map[*ast.ImportSpec]bool{},
		starts:  map[*ast.AssignStmt]*types.Var{},
		writes:  map[*ast.CallExpr]nativeSHA256Stage{},
		sums:    map[*ast.CallExpr]*types.Var{},
		prints:  map[*ast.CallExpr]bool{},
	}
}

func plainSHA256Bytes(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.Byte]))
}

func isSHA256Hash(t types.Type) bool {
	if t == nil {
		return false
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "hash" ||
		n.Obj().Pkg().Scope().Lookup("Hash") != n.Obj() {
		return false
	}
	_, ok := n.Underlying().(*types.Interface)
	return ok
}

func localSHA256Call(p *Package, call *ast.CallExpr, slots map[*types.Var]bool, method string) (*ast.Ident, *types.Var, *types.Signature) {
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || sel.Sel.Name != method {
		return nil, nil, nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	v, _ := p.Info.Uses[id].(*types.Var)
	selected := p.Info.Selections[sel]
	if v == nil || !slots[v] || selected == nil || selected.Kind() != types.MethodVal ||
		!types.Identical(selected.Recv(), v.Type()) {
		return nil, nil, nil
	}
	stock := types.NewMethodSet(v.Type()).Lookup(nil, method)
	fn, _ := selected.Obj().(*types.Func)
	if fn == nil || stock == nil || stock.Obj() != fn {
		return nil, nil, nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || !plainSHA256Bytes(sig.Params().At(0).Type()) {
		return nil, nil, nil
	}
	return id, v, sig
}

func nativeSHA256HexFormat(p *Package, format ast.Expr) bool {
	v := p.Info.Types[format].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	parts, _, ok := parseFixedOutputFormat(constant.StringVal(v))
	verbs := 0
	for _, part := range parts {
		if part.verb != 0 {
			if part.verb != 'x' || part.width != 0 || part.precision != -1 {
				return false
			}
			verbs++
		}
	}
	return ok && verbs == 1
}

// No ordinary hash.Hash representation is introduced. Every admitted stock
// import and every use of a local hasher or digest must have a physical checked
// site. Only direct synchronous local operations are represented.
func (c *Compiler) planNativeSHA256File(p *Package, f *ast.File, im *ast.ImportSpec) *nativeSHA256Plan {
	if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	bind := testImportObject(p, im)
	if bind == nil || bind.Imported().Path() != "crypto/sha256" {
		return nil
	}
	ctor, _ := bind.Imported().Scope().Lookup("New").(*types.Func)
	if ctor == nil || ctor.Pkg() != bind.Imported() {
		return nil
	}
	sig := ctor.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!isSHA256Hash(sig.Results().At(0).Type()) {
		return nil
	}
	out := newNativeSHA256Plan()
	hosts := map[*types.Var]bool{}
	snapshots := map[*types.Var]bool{}
	matched := map[*ast.Ident]bool{}
	used := map[*ast.Ident]bool{}
	observed := map[*types.Var]bool{}
	e := Emitter{c: c, p: p}
	for _, node := range f.Decls {
		fd, _ := node.(*ast.FuncDecl)
		if fd == nil || fd.Body == nil || fd.Recv != nil || fd.Type.TypeParams != nil || fd.Name.Name == "init" {
			continue
		}
		for _, raw := range fd.Body.List {
			switch stmt := raw.(type) {
			case *ast.AssignStmt:
				if stmt.Tok != token.DEFINE || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
					continue
				}
				id, _ := ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
				v, _ := p.Info.Defs[id].(*types.Var)
				call, _ := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
				if v == nil || v.Name() == "_" || call == nil || call.Ellipsis.IsValid() {
					continue
				}
				if len(call.Args) == 0 && types.Identical(v.Type(), sig.Results().At(0).Type()) &&
					c.standardImportedFunc(p, call) == ctor {
					sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
					if sel == nil {
						continue
					}
					base, _ := ast.Unparen(sel.X).(*ast.Ident)
					if base != nil && p.Info.Uses[base] == bind {
						matched[base], hosts[v], out.starts[stmt] = true, true, v
					}
					continue
				}
				if hostID, host, method := localSHA256Call(p, call, hosts, "Sum"); host != nil &&
					e.nilLiteral(call.Args[0]) && method.Results().Len() == 1 &&
					plainSHA256Bytes(method.Results().At(0).Type()) && plainSHA256Bytes(v.Type()) {
					used[hostID], snapshots[v], out.sums[call] = true, true, host
				}
			case *ast.ExprStmt:
				call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
				if call == nil || call.Ellipsis.IsValid() {
					continue
				}
				if id, v, method := localSHA256Call(p, call, hosts, "Write"); v != nil &&
					method.Results().Len() == 2 && types.Identical(method.Results().At(0).Type(), types.Typ[types.Int]) &&
					goError(method.Results().At(1).Type()) && plainSHA256Bytes(p.Info.TypeOf(call.Args[0])) {
					arg := call.Args[0]
					stage := nativeSHA256Stage{slot: v, input: arg}
					if conv, _ := ast.Unparen(arg).(*ast.CallExpr); conv != nil && len(conv.Args) == 1 &&
						p.Info.Types[conv.Fun].IsType() && types.Identical(p.Info.TypeOf(conv.Args[0]), types.Typ[types.String]) {
						// Write samples bytes synchronously and the intermediate
						// conversion has no other user or capacity observation.
						stage.input, stage.stringInput = conv.Args[0], true
					}
					used[id], out.writes[call] = true, stage
					continue
				}
				if len(call.Args) == 2 && e.nativePrintfBinding(call) && nativeSHA256HexFormat(p, call.Args[0]) {
					id, _ := ast.Unparen(call.Args[1]).(*ast.Ident)
					v, _ := p.Info.Uses[id].(*types.Var)
					if snapshots[v] {
						used[id], observed[v], out.prints[call] = true, true, true
					}
				}
			}
		}
	}
	if len(matched) == 0 || len(out.prints) == 0 {
		return nil
	}
	for id, obj := range p.Info.Uses {
		if obj == bind && !matched[id] {
			return nil
		}
		if v, _ := obj.(*types.Var); (hosts[v] || snapshots[v]) && !used[id] {
			return nil
		}
	}
	for v := range snapshots {
		if !observed[v] {
			return nil
		}
	}
	out.imports[im] = true
	return out
}

func (c *Compiler) collectNativeSHA256() {
	if !c.stockSHA256 || c.pkgs["crypto/sha256"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, im := range f.Imports {
				q := c.planNativeSHA256File(p, f, im)
				if q == nil {
					continue
				}
				if c.nativeSHA256 == nil {
					c.nativeSHA256 = newNativeSHA256Plan()
				}
				dst := c.nativeSHA256
				for k, v := range q.imports {
					dst.imports[k] = v
				}
				for k, v := range q.starts {
					dst.starts[k] = v
				}
				for k, v := range q.writes {
					dst.writes[k] = v
				}
				for k, v := range q.sums {
					dst.sums[k] = v
				}
				for k, v := range q.prints {
					dst.prints[k] = v
				}
			}
		}
	}
}

func (e Emitter) nativeSHA256Declaration(n *ast.AssignStmt) string {
	q := e.c.nativeSHA256
	if q == nil || q.starts[n] == nil || !e.production() || e.genericName != "" {
		return ""
	}
	v := q.starts[n]
	e.c.usesNativeSHA256, e.c.usesSlice = true, true
	return "let mut " + e.object(v, v.Name()) + " = crate::go_native_sha256::State::new();\n"
}

func (e Emitter) nativeSHA256Call(n *ast.CallExpr) string {
	q := e.c.nativeSHA256
	if q == nil || !e.production() || e.genericName != "" {
		return ""
	}
	if stage, ok := q.writes[n]; ok {
		e.c.usesNativeSHA256, e.c.usesSlice = true, true
		// The checked synchronous Write reads only the logical bytes.
		// In the string route the source conversion no longer appears
		// in emitted Rust, but later source guards still see that AST.
		e.c.noteByteContentsArgument(n.Args[0])
		op := ".write_slice("
		var input string
		if stage.stringInput {
			op, input = ".write_string(", e.eval(stage.input, types.Typ[types.String])
		} else {
			input = e.evalReadOnlySlice(stage.input, types.NewSlice(types.Typ[types.Byte]))
		}
		return e.object(stage.slot, stage.slot.Name()) + op + input + ")"
	}
	if slot := q.sums[n]; slot != nil {
		return e.object(slot, slot.Name()) + ".sum()"
	}
	return ""
}

func (c *Compiler) emitNativeSHA256(top *strings.Builder) {
	if c.usesNativeSHA256 {
		top.WriteString("mod go_native_sha256;\n")
		c.files["src/go_native_sha256.rs"] = []byte(nativeSHA256Rust)
	}
}

func (c *Compiler) emitNativeSHA256Cargo() {
	if !c.usesNativeSHA256 {
		return
	}
	if c.http1Static != nil || c.usesStockBigInt {
		fail("unsupported", "the selected SHA-256 provider cannot replace another pinned Cargo provider")
	}
	c.files["Cargo.toml"], c.files["Cargo.lock"] = []byte(nativeSHA256Cargo), []byte(nativeSHA256Lock)
}

// Native hashing is the established RustCrypto digest API; this source
// defines only the Go interface ownership and non-consuming Sum adapter.
const nativeSHA256Rust = `use sha2::{Digest, Sha256};
use crate::go_slice::Slice;
use crate::go_string::Str;

pub(crate) struct State(Sha256);

impl State {
    pub(crate) fn new() -> Self { Self(Sha256::new()) }
    pub(crate) fn write_string(&mut self, input: Str) { self.0.update(input.bytes()); }
    pub(crate) fn write_slice(&mut self, input: Slice<u8>) {
        input.with_values(|bytes| self.0.update(bytes));
    }
    pub(crate) fn sum(&self) -> Slice<u8> {
        // The Go Hash contract does not reset or consume the live state.
        Slice::literal(self.0.clone().finalize().to_vec())
    }
}
`
const nativeSHA256Cargo = `[package]
name = "go2rust-output"
version = "0.0.0"
edition = "2021"
publish = false

[dependencies]
sha2 = "=0.10.9"
`
const nativeSHA256Lock = `# This file is automatically @generated by Cargo.
# It is not intended for manual editing.
version = 4

[[package]]
name = "block-buffer"
version = "0.10.4"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "3078c7629b62d3f0439517fa394996acacc5cbc91c5a20d8c658e77abd503a71"
dependencies = [
 "generic-array",
]

[[package]]
name = "cfg-if"
version = "1.0.4"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "9330f8b2ff13f34540b44e946ef35111825727b38d33286ef986142615121801"

[[package]]
name = "cpufeatures"
version = "0.2.17"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "59ed5838eebb26a2bb2e58f6d5b5316989ae9d08bab10e0e6d103e656d1b0280"
dependencies = [
 "libc",
]

[[package]]
name = "crypto-common"
version = "0.1.6"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "1bfb12502f3fc46cca1bb51ac28df9d618d813cdc3d2f25b9fe775a34af26bb3"
dependencies = [
 "generic-array",
 "typenum",
]

[[package]]
name = "digest"
version = "0.10.7"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "9ed9a281f7bc9b7576e61468ba615a66a5c8cfdff42420a70aa82701a3b1e292"
dependencies = [
 "block-buffer",
 "crypto-common",
]

[[package]]
name = "generic-array"
version = "0.14.7"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "85649ca51fd72272d7821adaf274ad91c288277713d9c18820d8499a7ff69e9a"
dependencies = [
 "typenum",
 "version_check",
]

[[package]]
name = "go2rust-output"
version = "0.0.0"
dependencies = [
 "sha2",
]

[[package]]
name = "libc"
version = "0.2.172"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "d750af042f7ef4f724306de029d18836c26c1765a54a6a3f094cbd23a7267ffa"

[[package]]
name = "sha2"
version = "0.10.9"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "a7507d819769d01a365ab707794a4084392c824f54a7a6a7862f8c3d0892b283"
dependencies = [
 "cfg-if",
 "cpufeatures",
 "digest",
]

[[package]]
name = "typenum"
version = "1.19.0"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "562d481066bde0658276a35467c4af00bdc6ee726305698a55b86e61d7ad82bb"

[[package]]
name = "version_check"
version = "0.9.5"
source = "registry+https://github.com/rust-lang/crates.io-index"
checksum = "0b928f33d975fc6ad9f86c8f283853ad26bdd5b10b7f1542aa2fa15e2289105a"
`
