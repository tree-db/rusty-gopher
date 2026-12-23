package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The only prospective reflect corridor compares two live, retained Go
// collection headers. No uintptr value is represented, stored or exposed.
// This object cannot authorize emission or removal of other reflect imports.
type nativePathReflectProspect struct {
	c         *Compiler
	root      string
	pkg       *Package
	file      *ast.File
	spec      *ast.ImportSpec
	binding   *types.PkgName
	outer     *ast.TypeSwitchStmt
	inner     *ast.TypeSwitchStmt
	bind      *ast.AssignStmt
	ret       *ast.ReturnStmt
	operands  [2]ast.Expr
	valueUses [2]*ast.Ident
}

func (q *nativePathReflectProspect) owns(c *Compiler, p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && spec != nil &&
		q.c == c && q.pkg == p && q.file == f && q.spec == spec && q.root == c.heapGoRoot &&
		q.binding == checkedInitImport(p, spec) && c.heapProfileName == heapMode && c.heapClasses != "" &&
		c.pkgs["reflect"] == nil
}

func (c *Compiler) prepareNativePathReflectProspect(p *Package) *nativePathReflectProspect {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || p.ForTest != "" ||
		c.pkgs[p.ImportPath] != p || c.testOnly[p.ImportPath] || c.pkgs["reflect"] != nil ||
		c.rustLayout != nil || c.stdlibCallAudit != nil || !filepath.IsAbs(c.heapGoRoot) ||
		c.heapProfileName != heapMode || c.heapClasses == "" {
		return nil
	}
	found := selectNativePathReflectProspect(p, func(index int, f *ast.File) bool {
		return c.explicitInitSelectedFile(p, index, f)
	})
	if found == nil || !pinnedNativePathReflectSources(c.heapGoRoot) {
		return nil
	}
	found.c, found.root = c, c.heapGoRoot
	return found
}

func selectNativePathReflectProspect(p *Package, selected func(int, *ast.File) bool) *nativePathReflectProspect {
	var found *nativePathReflectProspect
	for index, f := range p.Files {
		if !selected(index, f) {
			continue
		}
		for _, im := range f.Imports {
			if im.Path == nil {
				continue
			}
			path, err := strconv.Unquote(im.Path.Value)
			if err != nil || path != "reflect" {
				continue
			}
			next := nativePathReflectUses(p, f, im)
			if next == nil {
				continue // unrelated physical binding retains its own refusal
			}
			if found != nil {
				return nil // only one admitted matching physical owner
			}
			found = next
		}
	}
	return found
}

func nativePathReflectUses(p *Package, f *ast.File, im *ast.ImportSpec) *nativePathReflectProspect {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	b := checkedInitImport(p, im)
	if b == nil || b.Pkg() != p.Type || b.Imported() == nil || b.Imported().Path() != "reflect" {
		return nil
	}
	member := false
	for _, spec := range f.Imports {
		member = member || spec == im
	}
	if !member {
		return nil
	}
	provider := b.Imported()
	t, _ := provider.Scope().Lookup("Value").(*types.TypeName)
	makeValue, _ := provider.Scope().Lookup("ValueOf").(*types.Func)
	if t == nil || t.IsAlias() || makeValue == nil || makeValue.Pkg() != provider || t.Pkg() != provider {
		return nil
	}
	n, _ := t.Type().(*types.Named)
	sig, _ := makeValue.Type().(*types.Signature)
	if n == nil || n.Obj() != t || sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) || !types.Identical(sig.Results().At(0).Type(), n) {
		return nil
	}
	ptr := checkedNativeReflectMethod(n, "Pointer", types.Typ[types.Uintptr])
	length := checkedNativeReflectMethod(n, "Len", types.Typ[types.Int])
	if ptr == nil || length == nil {
		return nil
	}
	parents := parentNodes(f)
	var site *nativePathReflectProspect
	for raw := range ast.Preorder(f) {
		a, _ := raw.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 2 {
			continue
		}
		cs, _ := parents[a].(*ast.CaseClause)
		if !nativeReflectCollectionCase(p, cs) || len(cs.Body) != 2 || cs.Body[0] != a {
			continue
		}
		innerBody, _ := parents[cs].(*ast.BlockStmt)
		inner, _ := parents[innerBody].(*ast.TypeSwitchStmt)
		outerCase, _ := parents[inner].(*ast.CaseClause)
		if !nativeReflectCollectionCase(p, outerCase) || inner == nil || inner.Init != nil ||
			len(outerCase.Body) != 1 || outerCase.Body[0] != inner {
			continue
		}
		outerBody, _ := parents[outerCase].(*ast.BlockStmt)
		outer, _ := parents[outerBody].(*ast.TypeSwitchStmt)
		if outer == nil || outer.Init != nil || nativeReflectSwitchInput(outer, true) == nil {
			continue
		}
		innerSource := nativeReflectSwitchInput(inner, false)
		leftSource, _ := p.Info.Implicits[outerCase].(*types.Var)
		if innerSource == nil || leftSource == nil || !exactRecursiveEmptyInterface(leftSource.Type()) ||
			!exactRecursiveEmptyInterface(p.Info.TypeOf(innerSource)) {
			continue
		}
		rightID, _ := ast.Unparen(innerSource).(*ast.Ident)
		rightSource, _ := p.Info.Uses[rightID].(*types.Var)
		if rightSource == nil || leftSource == rightSource {
			continue
		}
		q := &nativePathReflectProspect{pkg: p, file: f, spec: im, binding: b, outer: outer, inner: inner, bind: a}
		var targets [2]*types.Var
		sources := [2]*types.Var{leftSource, rightSource}
		ok := true
		for i, rhs := range a.Rhs {
			id, _ := ast.Unparen(a.Lhs[i]).(*ast.Ident)
			targets[i], _ = p.Info.Defs[id].(*types.Var)
			call, _ := ast.Unparen(rhs).(*ast.CallExpr)
			if targets[i] == nil || !types.Identical(targets[i].Type(), n) ||
				call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !nativeReflectRef(p, call.Args[0], sources[i]) {
				ok = false
				break
			}
			sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if sel == nil || p.Info.Selections[sel] != nil || p.Info.Uses[sel.Sel] != makeValue {
				ok = false
				break
			}
			qual, _ := ast.Unparen(sel.X).(*ast.Ident)
			if qual == nil || p.Info.Uses[qual] != b {
				ok = false
				break
			}
			q.operands[i], q.valueUses[i] = call.Args[0], qual
		}
		r, _ := cs.Body[1].(*ast.ReturnStmt)
		if !ok || r == nil || len(r.Results) != 1 {
			continue
		}
		and, _ := ast.Unparen(r.Results[0]).(*ast.BinaryExpr)
		if and == nil || and.Op != token.LAND ||
			!nativeReflectEqualMethods(p, and.X, targets, ptr) || !nativeReflectEqualMethods(p, and.Y, targets, length) {
			continue
		}
		q.ret = r
		if site != nil {
			return nil
		}
		site = q
	}
	if site == nil {
		return nil
	}
	uses := 0
	for id, object := range p.Info.Uses {
		if object != b {
			continue
		}
		if id != site.valueUses[0] && id != site.valueUses[1] {
			return nil
		}
		uses++
	}
	if uses != 2 {
		return nil
	}
	return site
}

