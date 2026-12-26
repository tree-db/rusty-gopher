package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Startup may replace a physical strconv binding only when every recorded
// use in that file has its own native proof. This is not a package allowlist:
// keeping one supported selector does not open any other selectors or files.
type preparedNativeStartupStrconv struct {
	atoi *preparedNativeObservedAtoi
	compiler *Compiler
	goRoot   string
	pending  *preparedNativeBigIntProgram
	retainedFloat *preparedNativeCommandRetainedFloatConversion
	imports  map[*ast.ImportSpec]nativeStartupStrconvImport
}

type nativeStartupStrconvImport struct {
	pkg     *Package
	file    *ast.File
	binding *types.PkgName
	calls   []nativeStartupStrconvSite
}

type nativeStartupStrconvSite struct {
	call *ast.CallExpr
	decl *ast.FuncDecl
	fn   *types.Func
}

type nativeStartupStrconvHold struct {
	pos    token.Pos
	detail string
}

func (q *preparedNativeStartupStrconv) owns(c *Compiler, p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	if q == nil || c == nil || p == nil || p.Info == nil || spec == nil ||
		q.compiler != c || q.goRoot == "" || q.goRoot != c.heapGoRoot || c.heapProfileName != heapMode {
		return false
	}
	row, ok := q.imports[spec]
	return ok && row.pkg == p && row.file == file && len(row.calls) != 0 &&
		row.binding == checkedInitImport(p, spec)
}

// Recheck the native and E tickets at the atomic phase boundary. Returning
// an import proof does not install those tickets or let another route reuse it.
func (q *preparedNativeStartupStrconv) matchesPending(pending *preparedNativeBigIntProgram, parse64 map[*ast.CallExpr]bool) bool {
	if q == nil || q.compiler == nil || q.pending != pending || len(q.imports) == 0 {
		return false
	}
	for _, row := range q.imports {
		for _, site := range row.calls {
			switch site.fn.Name() {
			case "AppendInt", "ParseFloat":
				if q.compiler.nativeStartupStrconvCallWithObserved(row.pkg, site, pending, parse64, q.atoi) != "" {
					return false
				}
			}
		}
	}
	return true
}

func nativeStartupStrconvSites(p *Package, f *ast.File, spec *ast.ImportSpec) (*nativeStartupStrconvImport, *nativeStartupStrconvHold) {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || spec == nil {
		return nil, &nativeStartupStrconvHold{detail: "strconv needs an exact checked production binding"}
	}
	refuse := func(pos token.Pos, text string) (*nativeStartupStrconvImport, *nativeStartupStrconvHold) {
		return nil, &nativeStartupStrconvHold{pos, text}
	}
	var inFile bool
	for _, im := range f.Imports {
		inFile = inFile || im == spec
	}
	binding := checkedInitImport(p, spec)
	if !inFile || binding == nil || binding.Pkg() != p.Type || binding.Imported() == nil ||
		binding.Imported().Path() != "strconv" || spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
		return refuse(spec.Pos(), "strconv requires a named direct import in the same file")
	}
	q := &nativeStartupStrconvImport{pkg: p, file: f, binding: binding}
	paths := parentNodes(f)
	walked := 0
	for node := range ast.Preorder(f) {
		id, _ := node.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != binding {
			continue
		}
		walked++
		var qualified ast.Node = id
		for {
			x, ok := paths[qualified].(*ast.ParenExpr)
			if !ok {
				break
			}
			qualified = x
		}
		sel, _ := paths[qualified].(*ast.SelectorExpr)
		if sel == nil || sel.X != qualified || p.Info.Selections[sel] != nil {
			return refuse(id.Pos(), "strconv qualifier escaped its direct selector")
		}
		var callee ast.Node = sel
		for {
			x, ok := paths[callee].(*ast.ParenExpr)
			if !ok {
				break
			}
			callee = x
		}
		call, _ := paths[callee].(*ast.CallExpr)
		fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
		if call == nil || call.Fun != callee || call.Ellipsis.IsValid() ||
			fn == nil || fn.Pkg() != binding.Imported() || fn.Origin() != fn ||
			fn != binding.Imported().Scope().Lookup(fn.Name()) {
			return refuse(sel.Pos(), "strconv requires a direct stock call, not a value, variable, or type")
		}
		var decl *ast.FuncDecl
		for n := paths[call]; n != nil && decl == nil; n = paths[n] {
			switch v := n.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
				return refuse(call.Pos(), "strconv call is not in a synchronous production method or function")
			case *ast.FuncDecl:
				decl = v
			}
		}
		if decl == nil || decl.Body == nil || call.Pos() <= decl.Body.Lbrace || call.End() > decl.Body.Rbrace ||
			decl.Name.Name == "init" || decl.Type.TypeParams != nil || p.externalInitDecls[decl] {
			return refuse(call.Pos(), "strconv call is not in an ordinary post-startup production body")
		}
		owner, _ := p.Info.Defs[decl.Name].(*types.Func)
		if owner == nil || owner.Pkg() != p.Type || owner.Type().(*types.Signature).RecvTypeParams().Len() != 0 {
			return refuse(call.Pos(), "strconv call is not in a concrete production body")
		}
		q.calls = append(q.calls, nativeStartupStrconvSite{call, decl, fn})
	}
	for _, obj := range p.Info.Uses {
		if obj == binding {
			walked--
		}
	}
	if walked != 0 || len(q.calls) == 0 {
		return refuse(spec.Pos(), "strconv import has missing or unaccounted typed uses")
	}
	return q, nil
}

