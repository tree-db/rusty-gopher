package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type scopedHash uint8

const (
	crcZero scopedHash = 1 << iota
	fnvOne32
	fnvOneA64
)

type scopedHashPlan struct {
	decls map[*ast.AssignStmt]*types.Var
	slots map[*types.Var]scopedHash
}

func (e Emitter) hashImport(call *ast.CallExpr, path, name string) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	return f != nil && f.Pkg().Path() == path && f.Name() == name
}

func (e Emitter) scopedHashConstructor(call *ast.CallExpr) scopedHash {
	if call.Ellipsis.IsValid() {
		return 0
	}
	if len(call.Args) == 0 && e.hashImport(call, "hash/fnv", "New32") {
		return fnvOne32
	}
	if len(call.Args) == 0 && e.hashImport(call, "hash/fnv", "New64a") {
		return fnvOneA64
	}
	if len(call.Args) == 1 && e.hashImport(call, "hash/crc32", "MakeTable") {
		v := e.p.Info.Types[call.Args[0]].Value
		if v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0 {
			return crcZero
		}
	}
	return 0
}

// Admitting a native FNV-1a helper also admits caller graphs whose
// operands contain only ordinary Go calls. Their effects do not disappear
// just because the hasher is nonescaping inside its own helper.
func (c *Compiler) collectFNV64Order() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.fnv64Order {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if ok && e.scopedHashConstructor(call) == fnvOneA64 {
					c.fnv64Order = true
					return false
				}
				return true
			})
			if c.fnv64Order {
				return
			}
		}
	}
}

func (e Emitter) hashLocal(x ast.Expr, kind scopedHash) (*ast.Ident, *types.Var) {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || e.scopedHashes == nil {
		return nil, nil
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	if e.scopedHashes.slots[v] != kind {
		return nil, nil
	}
	return id, v
}

func (e Emitter) fnvLocalMethod(n *ast.CallExpr) (*ast.Ident, *types.Var, *types.Func) {
	if e.scopedHashes == nil {
		return nil, nil, nil
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || n.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	id, v := e.hashLocal(sel.X, fnvOne32)
	if v == nil {
		id, v = e.hashLocal(sel.X, fnvOneA64)
	}
	if v == nil {
		return nil, nil, nil
	}
	m := e.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || !types.Identical(m.Recv(), v.Type()) {
		return nil, nil, nil
	}
	fn, ok := m.Obj().(*types.Func)
	if !ok || len(n.Args) != fn.Type().(*types.Signature).Params().Len() {
		return nil, nil, nil
	}
	// Write can be the original io.Writer declaration embedded in
	// hash.Hash32. The checked receiver and method object prove dispatch.
	switch fn.Name() {
	case "Write", "Reset":
		return id, v, fn
	case "Sum32":
		if e.scopedHashes.slots[v] == fnvOne32 {
			return id, v, fn
		}
	case "Sum64":
		if e.scopedHashes.slots[v] == fnvOneA64 {
			return id, v, fn
		}
	}
	return nil, nil, nil
}

// A source variable keeps a single representation. Only direct uses of
// the checked binding are admitted, not copies, rebindings, address
// taking, method values or captures; normal Go interface RTTI never
// sees the internal Rust state record.
func (e Emitter) planScopedHashes(f *ast.FuncDecl) *scopedHashPlan {
	imports := false
	for _, p := range e.p.Type.Imports() {
		imports = imports || p.Path() == "hash/fnv" || p.Path() == "hash/crc32"
	}
	if !imports {
		return nil
	}
	info := e.p.Info
	p := &scopedHashPlan{map[*ast.AssignStmt]*types.Var{}, map[*types.Var]scopedHash{}}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if _, closure := node.(*ast.FuncLit); closure {
			return false
		}
		d, ok := node.(*ast.AssignStmt)
		if !ok || d.Tok != token.DEFINE || len(d.Lhs) != 1 || len(d.Rhs) != 1 {
			return true
		}
		id, ok := ast.Unparen(d.Lhs[0]).(*ast.Ident)
		call, isCall := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
		if !ok || !isCall {
			return true
		}
		v, _ := info.Defs[id].(*types.Var)
		if kind := e.scopedHashConstructor(call); kind != 0 && v != nil && v.Name() != "_" &&
			types.Identical(v.Type(), info.TypeOf(call)) {
			p.decls[d], p.slots[v] = v, kind
		}
		return true
	})
	if len(p.decls) == 0 {
		return nil
	}
	e.scopedHashes = p
	allowed := map[*ast.Ident]bool{}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if _, closure := node.(*ast.FuncLit); closure {
			return false
		}
		if call, ok := node.(*ast.CallExpr); ok {
			if id, v, _ := e.fnvLocalMethod(call); v != nil {
				allowed[id] = true
			}
			if len(call.Args) == 2 && e.hashImport(call, "hash/crc32", "Checksum") {
				if id, v := e.hashLocal(call.Args[1], crcZero); v != nil {
					allowed[id] = true
				}
			}
		}
		return true
	})
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && !allowed[id] {
			if v, ok := info.Uses[id].(*types.Var); ok && p.slots[v] != 0 {
				e.reject(id, "scoped checksum bindings cannot escape, be copied, captured or rebound; use only the supported direct calls")
			}
		}
		return true
	})
	return p
}

