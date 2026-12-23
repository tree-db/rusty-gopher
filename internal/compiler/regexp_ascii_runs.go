package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp/syntax"
	"sort"
	"strings"
	"unicode"
)

const regexpASCIIRunFeature = "pinned regexp.FindAllString of exhaustive ASCII class runs"

type regexpRunMask [2]uint64

// For these complete disjoint partitions every leftmost nonempty match is
// just the longest run in the only class that contains its first rune.
func parseRegexpASCIIRuns(pattern string) (regexpRunMask, bool) {
	var mask regexpRunMask
	if len(pattern) > maxRegexpPattern {
		return mask, false
	}
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return mask, false
	}
	for re.Op == syntax.OpCapture {
		re = re.Sub[0]
	}
	if re.Op != syntax.OpAlternate || len(re.Sub) != 2 {
		return mask, false
	}
	type interval struct{ lo, hi rune }
	var all []interval
	var ascii []rune
	for _, one := range re.Sub {
		if one.Op != syntax.OpPlus || one.Flags&syntax.NonGreedy != 0 || len(one.Sub) != 1 {
			return mask, false
		}
		cc := one.Sub[0]
		if cc.Op != syntax.OpCharClass || cc.Flags&syntax.FoldCase != 0 ||
			len(cc.Rune) == 0 || len(cc.Rune) > 256 || len(cc.Rune)%2 != 0 {
			return mask, false
		}
		small := true
		for i := 0; i < len(cc.Rune); i += 2 {
			lo, hi := cc.Rune[i], cc.Rune[i+1]
			if lo < 0 || lo > hi || hi > unicode.MaxRune {
				return mask, false
			}
			small = small && hi < 128
			all = append(all, interval{lo, hi})
		}
		if small {
			if ascii != nil {
				return mask, false
			}
			ascii = cc.Rune
		}
	}
	if ascii == nil {
		return mask, false
	}
	sort.Slice(all, func(i, j int) bool { return all[i].lo < all[j].lo })
	var next rune
	for _, item := range all {
		if item.lo != next { // gap or overlap
			return mask, false
		}
		next = item.hi + 1
	}
	if next != unicode.MaxRune+1 {
		return mask, false
	}
	for i := 0; i < len(ascii); i += 2 {
		for r := ascii[i]; r <= ascii[i+1]; r++ {
			mask[r/64] |= uint64(1) << uint(r%64)
		}
	}
	return mask, true
}

type regexpASCIIRunSite struct {
	mask  regexpRunMask
	limit int64
}

type regexpASCIIRunPlan struct {
	decls   map[*ast.ValueSpec]bool
	imports map[*ast.ImportSpec]bool
	calls   map[*ast.CallExpr]regexpASCIIRunSite
	used    bool
}

type regexpASCIIRunOwner struct {
	factory      *ast.Ident
	imported     *types.PkgName
	decl         *ast.ValueSpec
	mask         regexpRunMask
	calls        map[*ast.CallExpr]regexpASCIIRunSite
	receivers    map[*ast.Ident]bool
	uncheckedUse bool
}