func (c *Compiler) nativeStartupStrconvItoa(p *Package, site nativeStartupStrconvSite) bool {
	if !exactLiteralNumericalSignature(site.fn, "strconv", "Itoa", []types.BasicKind{types.Int}, types.String, false) ||
		len(site.call.Args) != 1 || !types.Identical(p.Info.TypeOf(site.call.Args[0]), types.Typ[types.Int]) {
		return false
	}
	e := Emitter{c: c, p: p, slots: map[*types.Var]bool{}}
	// Collect just the address-taken classification without calling the
	// fallible emitter slot allocation or mutating the real Compiler.
	for n := range ast.Preorder(site.decl.Body) {
		if id, _ := ast.Unparen(e.slotAddressOperand(n)).(*ast.Ident); id != nil {
			if v, _ := p.Info.ObjectOf(id).(*types.Var); v != nil {
				e.slots[v] = true
			}
		}
	}
	if e.decimalItoaArg(site.call) != nil {
		return true
	}
	e.ownedLexicalRecords = planLexicalOwnedRecords(p, site.decl)
	if e.ownedLexicalRecords == nil {
		if pick := planClosedLexicalPointerSort(c, p, site.decl); pick != nil && c.indexedSortSlices[pick.sortCall] == nil {
			e.ownedLexicalRecords = pick
		}
	}
	// The actual emitter revalidates the same named-record operand only
	// after this checked explicit scalar startup phase has committed.
	return e.closedStartupItoaOperand(site.call.Args[0])
}

func (c *Compiler) nativeStartupStrconvCall(p *Package, site nativeStartupStrconvSite,
	pending *preparedNativeBigIntProgram, parse64 map[*ast.CallExpr]bool) string {
	return c.nativeStartupStrconvCallWithObserved(p, site, pending, parse64, nil)
}

