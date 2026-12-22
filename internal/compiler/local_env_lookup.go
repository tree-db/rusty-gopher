package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// localEnvLookupPlan licenses calls only inside one synchronous command or
// selected example. A per-entry shadow table cannot observe an outside
// goroutine, process, callback, package initializer, or alternate root.
type localEnvLookupPlan struct {
	root    *ast.FuncDecl
	calls   map[*ast.CallExpr]localEnvLookupOp
	imports map[*ast.ImportSpec]bool
}

type localEnvLookupOp uint8

const (
	localEnvSet localEnvLookupOp = iota + 1
	localEnvGet
	localEnvLookup
)

func localEnvScalar(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) != 0
}

func localEnvCallable(t types.Type) bool {
	if t == nil {
		return false
	}
	sig, ok := types.Unalias(t).(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.Results().Len() != 0 {
		return false
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if !localEnvScalar(sig.Params().At(i).Type()) {
			return false
		}
	}
	return true
}

func localEnvConstString(p *Package, x ast.Expr) (string, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

func localEnvSafeSet(p *Package, n *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	if len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return false
	}
	// The supported write has no error result use and cannot be an
	// invalid Go assignment or an update to runtime-wide GODEBUG.
	var node ast.Node = n
	for {
		wrap, ok := parents[node].(*ast.ParenExpr)
		if !ok {
			break
		}
		node = wrap
	}
	if s, ok := parents[node].(*ast.ExprStmt); !ok || s.X != node {
		return false
	}
	key, k := localEnvConstString(p, n.Args[0])
	val, v := localEnvConstString(p, n.Args[1])
	return k && v && key != "" && key != "GODEBUG" &&
		!strings.ContainsAny(key, "=\x00") && !strings.ContainsRune(val, '\x00')
}

func (c *Compiler) proveLocalEnvLookup(p *Package, file *ast.File, root *ast.FuncDecl) *localEnvLookupPlan {
	if root.Body == nil || root.Recv != nil || !closedExampleDirectives(file) {
		return nil
	}
	out := &localEnvLookupPlan{root: root, calls: map[*ast.CallExpr]localEnvLookupOp{}, imports: map[*ast.ImportSpec]bool{}}
	parents := map[ast.Node]ast.Node{}
	var stack, nodes []ast.Node
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		nodes = append(nodes, n)
		return true
	})
	if len(nodes) > 512 {
		return nil
	}
	locals := map[*types.Var]bool{}
	for _, node := range nodes {
		lit, ok := node.(*ast.FuncLit)
		if !ok {
			continue
		}
		bind, ok := parents[lit].(*ast.AssignStmt)
		if !ok || parents[bind] != root.Body || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 || !localEnvCallable(p.Info.TypeOf(lit)) {
			return nil
		}
		id, ok := bind.Lhs[0].(*ast.Ident)
		if !ok {
			return nil
		}
		v, ok := p.Info.Defs[id].(*types.Var)
		if !ok || v.Name() == "_" || locals[v] {
			return nil
		}
		locals[v] = true
	}
	calls := map[*ast.SelectorExpr]*ast.CallExpr{}
	lookups := 0
	for _, node := range nodes {
		switch n := node.(type) {
		case *ast.BlockStmt, *ast.IfStmt, *ast.ExprStmt, *ast.AssignStmt, *ast.FuncLit,
			*ast.FuncType, *ast.FieldList, *ast.Field, *ast.Ident, *ast.BasicLit,
			*ast.ParenExpr, *ast.EmptyStmt:
		case *ast.UnaryExpr:
			if n.Op != token.NOT && n.Op != token.ADD && n.Op != token.SUB && n.Op != token.XOR {
				return nil
			}
		case *ast.BinaryExpr:
			switch n.Op {
			case token.LAND, token.LOR, token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.ADD, token.SUB:
			default:
				return nil
			}
		case *ast.SelectorExpr:
			// A selector may only name one of the exact calls proved below.
		case *ast.CallExpr:
			if n.Ellipsis.IsValid() {
				return nil
			}
			fn := ast.Unparen(n.Fun)
			if id, ok := fn.(*ast.Ident); ok {
				v, ok := p.Info.Uses[id].(*types.Var)
				if !ok || !locals[v] {
					return nil
				}
				// Synchronous direct invocations are allowed in the entry
				// function, not recursive/nested calls within their own body.
				for parent := parents[n]; parent != nil; parent = parents[parent] {
					if _, nested := parent.(*ast.FuncLit); nested {
						return nil
					}
				}
				continue
			}
			sel, ok := fn.(*ast.SelectorExpr)
			if !ok {
				return nil
			}
			f := c.standardImportedFunc(p, n)
			if f == nil {
				return nil
			}
			switch f.Pkg().Path() + "." + f.Name() {
			case "os.Setenv":
				if !localEnvSafeSet(p, n, parents) {
					return nil
				}
				out.calls[n] = localEnvSet
			case "os.Getenv", "os.LookupEnv":
				if len(n.Args) != 1 || !types.Identical(p.Info.TypeOf(n.Args[0]), types.Typ[types.String]) {
					return nil
				}
				if f.Name() == "LookupEnv" {
					out.calls[n] = localEnvLookup
					lookups++
				} else {
					out.calls[n] = localEnvGet
				}
			case "fmt.Print", "fmt.Println", "fmt.Printf":
				// Keep the ordinary formatter and do not admit a user
				// String, Error, or Format method through an interface.
				for _, a := range n.Args {
					if !localEnvScalar(p.Info.TypeOf(a)) {
						return nil
					}
				}
			default:
				return nil
			}
			calls[sel] = n
		default:
			// No escaping control (go/defer), loops, package-state
			// indirection, pointer stores, or unexpected effect forms.
			return nil
		}
	}
	if lookups == 0 {
		return nil
	}
	usedOS := map[*types.PkgName]bool{}
	for _, node := range nodes {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if calls[n] == nil {
				return nil
			}
			id, ok := ast.Unparen(n.X).(*ast.Ident)
			if !ok {
				return nil
			}
			pkg, ok := p.Info.Uses[id].(*types.PkgName)
			if !ok {
				return nil
			}
			if out.calls[calls[n]] != 0 {
				usedOS[pkg] = true
			}
		case *ast.Ident:
			if v, ok := p.Info.Uses[n].(*types.Var); ok {
				if locals[v] {
					var used ast.Node = n
					for {
						wrap, ok := parents[used].(*ast.ParenExpr)
						if !ok {
							break
						}
						used = wrap
					}
					call, ok := parents[used].(*ast.CallExpr)
					if !ok || call.Fun != used {
						return nil
					}
				} else if v.Pkg() != p.Type || v.Parent() == p.Type.Scope() || !localEnvScalar(v.Type()) {
					return nil
				}
			}
		}
	}
	for _, spec := range file.Imports {
		if usedOS[testImportObject(p, spec)] {
			out.imports[spec] = true
		}
	}
	if len(out.imports) != 1 {
		return nil
	}
	return out
}