func (c *Compiler) regexpASCIIRunProducer(p *Package, vs *ast.ValueSpec) (*types.Var, *regexpASCIIRunOwner) {
	if len(vs.Names) != 1 || len(vs.Values) != 1 || vs.Names[0].Name == "_" || vs.Names[0].IsExported() {
		return nil, nil
	}
	v, ok := p.Info.Defs[vs.Names[0]].(*types.Var)
	if !ok || v.Parent() != p.Type.Scope() || !exactRegexType(v.Type()) {
		return nil, nil
	}
	call, ok := ast.Unparen(vs.Values[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || !c.exactRegexFunc(p, call, "MustCompile") ||
		!types.Identical(v.Type(), p.Info.TypeOf(call)) {
		return nil, nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	imported, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok {
		return nil, nil
	}
	pattern, ok := regexString(p, call.Args[0], maxRegexpPattern)
	if !ok {
		return nil, nil
	}
	mask, ok := parseRegexpASCIIRuns(pattern)
	if !ok {
		return nil, nil
	}
	return v, &regexpASCIIRunOwner{id, imported, vs, mask,
		map[*ast.CallExpr]regexpASCIIRunSite{}, map[*ast.Ident]bool{}, false}
}

func regexpASCIIRunSelect(p *Package, n *ast.CallExpr) (*ast.Ident, int64, bool) {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || len(n.Args) != 2 || n.Ellipsis.IsValid() || sel.Sel.Name != "FindAllString" ||
		!types.Identical(p.Info.TypeOf(n.Args[0]), types.Typ[types.String]) ||
		!types.Identical(p.Info.TypeOf(n.Args[1]), types.Typ[types.Int]) ||
		!types.Identical(p.Info.TypeOf(n), types.NewSlice(types.Typ[types.String])) {
		return nil, 0, false
	}
	m := p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 ||
		!exactRegexType(m.Recv()) || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "regexp" {
		return nil, 0, false
	}
	receiver, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, 0, false
	}
	val := p.Info.Types[n.Args[1]].Value
	if val == nil || val.Kind() != constant.Int {
		return nil, 0, false
	}
	limit, ok := constant.Int64Val(val)
	return receiver, limit, ok
}

// The literal pass has already proved these exact source expressions and
// its normal emitter consumes them. Share just their typed package tokens,
// not permission for any other use of a regexp import or its objects.
func (c *Compiler) admittedLiteralRegexpUses(p *Package) map[*ast.Ident]bool {
	if c.literalRegexp == nil {
		return nil
	}
	uses := make(map[*ast.Ident]bool)
	note := func(n *ast.CallExpr, methods ...string) {
		s, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if !ok {
			return
		}
		id, ok := ast.Unparen(s.X).(*ast.Ident)
		if !ok {
			return
		}
		for _, method := range methods {
			if c.exactRegexFunc(p, n, method) {
				uses[id] = true
				return
			}
		}
	}
	for call := range c.literalRegexp.values {
		note(call, "MatchString")
	}
	for a := range c.literalRegexp.bindings {
		if len(a.Rhs) == 1 {
			if call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr); ok {
				note(call, "Compile", "MustCompile")
			}
		}
	}
	return uses
}

// Install only when each reference to the exact private global is an
// admitted synchronous method call. Keep all other regexp owners on their
// existing path, including rebindings, method values and stored receivers.
func (c *Compiler) planRegexpASCIIRuns(p *Package) *regexpASCIIRunPlan {
	all := map[*types.Var]*regexpASCIIRunOwner{}
	for _, f := range p.Files {
		physical := c.fs.File(f.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			continue
		}
		for _, raw := range f.Decls {
			g, ok := raw.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, a := range g.Specs {
				v, t := c.regexpASCIIRunProducer(p, a.(*ast.ValueSpec))
				if v != nil {
					all[v] = t
				}
			}
		}
	}
	if len(all) == 0 {
		return nil
	}
	for _, f := range p.Files {
		physical := c.fs.File(f.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			continue
		}
		for _, raw := range f.Decls {
			fd, ok := raw.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Recv != nil || fd.Type.TypeParams != nil || fd.Name.Name == "init" {
				continue
			}
			ast.Inspect(fd.Body, func(node ast.Node) bool {
				if _, closure := node.(*ast.FuncLit); closure {
					return false
				}
				n, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, limit, ok := regexpASCIIRunSelect(p, n)
				if ok {
					v, _ := p.Info.Uses[id].(*types.Var)
					if own := all[v]; own != nil {
						own.receivers[id] = true
						own.calls[n] = regexpASCIIRunSite{own.mask, limit}
					}
				}
				return true
			})
		}
	}
	approvedFactories := map[*ast.Ident]bool{}
	for id, obj := range p.Info.Uses {
		if v, ok := obj.(*types.Var); ok {
			if a := all[v]; a != nil && !a.receivers[id] {
				a.uncheckedUse = true
			}
		}
	}
	for _, own := range all {
		if !own.uncheckedUse && len(own.calls) != 0 {
			approvedFactories[own.factory] = true
		}
	}
	// The import is scoped to this file. Do not grant unrelated new regexp
	// calls immunity from the ordinary import gate just because one producer
	// of the same standard package is known.
	approvedImports := map[*types.PkgName]*ast.ImportSpec{}
	approvedLiteral := c.admittedLiteralRegexpUses(p)
	for _, f := range p.Files {
		for _, im := range f.Imports {
			pkg := p.Info.PkgNameOf(im)
			if pkg == nil || pkg.Imported().Path() != "regexp" {
				continue
			}
			closed, seen := true, false
			for id, obj := range p.Info.Uses {
				if obj != pkg {
					continue
				}
				seen = seen || approvedFactories[id]
				closed = closed && (approvedFactories[id] || approvedLiteral[id])
			}
			if seen && closed {
				approvedImports[pkg] = im
			}
		}
	}
	pn := &regexpASCIIRunPlan{map[*ast.ValueSpec]bool{}, map[*ast.ImportSpec]bool{}, map[*ast.CallExpr]regexpASCIIRunSite{}, false}
	for _, own := range all {
		im := approvedImports[own.imported]
		if own.uncheckedUse || im == nil || len(own.calls) == 0 {
			continue
		}
		pn.decls[own.decl], pn.imports[im] = true, true
		for n, v := range own.calls {
			pn.calls[n] = v
		}
	}
	if len(pn.calls) == 0 {
		return nil
	}
	return pn
}

func (c *Compiler) collectRegexpASCIIRuns() {
	if !c.stockLiteralRegexp || c.pkgs["regexp"] != nil || c.rustLayout != nil {
		return
	}
	pn := &regexpASCIIRunPlan{map[*ast.ValueSpec]bool{}, map[*ast.ImportSpec]bool{}, map[*ast.CallExpr]regexpASCIIRunSite{}, false}
	var first token.Pos
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		packagePlan := c.planRegexpASCIIRuns(p)
		if packagePlan == nil {
			continue
		}
		for d := range packagePlan.decls {
			pn.decls[d] = true
			if !first.IsValid() || d.Pos() < first {
				first = d.Pos()
			}
		}
		for im := range packagePlan.imports {
			pn.imports[im] = true
		}
		for call, site := range packagePlan.calls {
			pn.calls[call] = site
		}
	}
	if !first.IsValid() {
		return
	}
	if c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" {
		c.bad(first, "append-profile", regexpASCIIRunFeature+" requires "+heapMode)
	}
	if !c.literalNumericProfile() {
		c.bad(first, "unsupported", regexpASCIIRunFeature+" requires exact unoverlaid Go1.26.3 linux/amd64-v1")
	}
	if c.stdlibCallAudit != nil {
		c.bad(first, "unsupported", regexpASCIIRunFeature+" has no complete stdlib-call catalog entry")
	}
	c.regexpASCIIRuns = pn
}