func (e Emitter) markScopedHash(kind scopedHash) {
	e.c.scopedChecksum |= kind
	e.c.usesStd, e.c.usesSlice = true, true
}

func (e Emitter) scopedHashDecl(d *ast.AssignStmt) string {
	if e.scopedHashes == nil {
		return ""
	}
	v := e.scopedHashes.decls[d]
	if v == nil {
		return ""
	}
	kind := e.scopedHashes.slots[v]
	e.markScopedHash(kind)
	name := e.object(v, v.Name())
	if kind == crcZero {
		return "let " + name + " = crate::go_std::Crc32ZeroTable;\n"
	}
	if kind == fnvOneA64 {
		return "let mut " + name + " = crate::go_std::FnvOneA64::new();\n"
	}
	return "let mut " + name + " = crate::go_std::FnvOne32::new();\n"
}

func (e Emitter) stockAdler32ChecksumCall(call *ast.CallExpr) bool {
	f := e.c.standardImportedFunc(e.p, call)
	return f != nil && f.Pkg().Path() == "hash/adler32" && f.Name() == "Checksum" &&
		f.Pkg().Scope().Lookup("Checksum") == f && len(call.Args) == 1 && !call.Ellipsis.IsValid()
}

func (e Emitter) scopedChecksumOrder(call *ast.CallExpr) bool {
	_, v, _ := e.fnvLocalMethod(call)
	return v != nil || e.hashImport(call, "hash/crc32", "Checksum") || e.stockAdler32ChecksumCall(call)
}

func (e Emitter) scopedChecksumCall(call *ast.CallExpr) string {
	if _, v, fn := e.fnvLocalMethod(call); v != nil {
		e.markScopedHash(e.scopedHashes.slots[v])
		sig := fn.Type().(*types.Signature)
		name := e.object(v, v.Name())
		e.checkSiblingTrapOrder(call.Args, "FNV-1 arguments mix calls with potentially trapping operands")
		switch fn.Name() {
		case "Write":
			e.c.noteByteContentsArgument(call.Args[0])
			e.noteTestFixtureReadArg(call, 0)
			return "{ let _g_hash_input = " + e.evalReadOnlySlice(call.Args[0], sig.Params().At(0).Type()) +
				"; let _g_hash_n = " + name + ".write(_g_hash_input); let _g_hash_err: " +
				e.errorType() + " = None; (_g_hash_n, _g_hash_err) }"
		case "Sum32":
			return name + ".sum32()"
		case "Sum64":
			return name + ".sum64()"
		case "Reset":
			return name + ".reset()"
		}
	}
	if e.hashImport(call, "hash/crc32", "Checksum") {
		if len(call.Args) != 2 || call.Ellipsis.IsValid() {
			e.reject(call, "CRC Checksum requires two positional operands")
		}
		e.markScopedHash(crcZero)
		e.checkSiblingTrapOrder(call.Args, "CRC checksum arguments mix calls with potentially trapping operands")
		a := call.Args[1]
		var table string
		switch {
		case e.nilLiteral(a):
			table = "None"
		default:
			if _, v := e.hashLocal(a, crcZero); v != nil {
				table = "Some(" + e.object(v, v.Name()) + ")"
			} else if ctor, ok := ast.Unparen(a).(*ast.CallExpr); ok {
				if e.scopedHashConstructor(ctor) == crcZero {
					table = "Some(crate::go_std::Crc32ZeroTable)"
				} else if e.p.Info.Types[ctor.Fun].IsType() && len(ctor.Args) == 1 && e.nilLiteral(ctor.Args[0]) {
					// The Go checker already proved this explicit
					// conversion supplies Checksum's exact *Table.
					table = "None"
				}
			}
		}
		if table == "" {
			e.reject(a, "CRC Checksum requires exact MakeTable(0) as a local or direct operand, or direct nil")
		}
		e.c.noteByteContentsArgument(call.Args[0])
		e.noteTestFixtureReadArg(call, 0)
		return "crate::go_std::checksum_zero_polynomial(" + e.evalReadOnlySlice(call.Args[0], types.NewSlice(types.Typ[types.Byte])) + ", " + table + ")"
	}
	if e.hashImport(call, "hash/crc32", "MakeTable") {
		e.reject(call, "CRC MakeTable requires constant zero and a scoped Checksum use")
	}
	if e.hashImport(call, "hash/fnv", "New32") {
		e.reject(call, "FNV-1 New32 requires a fresh nonescaping short local binding")
	}
	if e.hashImport(call, "hash/fnv", "New64a") {
		e.reject(call, "FNV-1a New64a requires a fresh nonescaping short local binding")
	}
	return ""
}

