package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

const (
	jsonV2BufferPath        = "encoding/json/v2"
	jsonV2BufferFeature     = jsonV2BufferPath + ".MarshalWrite"
	jsonV2MapMarshalFeature = jsonV2BufferPath + ".Marshal"
)

type jsonV2MarshalKind uint8

const (
	jsonV2MarshalMap jsonV2MarshalKind = 1 << iota
	jsonV2MarshalBool
	jsonV2MarshalInt
	jsonV2MarshalFloat
	jsonV2MarshalString
	jsonV2MarshalStrings
	jsonV2MarshalRecord
)

type jsonV2BufferSite struct {
	decodeIndexes map[*ast.IndexExpr]jsonV2DecodeIndex
	dest   *types.Var // MarshalWrite buffer
	decode ast.Expr  // directly addressed zero record for Unmarshal
	decodeReader bool // exact strings.NewReader of site.arg
	result *types.Var // Marshal byte slice, observed only by string conversions
	mapv   *types.Var
	arg    ast.Expr
	kind   jsonV2MarshalKind
	record *jsonV2RecordPlan
}

type jsonV2BufferPlan struct {
	imports      map[*ast.ImportSpec]bool
	sites        map[*ast.AssignStmt]jsonV2BufferSite
	wrote        bool
	read         bool
	readReader   bool
	readBytes    bool
	decodeIndexes map[*ast.IndexExpr]jsonV2DecodeIndex
	anyEmitted   bool
	anyStmts     map[ast.Stmt]jsonV2AnyOp
	marshalKinds jsonV2MarshalKind
	records      map[*types.Named]bool
}

// Record ordinary rows and alternates from the loader before it skips variants.
func isJSONV2BufferListRow(p GoPackage) bool {
	path, _, _ := strings.Cut(p.ImportPath, " [")
	_, byPath := stockJSONV2BufferPackages[path]
	_, byTest := stockJSONV2BufferPackages[p.ForTest]
	return byPath || byTest
}

