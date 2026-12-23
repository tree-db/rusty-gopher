package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type stockByteReplacerRule struct {
	old byte
	new string
}

type stockByteReplacerExample struct {
	pkg     *Package
	file    *ast.File
	dormant *ast.ImportSpec
	decl    *ast.AssignStmt
	local   *types.Var
	rules   []stockByteReplacerRule
	reads      map[*ast.CallExpr]bool
	transforms map[*ast.CallExpr]stringTransform
	ascii      *stockASCIIRuneMapExample
	used       bool
}

// Admit only the selected closed stdout root and its original checked
// stock graph. The dormant unsafe binding does not license one unsafe
// operation, including a call in any retained fixture.
func (c *Compiler) collectStockByteReplacerExample() {
	if !c.stdoutExampleSelection || !c.workspaceOff || !c.stockStringByte || !c.standardFmtErrors ||
		c.heapProfileName != heapMode || c.heapClasses == "" || !filepath.IsAbs(c.heapGoRoot) ||
		c.rustLayout != nil || c.closedPackageInit != nil || c.stdlibCallAudit != nil ||
		len(c.pkgs) != 2 || len(c.testExamples) != 1 || c.pkgs["strings"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	var external *Package
	for _, p := range c.pkgs {
		if p == nil || p.Info == nil || len(p.Info.InitOrder) != 0 || exampleNativeInputs(p.GoPackage) {
			return
		}
		if p.ForTest != "" {
			if external != nil || !c.testOnly[p.ImportPath] {
				return
			}
			external = p
			continue
		}
		for _, file := range p.Files {
			if len(file.Decls) != 0 || !closedExampleDirectives(file) {
				return
			}
		}
	}
	if external == nil || external.rebuiltFmt != nil || c.pkgs[external.ForTest] == nil || len(external.Files) != 1 {
		return
	}
	file := external.Files[0]
	physical := c.fs.File(file.Pos())
	if !closedExampleDirectives(file) || physical == nil ||
		!filepath.IsAbs(physical.Name()) || !strings.HasSuffix(physical.Name(), "_test.go") {
		return
	}
	var root *ast.FuncDecl
	for _, item := range file.Decls {
		if g, ok := item.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			continue
		}
		fn, ok := item.(*ast.FuncDecl)
		if !ok || root != nil || fn.Recv != nil {
			return
		}
		root = fn
	}
	if root == nil || root.Body == nil {
		return
	}
	f, _ := external.Info.Defs[root.Name].(*types.Func)
	if _, ok := c.testExamples[f]; !ok {
		return
	}
	plan := c.planStockByteReplacerExample(external, file, root)
	if plan != nil && pinnedStockByteReplacerSources(c.heapGoRoot, plan.dormant != nil) {
		c.stockByteReplacerExample = plan
	}
}

