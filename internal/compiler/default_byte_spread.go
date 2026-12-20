package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
)

// The stock compiler's ordinary slice spread lowers in walkAssign before
// fixed-arity SSA append (where speculative stack backing can be selected).
// A nil owner whose only writes use this spread can hold only nil or a
// growslice allocation. Returning such a header does not move stack backing.
var defaultByteSpreadSources = map[string]string{
	"cmd/compile/internal/walk/assign.go":  "ad64ad355f2dd92f9e240e4d31990ef704bcc8077157fc1f223205f66996ab31",
	"cmd/compile/internal/walk/builtin.go": "25feb9dedc767bf2564fb4e83b49162a2da6d6ad35f8d817f53f3fd9807049f9",
	"cmd/compile/internal/slice/slice.go":  "ea89798244a5a8418423fa9558f63fd55daec7a5bffaecd5afe6ea489fadb909",
}

type defaultByteSpreadSite struct {
	Go     string `json:"go"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

func collectDefaultByteSpreadBody(p *Package, body *ast.BlockStmt) []*ast.CallExpr {
	info := p.Info
	local := func(x ast.Expr) (*ast.Ident, *types.Var) {
		id, _ := ast.Unparen(x).(*ast.Ident)
		v, _ := info.ObjectOf(id).(*types.Var)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
			return nil, nil
		}
		return id, v
	}
	// This returns an observed local/parameter, not merely a variable
	// with a matching name; the bound has no calls or nested reads.
	prefixSource := func(x ast.Expr) *types.Var {
		view, _ := ast.Unparen(x).(*ast.SliceExpr)
		if view == nil || view.Slice3 || view.Low != nil || view.Max != nil || view.High == nil ||
			!exactFixtureBytes(info.TypeOf(view)) {
			return nil
		}
		_, tail := local(view.X)
		_, bound := local(view.High)
		if tail == nil || !exactFixtureBytes(tail.Type()) ||
			bound == nil && info.Types[view.High].Value == nil {
			return nil
		}
		return tail
	}
	seeds := map[*types.Var]bool{}
	var fresh []*ast.CallExpr
	uses := map[*ast.Ident]bool{}
	calls := map[*ast.CallExpr]*types.Var{}
	supported := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch q := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			supported = false
			return false
		case *ast.BranchStmt:
			if q.Tok == token.GOTO {
				supported = false
			}
		case *ast.ValueSpec:
			if len(q.Names) == 1 && q.Type != nil && len(q.Values) == 0 {
				if v, _ := info.Defs[q.Names[0]].(*types.Var); v != nil && exactFixtureBytes(v.Type()) {
					seeds[v] = true
				}
			}
		case *ast.AssignStmt:
			if q.Tok != token.ASSIGN && q.Tok != token.DEFINE ||
				len(q.Lhs) != 1 || len(q.Rhs) != 1 {
				break
			}
			id, dst := local(q.Lhs[0])
			call, _ := ast.Unparen(q.Rhs[0]).(*ast.CallExpr)
			if dst == nil || !exactFixtureBytes(dst.Type()) || call == nil || len(call.Args) != 2 || !call.Ellipsis.IsValid() {
				break
			}
			if q.Tok == token.DEFINE {
				if typedNilByteAppend(p, call) && exactFixtureBytes(info.TypeOf(call.Args[1])) {
					_, whole := local(call.Args[1])
					if whole != nil || prefixSource(call.Args[1]) != nil {
						// Nil is evaluated without effects. An empty tail
						// preserves nil. A nonempty tail cannot share
						// backing with this new result: pinned Go walk
						// emits growslice followed by the source copy.
						// The same verified allocator policy preserves
						// cap, so later views and escapes are allowed.
						fresh = append(fresh, call)
					}
				}
				break
			}
			fun, _ := call.Fun.(*ast.Ident)
			if fun == nil || info.Uses[fun] != types.Universe.Lookup("append") || !exactFixtureBytes(info.TypeOf(call)) {
				break
			}
			first, receiver := local(call.Args[0])
			tail := prefixSource(call.Args[1])
			if receiver != dst || tail == nil || tail == dst {
				break
			}
			uses[id], uses[first] = true, true
			calls[call] = dst
		}
		return supported
	})
	if !supported {
		return nil
	}
	if len(calls) == 0 || len(seeds) == 0 {
		return fresh
	}
	up := parentNodes(body)
	ast.Inspect(body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || uses[id] {
			return true
		}
		v, _ := info.Uses[id].(*types.Var)
		if !seeds[v] {
			return true
		}
		x := fixtureOuter(id, up)
		switch q := up[x].(type) {
		case *ast.ReturnStmt:
			for _, result := range q.Results {
				if result == x {
					return true
				}
			}
		case *ast.CallExpr:
			builtin, _ := ast.Unparen(q.Fun).(*ast.Ident)
			if builtin != nil && info.ObjectOf(builtin) == types.Universe.Lookup("len") &&
				len(q.Args) == 1 && q.Args[0] == x {
				return true
			}
		}
		delete(seeds, v) // aliases, other writes, capacity/views and mixed appends
		return true
	})
	qualified := fresh
	for call, dst := range calls {
		if seeds[dst] {
			qualified = append(qualified, call)
		}
	}
	return qualified
}

func (c *Compiler) collectDefaultByteSpreads() {
	if c.heapClasses != "" || !c.workspaceOff || os.Getenv("GOCOMPILEDEBUG") != "" {
		return
	}
	sites := map[*ast.CallExpr]bool{}
	freshOrder := false
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			if !c.defaultBytePrefixHasRecover {
				ast.Inspect(f, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == types.Universe.Lookup("recover") {
						c.defaultBytePrefixHasRecover = true
					}
					return !c.defaultBytePrefixHasRecover
				})
			}
			for _, raw := range f.Decls {
				fn, ok := raw.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" ||
					p.externalInitDecls[fn] {
					continue
				}
				for _, call := range collectDefaultByteSpreadBody(p, fn.Body) {
					sites[call] = true
					freshOrder = freshOrder || typedNilByteAppend(p, call)
				}
			}
		}
	}
	if len(sites) == 0 || !c.literalNumericProfile() {
		return
	}
	// Reuse compiler/runtime and size-class qualification, but never set
	// the heap-profile flag or enable its other lowerings in this graph.
	classes, _, _, root := loadHeapProfile(c.root, heapMode)
	digests := make(map[string]string, len(heapSources)+len(defaultByteSpreadSources))
	for file, hash := range heapSources {
		digests[file] = hash
	}
	for file, hash := range defaultByteSpreadSources {
		b, err := os.ReadFile(filepath.Join(root, "src", file))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != hash {
			fail("default-byte-spread", "pinned Go spread lowering differs: "+file)
		}
		digests[file] = hash
	}
	// A helper containing a newly admitted fresh spread can have effects
	// before an unordered sibling trap. Share the order-only fence, not
	// the heap profile's emitter or capacity restrictions.
	c.defaultFreshByteSpreadOrder = freshOrder
	c.defaultByteSpread = sites
	c.defaultByteSpreadClasses = classes
	var positions []defaultByteSpreadSite
	for n := range sites {
		pos := c.fs.PositionFor(n.Pos(), false)
		rel, err := filepath.Rel(c.root, pos.Filename)
		if err != nil || !in(c.root, pos.Filename) {
			c.bad(n.Pos(), "default-byte-spread", "spread outside the selected source")
		}
		positions = append(positions, defaultByteSpreadSite{filepath.ToSlash(rel), pos.Line, pos.Column})
	}
	sort.Slice(positions, func(i, j int) bool {
		a, b := positions[i], positions[j]
		if a.Go != b.Go {
			return a.Go < b.Go
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	receipt, err := json.MarshalIndent(struct {
		Profile string                  `json:"go_profile"`
		Sources map[string]string       `json:"go_source_sha256"`
		Sites   []defaultByteSpreadSite `json:"sites"`
	}{"go1.26.3-linux-amd64-v1-default", digests, positions}, "", "  ")
	if err != nil {
		fail("default-byte-spread", err.Error())
	}
	c.files["go2rust-default-byte-spread.json"] = append(receipt, '\n')
}

// The collector proved that this is a fresh typed-nil append and that the
// source of a prefix is an ordinary local/parameter and its high bound is a
// local or typed constant. Keep the check in the source-view evaluation,
// before allocation or copying, and leave the other slice views unchanged.
func (e Emitter) checkedDefaultBytePrefix(n *ast.CallExpr) string {
	if !typedNilByteAppend(e.p, n) {
		return ""
	}
	view, ok := ast.Unparen(n.Args[1]).(*ast.SliceExpr)
	if !ok {
		return ""
	}
	if e.c.defaultBytePrefixHasRecover {
		e.reject(view, "fresh byte prefix bounds with Go recover are not lowered")
	}
	e.c.usesSlice = true
	e.c.usesCheckedDefaultBytePrefix = true
	// i128 preserves all signed and unsigned bounds of the qualified Go
	// amd64 profile. In particular, reject negatives before any usize cast.
	x := e.evalReadOnlySlice(view.X, e.p.Info.TypeOf(view))
	h := e.eval(view.High, nil)
	return "crate::go_byte_prefix_bounds::view(&(" + x + "), (" + h + ") as i128)"
}

const defaultBytePrefixRuntime = `#[cfg(not(panic = "unwind"))]
compile_error!("Go fresh byte prefix bounds require Rust panic=unwind");

// A runtime.boundsError for the specific two-index source prefix s[:high].
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct BytePrefixBounds {
    pub high: i128,
    pub capacity: i64,
}

impl std::fmt::Display for BytePrefixBounds {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        if self.high < 0 {
            write!(f, "runtime error: slice bounds out of range [:{}]", self.high)
        } else {
            write!(f, "runtime error: slice bounds out of range [:{}] with capacity {}", self.high, self.capacity)
        }
    }
}
impl std::error::Error for BytePrefixBounds {}

pub(crate) fn view(raw: &crate::go_slice::Slice<u8>, high: i128) -> crate::go_slice::Slice<u8> {
    let capacity = raw.cap();
    if high < 0 || high > i128::from(capacity) {
        // Suppress the Rust panic hook. A library caller can identify the
        // precise payload; a generated command handles its terminal status.
        std::panic::resume_unwind(Box::new(BytePrefixBounds { high, capacity }));
    }
    raw.view(None, Some(high as usize), None)
}
`

// Only a generated command boundary converts this payload into a process
// exit. Leave library callers and unrelated Rust panic payloads alone.
const defaultBytePrefixCommandRuntime = `
pub(crate) fn run(main: fn()) {
    if let Err(payload) = std::panic::catch_unwind(main) {
        match payload.downcast::<BytePrefixBounds>() {
            Ok(value) => crate::go_terminal_text_panic::raise(value.to_string().as_bytes()),
            Err(other) => std::panic::resume_unwind(other),
        }
    }
}
`