func jsonV2BufferASCII(s string) bool {
	if len(s) > 256 {
		return false
	}
	for i := range len(s) {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

func jsonV2BufferLiteral(p *Package, x ast.Expr) bool {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || len(lit.Elts) > 64 || !types.Identical(p.Info.TypeOf(lit), types.NewMap(types.Typ[types.String], types.Typ[types.Int])) {
		return false
	}
	for _, elt := range lit.Elts {
		pair, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		k, v := p.Info.Types[pair.Key].Value, p.Info.Types[pair.Value].Value
		if k == nil || k.Kind() != constant.String || !jsonV2BufferASCII(constant.StringVal(k)) || v == nil || v.Kind() != constant.Int {
			return false
		}
		if _, ok := constant.Int64Val(v); !ok {
			return false
		}
	}
	return true
}

// A fresh, single-use local makes its literal's contents a proof of the
// argument, not a substitute for evaluating the actual Go argument.
func jsonV2LiteralOrigin(p *Package, arg ast.Expr, body *ast.BlockStmt, stop *ast.AssignStmt) (*types.Var, ast.Expr) {
	payload, _ := ast.Unparen(arg).(*ast.Ident)
	if payload == nil {
		return nil, nil
	}
	v, _ := p.Info.Uses[payload].(*types.Var)
	if v == nil {
		return nil, nil
	}
	for id, obj := range p.Info.Uses {
		if obj == v && id != payload {
			return nil, nil
		}
	}
	for _, before := range body.List {
		if before == stop {
			break
		}
		a, ok := before.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		if id, ok := a.Lhs[0].(*ast.Ident); ok && p.Info.Defs[id] == v {
			return v, a.Rhs[0]
		}
	}
	return nil, nil
}

func jsonV2ClosedIntMap(p *Package, arg ast.Expr, body *ast.BlockStmt, stop *ast.AssignStmt) *types.Var {
	mapType := types.NewMap(types.Typ[types.String], types.Typ[types.Int])
	if !types.Identical(p.Info.TypeOf(arg), mapType) {
		return nil
	}
	v, origin := jsonV2LiteralOrigin(p, arg, body, stop)
	if v == nil || !jsonV2BufferLiteral(p, origin) {
		return nil
	}
	return v
}

func jsonV2ValidTextConstant(p *Package, arg ast.Expr) bool {
	v := p.Info.Types[arg].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	s := constant.StringVal(v)
	return len(s) <= 4096 && utf8.ValidString(s)
}

func jsonV2StringListLiteral(p *Package, arg ast.Expr) bool {
	lit, ok := ast.Unparen(arg).(*ast.CompositeLit)
	if !ok || len(lit.Elts) > 64 || !types.Identical(p.Info.TypeOf(lit), types.NewSlice(types.Typ[types.String])) {
		return false
	}
	for _, entry := range lit.Elts {
		// A keyed literal can introduce holes. The first slice profile
		// operates on ordinary, finite, dense literal elements only.
		if _, keyed := entry.(*ast.KeyValueExpr); keyed || !jsonV2ValidTextConstant(p, entry) {
			return false
		}
	}
	return true
}

// Match the ordinary constant emitter's nearest binary64 conversion and
// positive constant zero, without opting this JSON-only value into the
// independent runtime-float profile.
func jsonV2FiniteFloatBits(v constant.Value) (uint64, bool) {
	if v == nil || (v.Kind() != constant.Int && v.Kind() != constant.Float) {
		return 0, false
	}
	f, _ := constant.Float64Val(v)
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, false
	}
	if f == 0 {
		return 0, true // Go has no negative constant zero.
	}
	return math.Float64bits(f), true
}

func jsonV2MarshalArgument(p *Package, arg ast.Expr, body *ast.BlockStmt, stop *ast.AssignStmt) (jsonV2MarshalKind, *types.Var) {
	t := types.Default(p.Info.TypeOf(arg))
	switch {
	case types.Identical(t, types.Typ[types.Bool]):
		return jsonV2MarshalBool, nil
	case types.Identical(t, types.Typ[types.Int]):
		return jsonV2MarshalInt, nil
	case types.Identical(t, types.Typ[types.Float64]):
		if _, ok := jsonV2FiniteFloatBits(p.Info.Types[arg].Value); ok {
			return jsonV2MarshalFloat, nil
		}
	case types.Identical(t, types.Typ[types.String]):
		if jsonV2ValidTextConstant(p, arg) {
			return jsonV2MarshalString, nil
		}
	case types.Identical(t, types.NewSlice(types.Typ[types.String])):
		if jsonV2StringListLiteral(p, arg) {
			return jsonV2MarshalStrings, nil
		}
		v, origin := jsonV2LiteralOrigin(p, arg, body, stop)
		if v != nil && jsonV2StringListLiteral(p, origin) {
			return jsonV2MarshalStrings, nil
		}
	default:
		if m := jsonV2ClosedIntMap(p, arg, body, stop); m != nil {
			return jsonV2MarshalMap, m
		}
	}
	return 0, nil
}

func (c *Compiler) jsonV2MarshalSite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, jsonV2BufferSite, bool) {
	var site jsonV2BufferSite
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return nil, site, false
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != jsonV2BufferPath || f.Pkg().Scope().Lookup("Marshal") != f {
		return nil, site, false
	}
	sig := f.Type().(*types.Signature)
	byteSlice := types.NewSlice(types.Typ[types.Uint8])
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), byteSlice) || !goError(sig.Results().At(1).Type()) {
		return nil, site, false
	}
	stmt, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if stmt == nil || stmt.Tok != token.DEFINE || len(stmt.Lhs) != 2 || len(stmt.Rhs) != 1 || ast.Unparen(stmt.Rhs[0]) != call {
		return nil, site, false
	}
	out, _ := stmt.Lhs[0].(*ast.Ident)
	drop, _ := stmt.Lhs[1].(*ast.Ident)
	body, _ := parent[stmt].(*ast.BlockStmt)
	fn, _ := parent[body].(*ast.FuncDecl)
	if out == nil || out.Name == "_" || drop == nil || drop.Name != "_" || fn == nil || fn.Body != body || fn.Recv != nil || fn.Type.TypeParams != nil {
		return nil, site, false
	}
	site.result, _ = p.Info.Defs[out].(*types.Var)
	site.arg = call.Args[0]
	site.kind, site.mapv = jsonV2MarshalArgument(p, site.arg, body, stmt)
	if site.kind == 0 {
		site.record = jsonV2LocalRecord(p, p.Info.TypeOf(site.arg))
		if site.record != nil {
			// Even a JSON-invisible private edge can change the pointer ABI.
			// The record runtime takes go_ptr::Ptr, not RecursivePtr.
			if c.recursiveRecords[site.record.typ] != nil {
				return nil, site, false
			}
			site.kind = jsonV2MarshalRecord
		}
	}
	if site.result == nil || !types.Identical(site.result.Type(), byteSlice) || site.kind == 0 {
		return nil, site, false
	}
	seen := false
	for id, obj := range p.Info.Uses {
		if obj != site.result {
			continue
		}
		seen = true
		host := fixtureOuter(id, parent)
		cast, _ := parent[host].(*ast.CallExpr)
		if cast == nil || len(cast.Args) != 1 || cast.Args[0] != host || cast.Ellipsis.IsValid() ||
			!p.Info.Types[cast.Fun].IsType() || !types.Identical(p.Info.TypeOf(cast.Fun), types.Typ[types.String]) {
			return nil, site, false
		}
		// Only the materialized string value can escape; no slice alias,
		// header observations, mutation, or capture of the backing bytes.
		for n := ast.Node(cast); n != body; n = parent[n] {
			switch n.(type) {
			case nil, *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
				return nil, site, false
			}
		}
	}
	return stmt, site, seen
}

