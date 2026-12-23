package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// The concrete map-frame renderer belongs to the same live Cell
// storage as the original env.Next. Its stock comparator is locally
// synchronous even before the coordinator has a whole-program serial
// map receipt. That local fact can participate in preparing that
// receipt, but is not permission to replace the stock map range.
type nativeVMFrameSortSource struct {
	c *Compiler
	init *closedPackageInitPlan
	frames *nativeVMIterFrames
	values *nativeVMValueRender
	path *nativeVMPathBoundaryReady
	method *types.Func
}

func prepareNativeVMFrameSortSource(c *Compiler, init *closedPackageInitPlan,
	frames *nativeVMIterFrames, values *nativeVMValueRender,
	path *nativeVMPathBoundaryReady,
	ownsMapData func(*Package,*ast.TypeSwitchStmt,*ast.CaseClause,*types.Var,*nativeVMValueRender)bool) *nativeVMFrameSortSource {
	if c == nil || init == nil || init.stockTestOnly ||
		c.closedPackageInit != nil && c.closedPackageInit != init ||
		frames == nil || frames.sort == nil || frames.sort.site == nil ||
		frames.tail == nil || frames.tail.live == nil || frames.tail.live.address == nil ||
		path == nil || path.source == nil || path.frameRust == "" ||
		path.source != frames.tail.boundary ||
		values == nil || values.family == nil || values.storage == nil || values.storage.wire == nil ||
		values.storage != path.source.stack || values.family.wire != values.storage.wire ||
		path.source.result == nil || ownsMapData == nil ||
		frames.tail.live.address.storage != path.source.stack {
		return nil
	}
	s := frames.sort
	p := s.pkg
	t := frames.tail
	if p == nil || p.Info == nil || p.Type == nil ||
		path.source.stack.wire.pkg != p ||
		s.arm != frames.object.arm || s.site.fill != frames.object.fill ||
		s.site.makeCall != frames.object.make || s.site.m != frames.object.value ||
		s.site.data != t.frames || s.site.row != path.source.result.frame ||
		s.site.key != path.source.result.key ||
		!s.owns(c,p,s.file,s.spec) || !ownsMapData(p,t.live.dispatch,s.arm,s.site.m,values) {
		return nil
	}
	// Reuse exactly the shared Cell's private Tail header; neither
	// the user Array tag nor an independently allocated frame layout.
	want := "crate::go_retained_vm_cell::Cell<"+ordinaryAnyRustType+
		",crate::go_slice::Slice<"+path.frameRust+">,"+ordinaryOwnedPullRustType+">"
	if strings.ReplaceAll(path.source.stack.cellRust, " ", "") != strings.ReplaceAll(want, " ", "") {
		return nil
	}
	parent := parentNodes(s.file)
	var decl *ast.FuncDecl
	for n := ast.Node(t.live.dispatch); n != nil; n = parent[n] {
		if _, lit := n.(*ast.FuncLit); lit {
			return nil
		}
		if d, ok := n.(*ast.FuncDecl); ok {
			decl = d
			break
		}
	}
	if decl == nil {
		return nil
	}
	method, _ := p.Info.Defs[decl.Name].(*types.Func)
	if method == nil || method.Pkg() != p.Type || logicalDecl(p,method) != decl ||
		method.Type().(*types.Signature).Recv() != path.source.stack.wire.env {
		return nil
	}
	return &nativeVMFrameSortSource{c,init,frames,values,path,method}
}

// A local, complete synchronous operation, not a physical import
// admission. The exact indexed comparator has two string assertions
// dominated by the original private row fill. It cannot call arbitrary
// Go or retain the map. The coordinator still requires finish below
// before recording ownership of this import.
func (q *nativeVMFrameSortSource) ownsSynchronous(p *Package, f *ast.File,
	spec *ast.ImportSpec, binding *types.PkgName) bool {
	if q == nil || q.frames == nil || q.frames.sort == nil || q.c == nil {
		return false
	}
	s := q.frames.sort
	return binding != nil && binding == s.binding && s.owns(q.c,p,f,spec)
}

type nativeVMFrameSortReady struct {
	source *nativeVMFrameSortSource
	serial *serialCommandMapWindows
	frames *nativeVMIterFramesReady
}