func (c *Compiler) nativeStartupStrconvCallWithObserved(p *Package, site nativeStartupStrconvSite,
	pending *preparedNativeBigIntProgram, parse64 map[*ast.CallExpr]bool, atoi *preparedNativeObservedAtoi) string {
	call, fn := site.call, site.fn
	if c.standardImportedFunc(p, call) != fn {
		return "strconv call does not resolve to the admitted stock provider"
	}
	switch fn.Name() {
	case "Itoa":
		if c.nativeStartupStrconvItoa(p, site) {
			return ""
		}
	case "AppendFloat":
		if pick := nativeAppendFloatSites(p, site.decl.Body)[call]; pick != nil && pick.p == p &&
			pick.window != nil && pick.bits == 64 && exactAppendFloatCall(p, call) == fn {
			return ""
		}
	case "AppendInt":
		if pending != nil && pending.program != nil {
			e := Emitter{c: c, p: p}
			sink := pending.program.sinkCallees[nativeStartupStrconvOuterCall(site)]
			if sink != nil && sink.value == call && sink.owner != nil && sink.owner.Pkg() == p.Type &&
				sink.appendSite == nil && e.exactDecimalAppendInt(call, fn) && e.decimalAppendIntEffectfulOperand(call) == nil {
				return ""
			}
		}
	case "ParseFloat":
		if parse64[call] && len(call.Args) == 2 && appendFloatConst(p, call.Args[1], 64) &&
			exactLiteralNumericalSignature(fn, "strconv", "ParseFloat", []types.BasicKind{types.String, types.Int}, types.Float64, true) {
			return ""
		}
	case "Atoi":
		if atoi.owns(c, p, call, fn) {
			return ""
		}
		// Its legacy adapter exports only error presence. An observed
		// NumError cannot be replaced by text or a nil check.
		return "strconv.Atoi requires a separately checked error-carrying route"
	}
	return "strconv." + fn.Name() + " has no complete startup call contract at this site"
}

func nativeStartupStrconvOuterCall(site nativeStartupStrconvSite) ast.Expr {
	x := ast.Node(site.call)
	for parents := parentNodes(site.decl.Body); x != nil; x = parents[x] {
		switch y := parents[x].(type) {
		case *ast.ParenExpr:
			continue
		case *ast.CallExpr:
			if len(y.Args) != 0 && ast.Unparen(y.Args[0]) == site.call {
				return y.Fun
			}
		}
		return nil
	}
	return nil
}

func (c *Compiler) checkNativeStartupStrconvBinding(p *Package, file *ast.File, spec *ast.ImportSpec,
	pending *preparedNativeBigIntProgram, parse64 map[*ast.CallExpr]bool,
	atoi *preparedNativeObservedAtoi) (*nativeStartupStrconvImport, *nativeStartupStrconvHold) {
	row, hold := nativeStartupStrconvSites(p, file, spec)
	if hold != nil {
		return nil, hold
	}
	for _, site := range row.calls {
		if detail := c.nativeStartupStrconvCallWithObserved(p, site, pending, parse64, atoi); detail != "" {
			return nil, &nativeStartupStrconvHold{site.call.Pos(), detail}
		}
	}
	return row, nil
}

// The phase owner supplies the already sealed C scratch envelope and the
// exact E Float64 sites. No flags are changed. A single unowned call holds
// the entire request, including otherwise supported imports in other files.
func (c *Compiler) prepareNativeStartupStrconv(order []*Package, pending *preparedNativeBigIntProgram,
	parse64 map[*ast.CallExpr]bool) (*preparedNativeStartupStrconv, *nativeStartupStrconvHold) {
	return c.prepareNativeStartupStrconvWithObserved(order, pending, parse64, nil)
}

func (c *Compiler) prepareNativeStartupStrconvWithObserved(order []*Package, pending *preparedNativeBigIntProgram,
	parse64 map[*ast.CallExpr]bool, atoi *preparedNativeObservedAtoi) (*preparedNativeStartupStrconv, *nativeStartupStrconvHold) {
	return c.collectNativeStartupStrconvBindings(order, pending, parse64, atoi, false)
}

// Diagnostic coverage must not become the final numeric startup commit.
// This separate type can describe a set of completely certified physical
// bindings while the unchanged whole program still has unproved ones.
type nativeStartupStrconvProspect struct {
	checked *preparedNativeStartupStrconv
}

func (q *nativeStartupStrconvProspect) owns(c *Compiler, p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && q.checked.owns(c, p, file, spec)
}