// The two initializers dominate the call in one ordinary body. The local map
// is only read by this call, and the buffer cannot be copied or escaped.
func (c *Compiler) jsonV2BufferSite(p *Package, call *ast.CallExpr, parent map[ast.Node]ast.Node) (*ast.AssignStmt, jsonV2BufferSite, bool) {
	var site jsonV2BufferSite
	if call == nil || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil, site, false
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != jsonV2BufferPath || f.Pkg().Scope().Lookup("MarshalWrite") != f {
		return nil, site, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 || !goError(sig.Results().At(0).Type()) {
		return nil, site, false
	}
	stmt, _ := parent[fixtureOuter(call, parent)].(*ast.AssignStmt)
	if stmt == nil || stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 || ast.Unparen(stmt.Rhs[0]) != call {
		return nil, site, false
	}
	blank, _ := stmt.Lhs[0].(*ast.Ident)
	body, _ := parent[stmt].(*ast.BlockStmt)
	fn, _ := parent[body].(*ast.FuncDecl)
	if blank == nil || blank.Name != "_" || fn == nil || fn.Body != body || fn.Recv != nil || fn.Type.TypeParams != nil {
		return nil, site, false
	}
	addr, _ := ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return nil, site, false
	}
	buf, _ := ast.Unparen(addr.X).(*ast.Ident)
	if buf == nil {
		return nil, site, false
	}
	site.dest, _ = p.Info.Uses[buf].(*types.Var)
	site.mapv = jsonV2ClosedIntMap(p, call.Args[1], body, stmt)
	e := Emitter{c: c, p: p}
	if site.dest == nil || site.mapv == nil || !e.byteBufferValue(site.dest.Type()) {
		return nil, site, false
	}

	zero := false
	for _, before := range body.List {
		if before == stmt {
			break
		}
		if d, ok := before.(*ast.DeclStmt); ok {
			if g, ok := d.Decl.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, spec := range g.Specs {
					v := spec.(*ast.ValueSpec)
					if v.Type != nil && len(v.Names) == 1 && len(v.Values) == 0 && p.Info.Defs[v.Names[0]] == site.dest {
						zero = true
					}
				}
			}
		}
	}
	if !zero {
		return nil, site, false
	}
	for id, obj := range p.Info.Uses {
		if obj == site.dest && id != buf && !jsonV2BufferLocalMethod(p, id, body, parent) {
			return nil, site, false
		}
	}
	return stmt, site, true
}

func jsonV2BufferLocalMethod(p *Package, id *ast.Ident, body *ast.BlockStmt, parent map[ast.Node]ast.Node) bool {
	host := fixtureOuter(id, parent)
	selectExpr, _ := parent[host].(*ast.SelectorExpr)
	if selectExpr == nil || selectExpr.X != host {
		return false
	}
	selected := p.Info.Selections[selectExpr]
	host = fixtureOuter(selectExpr, parent)
	call, _ := parent[host].(*ast.CallExpr)
	if selected == nil || selected.Kind() != types.MethodVal || call == nil || call.Fun != host || call.Ellipsis.IsValid() {
		return false
	}
	m, _ := selected.Obj().(*types.Func)
	if m == nil || m.Pkg() == nil || m.Pkg().Path() != "bytes" ||
		!(m.Name() == "Write" && len(call.Args) == 1 || m.Name() == "String" && len(call.Args) == 0) {
		return false
	}
	for n := ast.Node(call); n != body; n = parent[n] {
		switch n.(type) {
		case nil, *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		}
	}
	return true
}

func (c *Compiler) collectJSONV2Buffers() {
	if c.pkgs[jsonV2BufferPath] != nil || c.pkgs["bytes"] != nil || c.heapProfileName != "" || len(c.jsonV2BufferPackages) == 0 {
		return
	}
	plan := &jsonV2BufferPlan{imports: map[*ast.ImportSpec]bool{}, sites: map[*ast.AssignStmt]jsonV2BufferSite{}, records: map[*types.Named]bool{}, anyStmts: map[ast.Stmt]jsonV2AnyOp{}, decodeIndexes: map[*ast.IndexExpr]jsonV2DecodeIndex{}}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			if strings.HasSuffix(c.fs.Position(file.Pos()).Filename, "_test.go") {
				continue
			}
			for _, im := range file.Imports {
				if im.Path.Value != `"encoding/json/v2"` || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
					continue
				}
				obj := p.Info.Implicits[im]
				if im.Name != nil {
					obj = p.Info.Defs[im.Name]
				}
				pn, _ := obj.(*types.PkgName)
				if pn == nil || pn.Imported().Path() != jsonV2BufferPath {
					continue
				}
				parent := parentNodes(file)
				ok := true
				local := map[*ast.AssignStmt]jsonV2BufferSite{}
				localAny := map[ast.Stmt]jsonV2AnyOp{}
				ast.Inspect(file, func(n ast.Node) bool {
					if !ok {
						return false
					}
					id, _ := n.(*ast.Ident)
					if id == nil || p.Info.Uses[id] != pn {
						return true
					}
					sel, _ := parent[id].(*ast.SelectorExpr)
					if sel == nil || sel.X != id {
						ok = false
						return false
					}
					host := fixtureOuter(sel, parent)
					call, _ := parent[host].(*ast.CallExpr)
					if call == nil || call.Fun != host {
						ok = false
						return false
					}
					var stmt *ast.AssignStmt
					var site jsonV2BufferSite
					stmt, site, ok = c.jsonV2BufferSite(p, call, parent)
					if !ok {
						stmt, site, ok = c.jsonV2MarshalSite(p, call, parent)
					}
					if !ok {
						stmt, site, ok = c.jsonV2DecodeSite(p, call, parent)
					}
					if ok {
						local[stmt] = site
					} else if ops := c.jsonV2AnySite(p, call, parent); len(ops) != 0 {
						ok = true
						for n, op := range ops { localAny[n] = op }
					}
					return ok
				})
				if ok && (len(local) != 0 || len(localAny) != 0) {
					plan.imports[im] = true
					for n, op := range localAny { plan.anyStmts[n] = op }
					for stmt, site := range local {
						plan.sites[stmt] = site
						for idx, proof := range site.decodeIndexes {
							plan.decodeIndexes[idx] = proof
						}
						if site.record != nil {
							plan.records[site.record.typ] = true
						}
					}
				}
			}
		}
	}
	if len(plan.sites) != 0 || len(plan.anyStmts) != 0 {
		c.jsonV2Buffer = plan
	}
}