func (c *Compiler) planStockByteReplacerExample(p *Package, file *ast.File, root *ast.FuncDecl) *stockByteReplacerExample {
	var impStrings, impFmt *types.PkgName
	var dormant *ast.ImportSpec
	seen := make(map[string]bool)
	for _, im := range file.Imports {
		binding := testImportObject(p, im)
		if binding == nil || binding.Pkg() != p.Type || binding.Name() == "." || binding.Name() == "_" ||
			binding.Imported() == nil || seen[binding.Imported().Path()] {
			return nil
		}
		stock := binding.Imported().Path()
		seen[stock] = true
		switch stock {
		case "strings":
			impStrings = binding
		case "fmt":
			impFmt = binding
		case "unicode", "unsafe":
			if c.pkgs[stock] != nil || stock == "unsafe" && binding.Imported() != types.Unsafe {
				return nil
			}
			for _, use := range p.Info.Uses {
				if use == binding {
					return nil
				}
			}
			if stock == "unsafe" {
				dormant = im
			}
		default:
			return nil
		}
	}
	if impStrings == nil || impFmt == nil || len(root.Body.List) == 0 || len(root.Body.List) > 9 {
		return nil
	}
	if calls := c.planStockStringReplaceExample(p, root, impStrings, impFmt); calls != nil {
		return &stockByteReplacerExample{pkg: p, file: file, dormant: dormant, transforms: calls}
	}
	if ascii := c.planStockASCIIRuneMapExample(p, root, impStrings, impFmt); ascii != nil {
		return &stockByteReplacerExample{pkg: p, file: file, dormant: dormant, ascii: ascii}
	}
	if len(root.Body.List) < 2 {
		return nil
	}
	a, _ := root.Body.List[0].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	id, _ := a.Lhs[0].(*ast.Ident)
	ctor, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if id == nil || id.Name == "_" || ctor == nil {
		return nil
	}
	v, _ := p.Info.Defs[id].(*types.Var)
	fn := c.checkedStockByteReplacerFunction(p, ctor, impStrings, "NewReplacer")
	if v == nil || fn == nil {
		return nil
	}
	name, _ := impStrings.Imported().Scope().Lookup("Replacer").(*types.TypeName)
	if name == nil || name.IsAlias() {
		return nil
	}
	named, _ := name.Type().(*types.Named)
	if named == nil || named.Obj() != name || named.TypeParams().Len() != 0 {
		return nil
	}
	pointer := types.NewPointer(named)
	rules := stockByteReplacerRules(p, ctor, fn, pointer)
	if rules == nil || !types.Identical(v.Type(), pointer) {
		return nil
	}
	replace := types.NewMethodSet(pointer).Lookup(impStrings.Imported(), "Replace")
	if replace == nil || len(replace.Index()) != 1 {
		return nil
	}
	method, _ := replace.Obj().(*types.Func)
	if method == nil || method.Pkg() != impStrings.Imported() || method.Origin() != method {
		return nil
	}
	sig := method.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), pointer) || sig.Variadic() ||
		sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), str) || !types.Identical(sig.Results().At(0).Type(), str) {
		return nil
	}
	reads := make(map[*ast.CallExpr]bool)
	readIDs := make(map[*ast.Ident]bool)
	for _, stmt := range root.Body.List[1:] {
		out, _ := stmt.(*ast.ExprStmt)
		if out == nil {
			return nil
		}
		print, _ := ast.Unparen(out.X).(*ast.CallExpr)
		if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
			c.checkedStockByteReplacerFunction(p, print, impFmt, "Println") == nil {
			return nil
		}
		call, _ := ast.Unparen(print.Args[0]).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			return nil
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return nil
		}
		x, _ := ast.Unparen(sel.X).(*ast.Ident)
		selectMethod := p.Info.Selections[sel]
		value := p.Info.Types[ast.Unparen(call.Args[0])].Value
		if x == nil || p.Info.Uses[x] != v || selectMethod == nil || selectMethod.Kind() != types.MethodVal ||
			selectMethod.Obj() != method || !types.Identical(selectMethod.Recv(), pointer) ||
			value == nil || value.Kind() != constant.String || len(constant.StringVal(value)) > 4096 {
			return nil
		}
		reads[call], readIDs[x] = true, true
	}
	for use, object := range p.Info.Uses {
		if object == v && !readIDs[use] {
			return nil
		}
	}
	return &stockByteReplacerExample{pkg: p, file: file, dormant: dormant, decl: a, local: v, rules: rules, reads: reads}
}

func (c *Compiler) checkedStockByteReplacerFunction(p *Package, n *ast.CallExpr, binding *types.PkgName, name string) *types.Func {
	f := c.standardImportedFunc(p, n)
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if f == nil || s == nil || p.Info.Selections[s] != nil || f.Pkg() != binding.Imported() ||
		f.Origin() != f || f.Pkg().Scope().Lookup(name) != f {
		return nil
	}
	x, _ := ast.Unparen(s.X).(*ast.Ident)
	if x == nil || p.Info.Uses[x] != binding {
		return nil
	}
	return f
}

func stockByteReplacerRules(p *Package, n *ast.CallExpr, fn *types.Func, ptr *types.Pointer) []stockByteReplacerRule {
	sig := fn.Type().(*types.Signature)
	if n.Ellipsis.IsValid() || len(n.Args) == 0 || len(n.Args)%2 != 0 || len(n.Args) > 64 ||
		sig.Recv() != nil || !sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Typ[types.String])) ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), ptr) {
		return nil
	}
	rules := make([]stockByteReplacerRule, 0, len(n.Args)/2)
	for i := 0; i < len(n.Args); i += 2 {
		old := p.Info.Types[ast.Unparen(n.Args[i])].Value
		new := p.Info.Types[ast.Unparen(n.Args[i+1])].Value
		if old == nil || new == nil || old.Kind() != constant.String || new.Kind() != constant.String {
			return nil
		}
		a, b := constant.StringVal(old), constant.StringVal(new)
		if len(a) != 1 || len(b) > 64 {
			return nil
		}
		rules = append(rules, stockByteReplacerRule{a[0], b})
	}
	return rules
}

func (c *Compiler) stockByteReplacerLiteral(rules []stockByteReplacerRule) string {
	rows := make([]string, len(rules))
	for i, rule := range rules {
		rows[i] = "(" + strconv.FormatUint(uint64(rule.old), 10) + "u8, " + c.sourceByteLiteral(rule.new) + ")"
	}
	return "crate::go_native_string_replacer::Replacer::from_rules(&[" + strings.Join(rows, ", ") + "])"
}