// This is the actual map header, not a promise that all map operations
// are pure. The exact prospect already proves the source Len, fresh
// make, zero cursor, complete fill, only private row writes, and the two
// raw string key comparisons. The selected command must also exclude
// a concurrent actor for that exact live map for the entire window.
func (q *nativeVMFrameSortSource) finish(serial *serialCommandMapWindows,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool,
	ownsArray func(*Package,*ast.CaseClause,*ast.RangeStmt,*ast.CallExpr)bool,
) *nativeVMFrameSortReady {
	if q == nil || q.frames == nil || q.frames.sort == nil || q.path == nil ||
		serial == nil || providers == nil || ownsArray == nil ||
		!serial.matchesStartup(q.c,q.init,providers) {
		return nil
	}
	s := q.frames.sort
	if len(s.site.makeCall.Args) != 2 ||
		!serial.ownsWindow(s.pkg,q.method,s.site.m,s.site.makeCall.Args[1],s.site.fill) {
		return nil
	}
	frames := q.frames.finish(q.c,q.path.frameRust,ownsArray,
		func(p *Package,sort *nativeVMSortProspect,arm *ast.CaseClause,fill *ast.RangeStmt)bool {
			return p == s.pkg && sort == s && arm == s.arm && fill == s.site.fill &&
				serial.ownsWindow(p,q.method,s.site.m,s.site.makeCall.Args[1],fill)
		})
	if frames == nil {
		return nil
	}
	return &nativeVMFrameSortReady{q,serial,frames}
}

// This is the final physical import owner. The caller cannot substitute
// the earlier diagnostic prospect for this completed renderer and window.
func (q *nativeVMFrameSortReady) owns(c *Compiler,p *Package,f *ast.File,spec *ast.ImportSpec)bool {
	return p != nil && p.Info != nil && spec != nil && q != nil && q.source != nil && q.source.c == c && q.serial != nil &&
		q.serial.c == c && q.serial.init == q.source.init && q.frames != nil &&
		q.frames.role == q.source.frames && q.frames.frame == q.source.path.frameRust &&
		q.source.ownsSynchronous(p,f,spec,checkedInitImport(p,spec))
}

// Rendering is separately gated on the same installed startup and live
// Cell/Any owner. None of the inspect/prepare predicates mark a runtime.
func (q *nativeVMFrameSortReady) installed(c *Compiler,stack *nativeVMStackEmitter,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool)bool {
	if q == nil || q.source == nil || c == nil || q.source.c != c || q.serial == nil ||
		c.closedPackageInit != q.source.init || stack == nil || stack.forks == nil ||
		stack.forks.values != q.source.values || !stack.active(c) ||
		providers == nil || !q.serial.matchesStartup(c,q.source.init,providers) {
		return false
	}
	s := q.source.frames.sort
	return q.owns(c,s.pkg,s.file,s.spec)
}

// Consume only the original map frame-producing suffix. The incoming
// collection binding is the same original typed map arm variable. The
// iterator dispatcher must retain the two preceding path/empty guards;
// the rest of the VM/Iter switch is deliberately not owned here.
// BTreeMap keys are already ordered by Str's Vec<u8> ordering. This
// produces the same uniquely sorted rows, one shallow selected value
// per original key, without exposing intermediate private row order.
func (q *nativeVMFrameSortReady) mapFill(e Emitter,stack *nativeVMStackEmitter,arm *ast.CaseClause, binding *types.Var,source string,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool)string {
	if !q.installed(e.c,stack,providers) || e.test || e.genericName != "" || arm != q.source.frames.object.arm || binding != q.source.frames.object.value ||
		e.p != q.source.frames.sort.pkg || source == "" {
		return ""
	}
	return q.frames.sortedMapFrameFill(e.p,arm,source)
}

func (q *nativeVMFrameSortReady) arrayFill(e Emitter,stack *nativeVMStackEmitter,arm *ast.CaseClause, binding *types.Var,source string,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool)string {
	if !q.installed(e.c,stack,providers) || e.test || e.genericName != "" || arm != q.source.frames.array.arm || binding != q.source.frames.array.value ||
		e.p != q.source.frames.sort.pkg || source == "" {
		return ""
	}
	return q.frames.arrayFrameFill(e.p,arm,source)
}

func (q *nativeVMFrameSortReady) ownsMapSuffix(p *Package, arm *ast.CaseClause, body []ast.Stmt)bool {
	if q == nil || q.source == nil || q.frames == nil || q.source.frames == nil {
		return false
	}
	s := q.source.frames.sort
	if p != s.pkg || arm != s.arm || len(arm.Body) != 6 || len(body) != 4 {
		return false
	}
	for i,stmt := range body {
		if stmt != arm.Body[i+2] {
			return false
		}
	}
	return true
}