type jsonV2BufferStockPackage struct {
	name  string
	files map[string]string
}

// Pin the full encoding/json implementation subtree used by this adapter.
// General standard-library dependencies still trust the pinned toolchain;
// this is not a hash of the toolchain or the full process dependency graph.
var stockJSONV2BufferPackages = map[string]jsonV2BufferStockPackage{
	"encoding/json/internal": {name: "internal", files: map[string]string{
		"internal.go": "7b92a622402fc1e1baf0bda40444cceef422e3ec9ffcafb3b5b2da8c6c219684",
	}},
	"encoding/json/internal/jsonflags": {name: "jsonflags", files: map[string]string{
		"flags.go": "61dbd2cf9c3cf2fd69d2f6d167631e120108eef4eb87bf004dd2c359e66cf64b",
	}},
	"encoding/json/internal/jsonopts": {name: "jsonopts", files: map[string]string{
		"options.go": "9b1144a3749f9ee605dd9e39d43edf692fee565c64c0bc30bc7df5fb05c39fa4",
	}},
	"encoding/json/internal/jsonwire": {name: "jsonwire", files: map[string]string{
		"decode.go": "6cd3dc8e878f9ae8ef8e2ca4addea6018a5f09fe668e18ccf30295aafd366587",
		"encode.go": "67de11725e401d0c6ca19f998746727423fd284bd33df6c017ebc695aa10d1ec",
		"wire.go":   "d61b4479191768a2b8203f247d8e6de79de84fc3f08b49a22ab1a965c89ce291",
	}},
	"encoding/json/jsontext": {name: "jsontext", files: map[string]string{
		"decode.go":  "a6d5d4277f7ea5658640eb31c5a2029dbeef5375109b9612ef23f640987039f3",
		"doc.go":     "5fa65cf7f06ba1248d1b596eca023a846e1f95a2e42efb505ae94310c75df8dc",
		"encode.go":  "1eaa2be882bce88100bc5554ad46c13496fb2d32be60daa611464333821826c6",
		"errors.go":  "a99f14377e9caaea30ae36230c75da4a3b1fce8c6b00e3149f87441d7283c9e6",
		"export.go":  "a589e63dde54c62af8cfba6d9876ee6ef009601149acdbce34837fc65ae1d5fd",
		"options.go": "73cf04cd4ba79211118565f8d33dce7565cc0b45ec7aa7001b0a64a1990056c2",
		"pools.go":   "d4469d019ee19bde54d2c3b2e1bbceea831acc91290ad82938c62a98b9db3ec2",
		"quote.go":   "56814c266cac014632398e9dc830b646c3a950c1c9f96e402e9ed1e5c5469d2a",
		"state.go":   "154086654d79325d60e20de479dbad8b279191577623da02348c79c956d88a2d",
		"token.go":   "4e8544673b17211204c4f8079da48e16a820fe3a7a29f7484fe004ca6e1d9cb6",
		"value.go":   "0ba3744dec6dd8c607a3a7f9505388d6528802946e51aaf83234f5dd85d89cb8",
	}},
	jsonV2BufferPath: {name: "json", files: map[string]string{
		"arshal.go":         "695fae87e5942e40d874fc55f24ce71a8d82262779ff476cfedd894f10d62acd",
		"arshal_any.go":     "c2f9f55bf1fbcff3588c516010cd7524bc45db0f76c848af20693fa328c9b04b",
		"arshal_default.go": "2dade51942262cb4fb0b08d4622425f9479b63121123e96d5522667643ee4dc6",
		"arshal_funcs.go":   "059e29279a8315d3fd4e38c2cc0fa8d419d50ea389435a8afa4841c6d623db55",
		"arshal_inlined.go": "e17ca50b77ccbad0f1b07fa8f41558d0880bc73323f225cd8f25107d446de085",
		"arshal_methods.go": "5bbe73d4d4413be8677102e8555c9de8b57a08255d0d2adb74871453ae90fb97",
		"arshal_time.go":    "9c78640d090a2b76f9492c926848a6a2c1070f64e7815cc7ec27e86328efbb2e",
		"doc.go":            "92532407d418e29ab1bd4787a4fe72757ebe791bc866bf7724a49c03253be3bf",
		"errors.go":         "eb9f3a7e1288d213ab9b306c8dadd4a1d4538c5dec727b3ca207b71e57adf737",
		"fields.go":         "c45640e4e5747e8fd407108d22753e53051fa5ca1abd312fc678032957144f0a",
		"fold.go":           "eb417126dce6f144bc45ebe5aa36b520242d4f111c9bbfca2c4e3d2a327fc2a0",
		"intern.go":         "b0d72362c859c2674c49332e410fc79be939312ebc1f760488b46ea10d143000",
		"options.go":        "37732eec3af299a4f49a78322c6ef9af7dab13eaa5d881624bc23b8cc5f27314",
	}},
}