func (e Emitter) defineStockByteReplacerExample(n *ast.AssignStmt) string {
	q := e.c.stockByteReplacerExample
	if q == nil || q.pkg != e.p || !e.example {
		return ""
	}
	if a := q.ascii; a != nil && a.decl == n {
		return "let " + e.object(a.local, a.local.Name()) + ": &[u8; 128] = " +
			e.c.sourceByteLiteral(string(a.table[:])) + ";\n"
	}
	if q.decl != n {
		return ""
	}
	q.used = true
	return "let " + e.object(q.local, q.local.Name()) + " = " + e.c.stockByteReplacerLiteral(q.rules) + ";\n"
}

func (e Emitter) emitStockByteReplacerExample(n *ast.CallExpr) string {
	q := e.c.stockByteReplacerExample
	if q == nil || q.pkg != e.p || !e.example {
		return ""
	}
	if op := q.transforms[n]; op != 0 {
		return e.renderStringTransform(n, op)
	}
	if a := q.ascii; a != nil && a.call == n {
		a.used = true
		return renderNativeASCIIRuneMapCall(e.eval(n.Args[1], types.Typ[types.String]), e.object(a.local, a.local.Name()))
	}
	if !q.reads[n] {
		return ""
	}
	q.used = true
	// 4096 input bytes times at most 64 output bytes per key cannot
	// reach the selected Go allocator's byte-slice size panic.
	return e.object(q.local, q.local.Name()) + ".replace(" + e.eval(n.Args[0], types.Typ[types.String]) +
		").expect(\"proved bounded original byte replacement\")"
}

func (c *Compiler) emitStockByteReplacerRuntime(top *strings.Builder) {
	q := c.stockByteReplacerExample
	if q == nil {
		return
	}
	if a := q.ascii; a != nil && a.used {
		c.emitNativeASCIIRuneMapModule(top, true)
	}
	if !q.used {
		return
	}
	top.WriteString("#[cfg(test)]\nmod go_native_string_replacer;\n")
	c.files["src/go_native_string_replacer.rs"] = stockByteReplacerRuntime
	c.files["GO-STOCK-STRING-REPLACER.txt"] = stockByteReplacerLicense
}

type stockByteReplacerSourcePin struct {
	path string
	size int64
	sha  string
}

func pinnedStockByteReplacerSources(root string, unsafeDormant bool) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	pins := []stockByteReplacerSourcePin{
		{"src/strings/builder.go", 3577, "02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b"},
		{"src/strings/clone.go", 809, "5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b"},
		{"src/strings/compare.go", 630, "af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85"},
		{"src/strings/iter.go", 3456, "067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a"},
		{"src/strings/reader.go", 3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		{"src/strings/replace.go", 14875, "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba"},
		{"src/strings/search.go", 4227, "4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1"},
		{"src/strings/strings.go", 33374, "ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
		{"src/internal/stringslite/strings.go", 3001, "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
		{"src/runtime/malloc.go", 90694, "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f"},
		{"src/runtime/slice.go", 18967, "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"},
	}
	dirs := []string{"src/strings", "src/internal/stringslite"}
	if unsafeDormant {
		dirs = append(dirs, "src/unsafe")
		pins = append(pins, stockByteReplacerSourcePin{
			"src/unsafe/unsafe.go", 12391, "139f79859cb2c690b63b56afe5c385b694ca418ce2dead0ab9d6b1568fad933c"})
	}
	for _, rel := range dirs {
		dir := filepath.Join(root, filepath.FromSlash(rel))
		st, err := os.Lstat(dir)
		if err != nil || !st.IsDir() {
			return false
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		allow := make(map[string]bool)
		for _, pin := range pins {
			if filepath.ToSlash(filepath.Dir(pin.path)) == rel {
				allow[filepath.Base(pin.path)] = true
			}
		}
		n := 0
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), "_test.go") && entry.Type().IsRegular() {
				continue
			}
			if !entry.Type().IsRegular() || !allow[entry.Name()] {
				return false
			}
			n++
		}
		if n != len(allow) || n == 0 {
			return false
		}
	}
	for _, pin := range pins {
		file := filepath.Join(root, filepath.FromSlash(pin.path))
		st, err := os.Lstat(file)
		if err != nil || !st.Mode().IsRegular() || st.Size() != pin.size {
			return false
		}
		f, err := os.Open(file)
		if err != nil {
			return false
		}
		opened, err := f.Stat()
		if err != nil || !opened.Mode().IsRegular() || opened.Size() != pin.size || !os.SameFile(st, opened) {
			_ = f.Close()
			return false
		}
		data, err := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		digest := sha256.Sum256(data)
		if err != nil || closeErr != nil || int64(len(data)) != pin.size || hex.EncodeToString(digest[:]) != pin.sha {
			return false
		}
	}
	return true
}

//go:embed runtime/go_native_string_replacer.rs
var stockByteReplacerRuntime []byte

//go:embed runtime/go_native_string_replacer.LICENSE
var stockByteReplacerLicense []byte