func (c *Compiler) prepareNativeStartupStrconvProspect(order []*Package, pending *preparedNativeBigIntProgram,
	parse64 map[*ast.CallExpr]bool, atoi *preparedNativeObservedAtoi) *nativeStartupStrconvProspect {
	checked, _ := c.collectNativeStartupStrconvBindings(order, pending, parse64, atoi, true)
	if checked == nil {
		return nil
	}
	return &nativeStartupStrconvProspect{checked: checked}
}

func (c *Compiler) collectNativeStartupStrconvBindings(order []*Package, pending *preparedNativeBigIntProgram,
	parse64 map[*ast.CallExpr]bool, atoi *preparedNativeObservedAtoi,
	prospect bool) (*preparedNativeStartupStrconv, *nativeStartupStrconvHold) {
	if c == nil || c.closedPackageInit != nil || !c.standardLiteralStrconv || c.pkgs["strconv"] != nil ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		c.rustLayout != nil || c.stdlibCallAudit != nil ||
		pending != nil && (pending.program == nil || pending.goRoot != c.heapGoRoot) ||
		atoi != nil && (atoi.compiler != c || atoi.root != c.heapGoRoot) {
		return nil, &nativeStartupStrconvHold{detail: "strconv needs the selected pinned native heap profile"}
	}
	plan := &preparedNativeStartupStrconv{
		compiler: c, goRoot: c.heapGoRoot, pending: pending, atoi: atoi,
		imports: map[*ast.ImportSpec]nativeStartupStrconvImport{},
	}
	for _, pkg := range order {
		if pkg == nil || pkg.Info == nil || pkg.Type == nil || len(pkg.GoFiles) != len(pkg.Files) || pkg.ForTest != "" ||
			c.testOnly[pkg.ImportPath] {
			return nil, &nativeStartupStrconvHold{detail: "strconv needs the complete checked production graph"}
		}
		if c.ownsWholeExternalLiteralStartup(pkg) {
			continue // separate authenticated dependency; it still emits its checked bodies
		}
		for i, file := range pkg.Files {
			if file == nil {
				return nil, &nativeStartupStrconvHold{detail: "strconv needs a physical selected production file"}
			}
			for _, spec := range file.Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				bind := checkedInitImport(pkg, spec)
				isStock := bind != nil && bind.Imported() != nil && bind.Imported().Path() == "strconv"
				if (err != nil || path != "strconv") && !isStock {
					continue
				}
				if err != nil || path != "strconv" || !isStock {
					return nil, &nativeStartupStrconvHold{spec.Pos(), "strconv binding and literal import disagree"}
				}
				if !c.explicitInitSelectedFile(pkg, i, file) {
					if prospect {
						continue // an unproved physical binding grants nothing
					}
					return nil, &nativeStartupStrconvHold{spec.Pos(), "strconv binding lost its physical selected file"}
				}
				row, unproved := c.checkNativeStartupStrconvBinding(pkg, file, spec, pending, parse64, atoi)
				if unproved != nil {
					if prospect {
						continue // the scheduler still refuses this exact import
					}
					return nil, unproved
				}
				plan.imports[spec] = *row
			}
		}
	}
	if len(plan.imports) == 0 || !pinnedNativeStartupStrconvSources(plan.goRoot) {
		return nil, &nativeStartupStrconvHold{detail: "strconv native source coverage or pinned implementation differs"}
	}
	return plan, nil
}

type nativeStartupStrconvSource struct {
	size int64
	sha  string
}