// A row's source digests which match on disk do not prove that it was the active
// package. Check all six objects' selected inventories from the same graph
// that supplied go/types exports before checking their content.
func canonicalJSONV2BufferPackages(root string, rows []GoPackage) bool {
	if !filepath.IsAbs(root) || len(rows) != len(stockJSONV2BufferPackages) {
		return false
	}
	seen := map[string]bool{}
	for _, p := range rows {
		spec, ok := stockJSONV2BufferPackages[p.ImportPath]
		if !ok || seen[p.ImportPath] || !p.Goroot || !p.Standard || p.Module != nil || p.Name != spec.name ||
			p.ForTest != "" || filepath.Clean(p.Dir) != filepath.Join(root, "src", p.ImportPath) ||
			len(p.GoFiles) != len(spec.files) || len(p.ImportMap)+len(p.CgoFiles)+len(p.SFiles)+len(p.CFiles)+
			len(p.CXXFiles)+len(p.MFiles)+len(p.HFiles)+len(p.FFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)+
			len(p.SysoFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns)+len(p.IgnoredGoFiles)+len(p.IgnoredOtherFiles) != 0 {
			return false
		}
		seen[p.ImportPath] = true
		active := map[string]bool{}
		for _, file := range p.GoFiles {
			if _, ok := spec.files[file]; !ok || active[file] {
				return false
			}
			active[file] = true
		}
	}
	return true
}