func checkedNativeReflectMethod(value *types.Named, name string, result types.Type) *types.Func {
	s := types.NewMethodSet(value).Lookup(nil, name)
	if s == nil || len(s.Index()) != 1 {
		return nil
	}
	f, _ := s.Obj().(*types.Func)
	if f == nil || f.Pkg() != value.Obj().Pkg() {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), value) ||
		sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), result) {
		return nil
	}
	return f
}

func nativeReflectCollectionCase(p *Package, cs *ast.CaseClause) bool {
	if cs == nil || len(cs.List) != 2 {
		return false
	}
	tags := [2]string{}
	for i, x := range cs.List {
		if !p.Info.Types[x].IsType() {
			return false
		}
		tags[i] = ordinaryAnyCollectionTag(p.Info.TypeOf(x))
	}
	return tags == [2]string{"Array", "Object"} || tags == [2]string{"Object", "Array"}
}

func nativeReflectSwitchInput(s *ast.TypeSwitchStmt, bind bool) ast.Expr {
	var raw ast.Expr
	if bind {
		a, _ := s.Assign.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil
		}
		raw = a.Rhs[0]
	} else {
		x, _ := s.Assign.(*ast.ExprStmt)
		if x == nil {
			return nil
		}
		raw = x.X
	}
	a, _ := ast.Unparen(raw).(*ast.TypeAssertExpr)
	if a == nil || a.Type != nil {
		return nil
	}
	return a.X
}

func nativeReflectRef(p *Package, expr ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	return id != nil && v != nil && p.Info.ObjectOf(id) == v
}

func nativeReflectEqualMethods(p *Package, expr ast.Expr, vars [2]*types.Var, fn *types.Func) bool {
	b, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if b == nil || b.Op != token.EQL {
		return false
	}
	for i, x := range [2]ast.Expr{b.X, b.Y} {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
			return false
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil || !nativeReflectRef(p, sel.X, vars[i]) {
			return false
		}
		s := p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || s.Obj() != fn || len(s.Index()) != 1 {
			return false
		}
	}
	return true
}