// Pinned Go 1.26.3. Both package directories must have exactly the known
// production and tag-excluded sources, besides inert test/testdata entries.
// The selected APIs expose no table/global bindings. Float parse still
// requires the separate E error-observation proof above.
var nativeStartupStrconvSources = map[string]nativeStartupStrconvSource{
	"src/strconv/bytealg.go": {389, "210ed5dd413d26575dabbb917c047ba52a144d133414f5e06b9595a4b30d3c60"},
	"src/strconv/bytealg_bootstrap.go": {401, "2d0fd3eb11f2db64c3c3212de4a3d99e6a344c0a3ac5dff0c925460e758814da"},
	"src/strconv/doc.go": {1957, "aea030aeaf555c48ae648dad6421aca2cb9df369265ab31bb1cdf956dac8ce97"},
	"src/strconv/isprint.go": {11824, "24114557c2b3cad7b80c8e71683831bfbe1c72eb99e8fd28a3a48eaf77705fb4"},
	"src/strconv/makeisprint.go": {4390, "225e414c850c0aabd9cef26c098a393cc7f811a296a9379569a90d2ced4261ec"},
	"src/strconv/number.go": {11360, "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e"},
	"src/strconv/quote.go": {16945, "6602960ec8777de9926c1d02fbf5cb0828d4aefa38083865f4af17b6892c09a2"},
	"src/internal/strconv/atob.go": {954, "6938f9a33a3daf57d7bada9b6c38b4cc26487c3e613c42c3512a055bed10d6f9"},
	"src/internal/strconv/atoc.go": {2663, "b64c4e2aab7fc61aca026d5709a8be703cde3dfd42c78f25489e4687e41785bb"},
	"src/internal/strconv/atof.go": {15975, "2c2205ccab8626b623a188144a7dcaf202ece77002a27a2cd6b0aaf5a61669a5"},
	"src/internal/strconv/atofeisel.go": {4866, "af5b2e23d8ab9624febb8751364b3c48388e02712817db527dd4abfb89ed7bce"},
	"src/internal/strconv/atoi.go": {6600, "eb5ad640903abe9e8c8b7fbce8dd3487176dbeb43e8b8b4efa6e73ecb5207ddc"},
	"src/internal/strconv/ctoa.go": {1454, "12e247aedfb8b2ede713f28aed0717770463e103886d63d595bf8fe09f445155"},
	"src/internal/strconv/decimal.go": {11299, "23bd45989d0b5a7b441c45873bf43f210fdf8381132fc74424d381216ac3a8b4"},
	"src/internal/strconv/deps.go": {866, "052459732bddd00d8584351fb6a906566fc664ea40cbb125a6084c266ec32238"},
	"src/internal/strconv/ftoa.go": {14958, "2c12d1c3a17b9a978266a7c761862a4be8dd1f2fae14ad5bbdf6ff2dd8f3493d"},
	"src/internal/strconv/ftoadbox.go": {9764, "131ede3bec4e39c5737c83fc074401bf22fa4e03b2038c972a039310f1f7dfb3"},
	"src/internal/strconv/ftoafixed.go": {6335, "6b8a2f52d5e53206930ba481165268f58d08b5477a4810b91eca55345fecc093"},
	"src/internal/strconv/itoa.go": {6171, "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5"},
	"src/internal/strconv/math.go": {6759, "88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145"},
	"src/internal/strconv/pow10gen.go": {1867, "5b050e2fbcc299851be3f56d7fbbafda82b37449c7c0aed029b921e6d615658b"},
	"src/internal/strconv/pow10tab.go": {43414, "1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4"},
}

func pinnedNativeStartupStrconvSources(root string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	seen := 0
	for _, dir := range []string{"src/strconv", "src/internal/strconv"} {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			return false
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasSuffix(name, "_test.go") && entry.Type().IsRegular() ||
				name == "testdata" && dir == "src/internal/strconv" && entry.IsDir() {
				continue
			}
			pin, ok := nativeStartupStrconvSources[dir+"/"+name]
			meta, metaErr := entry.Info()
			if !ok || !entry.Type().IsRegular() || metaErr != nil || !meta.Mode().IsRegular() || meta.Size() != pin.size {
				return false
			}
			fd, err := os.Open(filepath.Join(root, filepath.FromSlash(dir), name))
			if err != nil {
				return false
			}
			opened, statErr := fd.Stat()
			if statErr != nil || !os.SameFile(meta, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
				fd.Close()
				return false
			}
			raw, readErr := io.ReadAll(io.LimitReader(fd, pin.size+1))
			closeErr := fd.Close()
			h := sha256.Sum256(raw)
			if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size || hex.EncodeToString(h[:]) != pin.sha {
				return false
			}
			seen++
		}
	}
	return seen == len(nativeStartupStrconvSources)
}