func (c *Compiler) qualifyJSONV2Buffer() {
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || runtime.Version() != "go1.26.3" || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" || env["GOFLAGS"] != "" ||
		os.Getenv("GOEXPERIMENT") != "jsonv2" || env["GOEXPERIMENT"] != "jsonv2" || os.Getenv("GOCOMPILEDEBUG") != "" {
		fail("json-v2-buffer-profile", "requires explicit GOEXPERIMENT=jsonv2 on stock Go 1.26.3 Linux/amd64 v1 and empty GOFLAGS")
	}
	if !canonicalJSONV2BufferPackages(env["GOROOT"], c.jsonV2BufferPackages) {
		fail("json-v2-buffer-profile", "requires canonical active v2, jsontext and internal JSON dependency rows")
	}
	digests := map[string]map[string]string{}
	for _, p := range c.jsonV2BufferPackages {
		files := stockJSONV2BufferPackages[p.ImportPath].files
		for _, file := range p.GoFiles {
			contents, err := os.ReadFile(filepath.Join(p.Dir, file))
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(contents)) != files[file] {
				fail("json-v2-buffer-profile", "source differs from pinned Go 1.26.3: "+p.ImportPath+"/"+file)
			}
		}
		digests[p.ImportPath] = files
	}
	if c.jsonV2Buffer.anyEmitted {
		// The long-decimal path preserves the pinned parser's fast-path
		// acceptance and its bounded fallback, not merely Go's float format.
		strconv := map[string]string{
			"atof.go":      "2c2205ccab8626b623a188144a7dcaf202ece77002a27a2cd6b0aaf5a61669a5",
			"atofeisel.go": "af5b2e23d8ab9624febb8751364b3c48388e02712817db527dd4abfb89ed7bce",
			"decimal.go":   "23bd45989d0b5a7b441c45873bf43f210fdf8381132fc74424d381216ac3a8b4",
		}
		for file, hash := range strconv {
			contents, err := os.ReadFile(filepath.Join(env["GOROOT"], "src", "internal", "strconv", file))
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(contents)) != hash {
				fail("json-v2-buffer-profile", "source differs from pinned Go 1.26.3: internal/strconv/"+file)
			}
		}
		digests["internal/strconv"] = strconv
	}
	adapter := jsonV2BufferFeature
	scope := "private bytes.Buffer, immutable finite literal map[string]int, printable ASCII keys, discarded error, no options"
	kinds := c.jsonV2Buffer.marshalKinds
	if kinds != 0 {
		marshalScope := "fresh byte result observed only by direct string conversions, immutable finite literal map[string]int, printable ASCII keys, discarded error, no options"
		if kinds&^jsonV2MarshalMap != 0 {
			marshalScope = "fresh byte result observed only by direct string conversions; typed bool/int, finite binary64 constants, valid UTF-8 constants or finite literal string slices, and/or proved int maps; discarded error; no options"
		}
		if kinds&jsonV2MarshalRecord != 0 {
			marshalScope += "; transparent pointer to same-package record with built-in scalar/string slice fields and optional rename-only JSON tags"
		}
		if c.jsonV2Buffer.wrote {
			adapter += " + " + jsonV2MapMarshalFeature
			scope += "; Marshal: " + marshalScope
		} else {
			adapter, scope = jsonV2MapMarshalFeature, marshalScope
		}
	}
	if c.jsonV2Buffer.read {
		read := ""
		detail := "fresh named record, int/bool/string/[]string members, rename-only tags, nil/len/index/print-only observation, discard error, no options"
		if c.jsonV2Buffer.readBytes {
			read = "encoding/json/v2.Unmarshal"
		}
		if c.jsonV2Buffer.readReader {
			if read != "" {
				read += " + "
			}
			read += "encoding/json/v2.UnmarshalRead (direct strings.NewReader)"
		}
		if c.jsonV2Buffer.wrote || kinds != 0 {
			adapter += " + " + read
			scope += "; Unmarshal: " + detail
		} else {
			adapter, scope = read, detail
		}
	}
	if c.jsonV2Buffer.anyEmitted {
		const any = "encoding/json/v2.Unmarshal (dynamic object)"
		const detail = "runtime JSON object; observed only by typed local lookups, assertions and Println; terminal panic with traceback suppressed"
		if c.jsonV2Buffer.wrote || c.jsonV2Buffer.read || kinds != 0 {
			adapter += " + " + any
			scope += "; " + detail
		} else { adapter, scope = any, detail }
	}
	stamp, err := json.MarshalIndent(map[string]any{
		"adapter": adapter, "go_version": env["GOVERSION"], "go_experiment": "jsonv2",
		"go_target": "linux/amd64/v1", "scope": scope,
		"dependency_scope":       "active encoding/json/v2, encoding/json/jsontext and their internal JSON implementation dependencies",
		"selected_source_sha256": digests,
	}, "", "  ")
	if err != nil {
		fail("json-v2-buffer-profile", err.Error())
	}
	c.files["go2rust-json-v2-buffer-profile.json"] = append(stamp, '\n')
}

// These private package constants need no Rust declaration: every use
// is consumed by the exact binary64 lowering of an admitted JSON argument.
func (c *Compiler) jsonV2OnlyPackageFloatConstants(p *Package) map[*types.Const]bool {
	if c.jsonV2Buffer == nil {
		return nil
	}
	certified := map[*ast.Ident]bool{}
	for _, site := range c.jsonV2Buffer.sites {
		if site.kind != jsonV2MarshalFloat {
			continue
		}
		ast.Inspect(site.arg, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				certified[id] = true
			}
			return true
		})
	}
	only, other := map[*types.Const]bool{}, map[*types.Const]bool{}
	for id, obj := range p.Info.Uses {
		k, ok := obj.(*types.Const)
		if !ok || k.Exported() || k.Pkg() != p.Type || k.Parent() != p.Type.Scope() {
			continue
		}
		b, ok := types.Unalias(k.Type()).(*types.Basic)
		if !ok || (b.Kind() != types.Float64 && b.Kind() != types.UntypedFloat) {
			continue
		}
		if certified[id] {
			only[k] = true
		} else {
			other[k] = true
		}
	}
	for k := range other {
		delete(only, k)
	}
	return only
}