func (c *Compiler) collectLocalEnvLookup() {
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.nativeEnv != nil || len(c.pkgs) > 2 {
		return
	}
	var candidate *localEnvLookupPlan
	dormant := map[*ast.ImportSpec]bool{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			if !closedExampleDirectives(f) {
				return
			}
			for _, im := range f.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." {
					return
				}
				switch binding.Imported().Path() {
				case "os":
					// Proven stock os only; selectors are separately certified.
				case "fmt":
					if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
						return
					}
				default:
					if !c.stdoutExampleSelection || !c.localEnvDormant.unused(p, binding) {
						return
					}
					dormant[im] = true
				}
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
					}
				case *ast.FuncDecl:
					fn, _ := p.Info.Defs[n.Name].(*types.Func)
					_, example := c.testExamples[fn]
					if fn == nil || candidate != nil ||
						!(p.Name == "main" && p.ForTest == "" && n.Name.Name == "main" || c.stdoutExampleSelection && example) {
						return
					}
					candidate = c.proveLocalEnvLookup(p, f, n)
					if candidate == nil {
						return
					}
				default:
					return
				}
			}
		}
	}
	if candidate == nil {
		return
	}
	for im := range dormant {
		candidate.imports[im] = true
	}
	c.workerCaptureProfile(candidate.root)
	if c.heapProfileName != "" || !c.literalNumericProfile() {
		c.bad(candidate.root.Pos(), "unsupported", "local environment lookup requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
	}
	c.localEnvLookup = candidate
}

func (e Emitter) localEnvLookupCall(n *ast.CallExpr) string {
	q := e.c.localEnvLookup
	if q == nil || q.calls[n] == 0 {
		return ""
	}
	key := e.eval(n.Args[0], types.Typ[types.String])
	switch q.calls[n] {
	case localEnvSet:
		return "crate::go_local_env_lookup::set(" + key + ", " + e.eval(n.Args[1], types.Typ[types.String]) + ")"
	case localEnvGet:
		return "crate::go_local_env_lookup::get(" + key + ")"
	default:
		return "crate::go_local_env_lookup::lookup(" + key + ")"
	}
}

func (c *Compiler) emitLocalEnvLookup(top *strings.Builder) {
	if c.localEnvLookup == nil {
		return
	}
	top.WriteString("mod go_local_env_lookup;\n")
	c.files["src/go_local_env_lookup.rs"] = []byte(localEnvLookupRuntime)
}

const localEnvLookupRuntime = `// This module is emitted only for one statically closed, synchronous root.
use crate::go_string::Str;
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::ffi::OsStr;
use std::os::unix::ffi::OsStrExt;

type Overlay = BTreeMap<Vec<u8>, Str>;
thread_local! { static ACTIVE: RefCell<Option<Overlay>> = const { RefCell::new(None) }; }

pub(crate) struct Scope;
pub(crate) fn begin() -> Scope {
    ACTIVE.with(|slot| {
        let previous = slot.replace(Some(BTreeMap::new()));
        assert!(previous.is_none(), "nested environment scope outside the proved entry graph");
    });
    Scope
}
impl Drop for Scope {
    fn drop(&mut self) {
        ACTIVE.with(|slot| { slot.replace(None); });
    }
}

pub(crate) fn set(key: Str, value: Str) {
    ACTIVE.with(|slot| {
        slot.borrow_mut().as_mut().expect("proved environment scope").insert(key.bytes().to_vec(), value);
    });
}
pub(crate) fn lookup(key: Str) -> (Str, bool) {
    let key = key.bytes();
    if key.is_empty() || key.contains(&b'=') || key.contains(&0) {
        return (Str::new(b""), false);
    }
    let shadow = ACTIVE.with(|slot| slot.borrow().as_ref().expect("proved environment scope").get(key).cloned());
    if let Some(value) = shadow {
        return (value, true);
    }
    // A closed graph cannot change the ambient environment except through
    // this shadow table. Read only the key Go actually requested.
    match std::env::var_os(OsStr::from_bytes(key)) {
        Some(value) => (Str::new(value.as_os_str().as_bytes()), true),
        None => (Str::new(b""), false),
    }
}
pub(crate) fn get(key: Str) -> Str { lookup(key).0 }
`