func (e Emitter) emitRegexpASCIIRunCall(n *ast.CallExpr) string {
	pn := e.c.regexpASCIIRuns
	if pn == nil {
		return ""
	}
	site, ok := pn.calls[n]
	if !ok {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(n, regexpASCIIRunFeature+" requires ordinary production code")
	}
	e.c.usesSlice, pn.used = true, true
	return fmt.Sprintf("crate::go_regexp_ascii_runs::find_all_string(%s,%di64,%du64,%du64)",
		e.eval(n.Args[0], types.Typ[types.String]), site.limit, site.mask[0], site.mask[1])
}

func (c *Compiler) emitRegexpASCIIRunRuntime(top *strings.Builder) {
	if c.regexpASCIIRuns == nil || !c.regexpASCIIRuns.used {
		return
	}
	pins := map[string]string{
		"src/regexp/regexp.go":            "addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772",
		"src/regexp/syntax/perl_groups.go": "d060a0645b60b210eaec7c3dba6d554dc297c14fe71cdbcc9c25b4fc7562c3a4",
	}
	for _, p := range []string{"src/regexp/regexp.go", "src/regexp/syntax/perl_groups.go"} {
		data, err := os.ReadFile(filepath.Join(c.heapGoRoot, p))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != pins[p] {
			fail("regexp-ascii-runs-source", "pinned Go regexp source differs: "+p)
		}
	}
	meta, err := json.MarshalIndent(struct {
		Profile string            `json:"profile"`
		Go      map[string]string `json:"go_source_sha256"`
	}{"go1.26.3-linux-amd64-v1-heap", pins}, "", "  ")
	if err != nil {
		fail("regexp-ascii-runs-source", err.Error())
	}
	c.files["go2rust-regexp-ascii-runs.json"] = append(meta, '\n')
	c.emitGo1263Licenses()
	top.WriteString("mod go_regexp_ascii_runs;\n")
	c.files["src/go_regexp_ascii_runs.rs"] = []byte(regexpASCIIRunsRust)
}

const regexpASCIIRunsRust = `use crate::go_slice::Slice;
use crate::go_string::Str;

fn member(byte: u8, low: u64, high: u64) -> bool {
    if byte >= 128 { return false; }
    let word = if byte < 64 { low } else { high };
    word & (1u64 << (byte & 63)) != 0
}

pub(crate) fn find_all_string(input: Str, count: i64, low: u64, high: u64) -> Slice<Str> {
    let mut out = Slice::default();
    let bytes = input.bytes();
    if count == 0 || bytes.is_empty() { return out; }

    // Regexp.FindAllString starts at cap 10 on the first match and grows
    // by one Go string header at a time with pointer-scanned classes.
    out = Slice::make(0, Some(10));
    let mut start = 0;
    let mut remaining = count;
    while start < bytes.len() && remaining != 0 {
        let category = member(bytes[start], low, high);
        let mut end = start + 1;
        while end < bytes.len() && member(bytes[end], low, high) == category { end += 1; }
        out = out.append_values(vec![input.view(Some(start), Some(end))], 16, true);
        start = end;
        if remaining > 0 { remaining -= 1; }
    }
    out
}
`