func (e Emitter) emitJSONV2BufferAssignment(stmt *ast.AssignStmt) string {
	p := e.c.jsonV2Buffer
	if p == nil {
		return ""
	}
	site, ok := p.sites[stmt]
	if !ok {
		return ""
	}
	e.c.usesSlice = true
	if site.decode != nil {
		return e.emitJSONV2Decode(stmt, site)
	}
	if site.result != nil {
		if !e.production() || e.genericName != "" {
			e.reject(stmt, "JSON v2 Marshal requires the proved ordinary local byte result")
		}
		p.marshalKinds |= site.kind
		var callee, arg string
		switch site.kind {
		case jsonV2MarshalMap:
			e.c.usesMap, e.c.usesSortedMapKeys = true, true
			callee, arg = "marshal_int_map", "&"+e.object(site.mapv, site.mapv.Name())
		case jsonV2MarshalBool:
			callee, arg = "marshal_bool", e.eval(site.arg, types.Typ[types.Bool])
		case jsonV2MarshalInt:
			callee, arg = "marshal_int", e.eval(site.arg, types.Typ[types.Int])
		case jsonV2MarshalFloat:
			bits, ok := jsonV2FiniteFloatBits(e.p.Info.Types[site.arg].Value)
			if !ok {
				e.reject(stmt, "JSON v2 Marshal requires the proved finite binary64 constant")
			}
			e.c.usesGoShortestFloat = true
			// e.eval would activate the independent stock runtime-float
			// profile. This argument has no runtime Go expression.
			callee, arg = "marshal_float64", fmt.Sprintf("f64::from_bits(0x%016x_u64)", bits)
		case jsonV2MarshalString:
			callee, arg = "marshal_string", e.eval(site.arg, types.Typ[types.String])
		case jsonV2MarshalStrings:
			callee, arg = "marshal_strings", e.eval(site.arg, types.NewSlice(types.Typ[types.String]))
		case jsonV2MarshalRecord:
			return e.emitJSONV2Record(site)
		}
		return "let " + e.object(site.result, site.result.Name()) + " = crate::go_json_v2_buffer::" + callee + "(" + arg + ");\n"
	}
	if !e.production() || e.genericName != "" || !e.c.localByteBuffers[site.dest] {
		e.reject(stmt, "JSON v2 MarshalWrite requires the proved local byte buffer")
	}
	p.wrote = true
	e.markStreamIO(byteBuffer)
	e.c.usesMap, e.c.usesSortedMapKeys = true, true
	m := e.object(site.mapv, site.mapv.Name())
	return "crate::go_json_v2_buffer::write_int_map(&" + e.object(site.dest, site.dest.Name()) + ", &" + m + ");\n"
}

func (c *Compiler) emitJSONV2Buffer(top *strings.Builder) {
	p := c.jsonV2Buffer
	if p == nil || (!p.wrote && !p.read && !p.anyEmitted && p.marshalKinds == 0) {
		return
	}
	c.qualifyJSONV2Buffer()
	top.WriteString("mod go_json_v2_buffer;\n")
	kinds := p.marshalKinds
	var code strings.Builder
	if kinds&jsonV2MarshalMap != 0 {
		code.WriteString(jsonV2MapMarshalRuntime)
		if p.wrote {
			code.WriteString(jsonV2MapWriteWrapper)
		}
	} else if p.wrote {
		code.WriteString(jsonV2BufferRuntime)
	}
	if kinds&jsonV2MarshalBool != 0 {
		code.WriteString(jsonV2BoolRuntime)
	}
	if kinds&jsonV2MarshalInt != 0 {
		code.WriteString(jsonV2IntRuntime)
	}
	if kinds&jsonV2MarshalFloat != 0 {
		code.WriteString(jsonV2FloatRuntime)
		// Same module as the pinned binary64 shortest digit generator.
		// The JSON layout does not change unrelated fmt adapters.
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], jsonV2FloatLayoutRuntime...)
	}
	if kinds&(jsonV2MarshalString|jsonV2MarshalStrings|jsonV2MarshalRecord) != 0 {
		code.WriteString(jsonV2QuoteRuntime)
	}
	if kinds&jsonV2MarshalString != 0 {
		code.WriteString(jsonV2StringRuntime)
	}
	if kinds&jsonV2MarshalStrings != 0 {
		code.WriteString(jsonV2StringsRuntime)
	}
	if kinds&jsonV2MarshalRecord != 0 {
		code.WriteString(jsonV2RecordRuntime)
	}
	c.files["src/go_json_v2_buffer.rs"] = []byte(code.String())
	if p.read || p.anyEmitted {
		top.WriteString("mod go_json_v2_record_decode;\n")
		code := jsonV2RecordDecodeRuntime
		if p.anyEmitted {
			code += jsonV2AnyRuntime
		}
		c.files["src/go_json_v2_record_decode.rs"] = []byte(code)
	}
}

const jsonV2BufferRuntime = `
use crate::{go_io::BytesBuffer, go_map::Map, go_slice::Slice, go_string::Str};
use std::io::Write;

pub(crate) fn write_int_map(dst: &BytesBuffer, value: &Map<Str, i64>) {
` + jsonV2IntMapEncodeBody + `    let _ = dst.write(Slice::literal(out));
}
`

const jsonV2MapMarshalRuntime = `
use crate::{go_map::Map, go_slice::Slice, go_string::Str};
use std::io::Write;

pub(crate) fn marshal_int_map(value: &Map<Str, i64>) -> Slice<u8> {
` + jsonV2IntMapEncodeBody + `    Slice::literal(out)
}
`

const jsonV2MapWriteWrapper = `
pub(crate) fn write_int_map(dst: &crate::go_io::BytesBuffer, value: &Map<Str, i64>) {
    let _ = dst.write(marshal_int_map(value));
}
`