func (c *Compiler) emitScopedChecksums() {
	for _, item := range []struct {
		kind             scopedHash
		runtime, feature string
	}{
		{crcZero, crcZeroRuntime, "hash/crc32.MakeTable(0) and Checksum (scoped table)"},
		{fnvOne32, fnvOne32Runtime, "hash/fnv.New32 (scoped FNV-1 Write, Sum32, Reset)"},
		{fnvOneA64, fnvOneA64Runtime, "hash/fnv.New64a (scoped FNV-1a Write, Sum64, Reset)"},
	} {
		if c.scopedChecksum&item.kind == 0 {
			continue
		}
		c.files["src/go_std.rs"] = append(c.files["src/go_std.rs"], item.runtime...)
		stamp := c.files["go2rust-stdlib-adapters.json"]
		c.files["go2rust-stdlib-adapters.json"] = append(stamp[:len(stamp)-3], ","+quote(item.feature)+"]}\n"...)
	}
}

const crcZeroRuntime = `
#[derive(Clone, Copy)]
pub struct Crc32ZeroTable;

pub fn checksum_zero_polynomial(data: Slice<u8>, table: Option<Crc32ZeroTable>) -> u32 {
    let n = data.len();
    // Go's nil table is only dereferenced when the loop reads a byte.
    assert!(n == 0 || table.is_some(), "nil Go crc32.Table");
    // For polynomial zero all 256 table entries are zero. Starting
    // from !0, each byte therefore only shifts right by eight bits.
    match n {
        0 => 0,
        1 => 0xff00_0000,
        2 => 0xffff_0000,
        3 => 0xffff_ff00,
        _ => u32::MAX,
    }
}
`

const fnvOne32Runtime = `
pub struct FnvOne32(u32);

impl FnvOne32 {
    pub fn new() -> Self { Self(2_166_136_261) }

    pub fn write(&mut self, data: Slice<u8>) -> i64 {
        data.with_values(|bytes| {
            let mut h = self.0;
            for &b in bytes {
                h = h.wrapping_mul(16_777_619) ^ u32::from(b);
            }
            self.0 = h;
            bytes.len() as i64
        })
    }

    pub fn sum32(&self) -> u32 { self.0 }

    pub fn reset(&mut self) { self.0 = 2_166_136_261; }
}
`

const fnvOneA64Runtime = `
pub struct FnvOneA64(u64);

impl FnvOneA64 {
    pub fn new() -> Self { Self(14_695_981_039_346_656_037) }

    pub fn write(&mut self, data: Slice<u8>) -> i64 {
        data.with_values(|bytes| {
            let mut h = self.0;
            for &b in bytes {
                h = (h ^ u64::from(b)).wrapping_mul(1_099_511_628_211);
            }
            self.0 = h;
            bytes.len() as i64
        })
    }

    pub fn sum64(&self) -> u64 { self.0 }

    pub fn reset(&mut self) { self.0 = 14_695_981_039_346_656_037; }
}
`