// Exact Go1.26.3 provider source inventory (including inert architecture
// alternatives). This binds the real stock Pointer/Len meaning; it does not
// claim the allocator or other reflect users have been translated.
var nativePathReflectPins = map[string]struct {
	n int64
	h string
}{
	"abi.go": {15385, "a62034c1299fd4ba11a40ca398345f317038c40bb6c774daa7594ccf12816d9f"},
	"arena.go": {574, "076dacdeb649ee6daeff0666b96e9935a51ada8a18a518b2ae9445d08cc23894"},
	"asm_386.s": {1099, "5810f0d8c143eb8ca79d07f191d0d0d9f75bf8b5132b935c69793e6013374b49"},
	"asm_amd64.s": {2830, "1a32c662e94b681985a500708c79cc33854e186f4095108b95540b0aaec538a6"},
	"asm_arm.s": {1156, "3511c0431f8acccb8b693139de94e877f344d9efa7db2636ee9266d8cfa60673"},
	"asm_arm64.s": {2833, "695304e15fbcd8f3681ae9a0a7f32955e52784677b33d6b64c6c09ee65a9a427"},
	"asm_loong64.s": {2773, "55da6a8cdf01f661bbcf06a959ee1e4a926deb539db0d1614ae266e5803efd79"},
	"asm_mips64x.s": {1191, "5c6efa750fc0dec23fe17042125f7bcab3466baa6e54110046fc2e54a0acc21e"},
	"asm_mipsx.s": {1183, "5a994998cd5a454f01bfe9f3e719c40f1916e27cd9f4cd9f72cfdcce7790e878"},
	"asm_ppc64x.s": {3394, "ef812e8ac16e98bce3347a266cb28144000827e187c6682800ec7800aaa09091"},
	"asm_riscv64.s": {2643, "d484acb2e8baddb965567d3e247f7be5dde488cc7cd80432c8910c6bb6532e08"},
	"asm_s390x.s": {2875, "06e6d91cfe9f16b63d807b84f12d8f99de760046f9dc7aa3d278b6f0953ac659"},
	"asm_wasm.s": {1175, "11f8364514b80695b0dc14d372202c14c8e81ad150d01bbaf1d68537d68e74b9"},
	"badlinkname.go": {4604, "51e6f422e442cd7c091d5c67e47b505ba7c59b0cd26017246d084221decad82c"},
	"deepequal.go": {7598, "e4615c50434192fa65a53c6ccaaa060da744f67baad2778153015d9f4cb26cbe"},
	"float32reg_generic.go": {691, "225b092a447b002cf4b818e5c01d28dbd1e4d1bb30b681a840aa7f3f7c7781d0"},
	"float32reg_ppc64x.s": {838, "4173e1eed269d8bfd1a62c47d27ae2c3ac0315fd40621537eab61a92205d60d4"},
	"float32reg_riscv64.s": {794, "938f2f00c78375993ece641b9ac1992838bb1b3e1b3ef1a9cdf24f5d993031a3"},
	"float32reg_s390x.s": {901, "ad0bcc4242df5acfe418c71094945bd064ad0d2424a41726760204538a9d3c91"},
	"iter.go": {4342, "78128c2b362102626bcdd579a553543f3e5a7be6ab6a02d04e0662a3fcbd71f0"},
	"makefunc.go": {6355, "7b56f50cc2ca5dc2bfdd65977cf7501d049d9e66925cef0baa9e8be42689def9"},
	"map.go": {12515, "48f44acf853d0b06fe3ae5af4955934d736fda4926026c68b8faa073c7d2b8d4"},
	"stubs_ppc64x.go": {292, "517e0b94732c7cadf8c7bd932ba24daeeee96682568104269db2d4d4fbf1a180"},
	"stubs_riscv64.go": {263, "527e39c48996dba01f08b02713e426b1704fa6c8373400cdcd68e850df5719d9"},
	"stubs_s390x.go": {281, "5d103c22f81768e1aadc7d1ed5be669914c8d6d9246dcce5518f533b32eafcfe"},
	"swapper.go": {2042, "5d8467c8475770fac34d48536e36e40d4251612af2d5a7d96f19fff1c7d4ba99"},
	"type.go": {83779, "d2c31904f1027eeca56fba323fcaca1e16d63f45e34c850e1f39c1790a4fb7a1"},
	"value.go": {118819, "7b93df76cdaa42211f5568780cea85b0f4a117ce177def008370da20e6d7b237"},
	"visiblefields.go": {3037, "287edc70dd44cb440aa267eb9ca3164c89c80b25af69abc1589728fbf82ad810"},
}

func pinnedNativePathReflectSources(root string) bool {
	dir := filepath.Join(root, "src", "reflect")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	count := 0
	for _, ent := range entries {
		name := ent.Name()
		if strings.HasSuffix(name, "_test.go") || !strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, ".s") {
			continue
		}
		pin, ok := nativePathReflectPins[name]
		if !ok || !ent.Type().IsRegular() {
			return false
		}
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return false
		}
		stat, statErr := f.Stat()
		h := sha256.New()
		n, readErr := io.Copy(h, io.LimitReader(f, pin.n+1))
		closeErr := f.Close()
		if statErr != nil || !stat.Mode().IsRegular() || stat.Size() != pin.n ||
			readErr != nil || closeErr != nil || n != pin.n || fmt.Sprintf("%x", h.Sum(nil)) != pin.h {
			return false
		}
		count++
	}
	return count == len(nativePathReflectPins)
}