const jsonV2IntMapEncodeBody = `    let mut keys = value.keys_at_range_start();
    // Stock v2 does not specify object-member order for these maps. Use
    // a stable lexical order without changing evaluation of the Go map.
    keys.sort_by(|a,b| a.bytes().cmp(b.bytes()));
    let mut out = vec![b'{'];
    for (i, key) in keys.into_iter().enumerate() {
        if i != 0 { out.push(b','); }
        out.push(b'"');
        for &ch in key.bytes() {
            if ch == b'"' || ch == b'\\' { out.push(b'\\'); }
            out.push(ch);
        }
        out.push(b'"');
        write!(&mut out, ":{}", value.get(&key)).expect("Vec writer cannot fail");
    }
    out.push(b'}');
`

const jsonV2BoolRuntime = `
pub(crate) fn marshal_bool(x: bool) -> crate::go_slice::Slice<u8> {
    crate::go_slice::Slice::literal(if x { b"true".to_vec() } else { b"false".to_vec() })
}
`

const jsonV2IntRuntime = `
pub(crate) fn marshal_int(x: i64) -> crate::go_slice::Slice<u8> {
    crate::go_slice::Slice::literal(x.to_string().into_bytes())
}
`

const jsonV2FloatRuntime = `
#[cfg(not(all(target_arch = "x86_64", target_os = "linux")))]
compile_error!("JSON v2 finite float profile requires x86_64 Linux");

pub(crate) fn marshal_float64(x: f64) -> crate::go_slice::Slice<u8> {
    let mut out = Vec::new();
    crate::go_string::append_go_json_v2_f64(&mut out, x);
    crate::go_slice::Slice::literal(out)
}
`

const jsonV2FloatLayoutRuntime = `
pub(crate) fn append_go_json_v2_f64(out: &mut Vec<u8>, x: f64) {
    use std::io::Write as _;
    debug_assert!(x.is_finite());
    let bits = x.to_bits();
    let biased = ((bits >> 52) & 0x7ff) as i32;
    let frac = bits & ((1 << 52) - 1);
    let (mantissa, power) = if biased == 0 && frac == 0 { (0, 0) }
        else { go_short_dbox_short64(frac | if biased == 0 {0} else {1 << 52}, biased.max(1) - 1023 - 52, biased == 0) };
    if bits >> 63 != 0 { out.push(b'-'); }
    let digits = mantissa.to_string();
    let ds = digits.as_bytes();
    let place = ds.len() as i32 + power;
    let abs = x.abs();
    if abs != 0.0 && (abs < 1e-6 || abs >= 1e21) {
        out.push(ds[0]);
        if ds.len() > 1 {
            out.push(b'.');
            out.extend_from_slice(&ds[1..]);
        }
        // JSON's e-09 -> e-9. All admitted positive exponents are >= 21.
        write!(out, "e{:+}", place - 1).expect("Vec writer cannot fail");
    } else if place <= 0 {
        out.extend_from_slice(b"0.");
        out.extend(std::iter::repeat_n(b'0', -place as usize));
        out.extend_from_slice(ds);
    } else if (place as usize) >= ds.len() {
        out.extend_from_slice(ds);
        out.extend(std::iter::repeat_n(b'0', place as usize - ds.len()));
    } else {
        let place = place as usize;
        out.extend_from_slice(&ds[..place]);
        out.push(b'.');
        out.extend_from_slice(&ds[place..]);
    }
}
`

const jsonV2QuoteRuntime = `
// Inputs have been proved valid UTF-8. Default v2 does not request HTML or
// JavaScript escapes. Leave valid non-ASCII bytes untouched.
fn append_json_quoted(out: &mut Vec<u8>, text: &[u8]) {
    const HEX: &[u8; 16] = b"0123456789abcdef";
    out.push(b'"');
    for &ch in text {
        match ch {
            b'"' | b'\\' => { out.push(b'\\'); out.push(ch); }
            8 => out.extend_from_slice(b"\\b"),
            9 => out.extend_from_slice(b"\\t"),
            10 => out.extend_from_slice(b"\\n"),
            12 => out.extend_from_slice(b"\\f"),
            13 => out.extend_from_slice(b"\\r"),
            0..=31 => {
                out.extend_from_slice(b"\\u00");
                out.push(HEX[(ch >> 4) as usize]);
                out.push(HEX[(ch & 15) as usize]);
            }
            _ => out.push(ch),
        }
    }
    out.push(b'"');
}
`

const jsonV2StringRuntime = `
pub(crate) fn marshal_string(x: crate::go_string::Str) -> crate::go_slice::Slice<u8> {
    let mut out = Vec::with_capacity(x.bytes().len() + 2);
    append_json_quoted(&mut out, x.bytes());
    crate::go_slice::Slice::literal(out)
}
`

const jsonV2StringsRuntime = `
pub(crate) fn marshal_strings(x: crate::go_slice::Slice<crate::go_string::Str>) -> crate::go_slice::Slice<u8> {
    let mut out = vec![b'['];
    x.with_values(|values| for (i, value) in values.iter().enumerate() {
        if i != 0 { out.push(b','); }
        append_json_quoted(&mut out, value.bytes());
    });
    out.push(b']');
    crate::go_slice::Slice::literal(out)
}
`
