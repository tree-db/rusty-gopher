package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// An export archive for exactly one external source owner, not a global
// alias or a Rust implementation of a rebuilt Go package.
type rebuiltFmtEdge struct {
	id      string
	archive []byte
	typed   *types.Package
}

// Digest of the actual active source inputs of pinned Go 1.26.3 fmt's
// ordinary dependency closure (Linux amd64 v1, CGO off) and assembler headers.
// The external run reuses those same inputs; the only permitted augmentation,
// export_test.go, is pinned separately.
const rebuiltFmtStockInputDigest = "745f09fb2849f2a2eabafa811fc9cda86de6d4b6bb7278edccadf8a4e736cea1"
const rebuiltTestExportDigest = "40e377c07dd9c975b201cc99c6873abe75fb3b286127db8a84725d911b19c2f7"

// Hash exactly the inspected regular file. Limit even a concurrently
// growing input to one byte beyond the expected length.
func rebuiltFileDigest(path string, st os.FileInfo, buf []byte) ([sha256.Size]byte, bool) {
	var sum [sha256.Size]byte
	if !st.Mode().IsRegular() || st.Size() < 0 {
		return sum, false
	}
	file, err := os.Open(path)
	if err != nil {
		return sum, false
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(st, opened) || opened.Size() != st.Size() {
		return sum, false
	}
	h := sha256.New()
	n, err := io.CopyBuffer(h, io.LimitReader(file, st.Size()+1), buf)
	if err != nil || n != st.Size() {
		return sum, false
	}
	h.Sum(sum[:0])
	return sum, true
}

func matchesRebuiltStockFile(path, expected string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return false
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	var buf [32 << 10]byte
	sum, ok := rebuiltFileDigest(path, st, buf[:])
	return ok && hex.EncodeToString(sum[:]) == expected
}

func (c *Compiler) certifyRebuiltFmt(p *Package, x GoPackage, listed map[string]GoPackage) *rebuiltFmtEdge {
	const target = "math/bits"
	const suffix = " [math/bits.test]"
	const augment = target + suffix
	id := x.ImportMap["fmt"]
	if id == "" || p.ImportPath != target || !p.Goroot || !p.Standard || c.stockArithmetic == nil ||
		!slices.Equal(p.TestGoFiles, []string{"export_test.go"}) {
		return nil
	}
	reject := func(detail string) { fail("external-rebuilt-fmt", detail) }
	if id != "fmt"+suffix || c.pkgs["fmt"] != nil {
		reject("fmt remap must target the pinned standard test variant, not a translated package")
	}

	// The only new package declaration is an exported name for an
	// existing private constant. Preserve it in the actual source type
	// check, prove it neither initializes state nor shadows a predeclared
	// binding, and don't reason from a filename or hash alone.
	var ex *ast.File
	for _, f := range p.Files {
		if filepath.Base(c.fs.File(f.Pos()).Name()) == "export_test.go" {
			ex = f
		}
	}
	if ex == nil || len(ex.Decls) != 1 {
		reject("expected the original math/bits compile-time test export")
	}
	d, ok := ex.Decls[0].(*ast.GenDecl)
	if !ok || d.Tok != token.CONST || len(d.Specs) != 1 {
		reject("expected one original math/bits test constant")
	}
	v, ok := d.Specs[0].(*ast.ValueSpec)
	if !ok || v.Type != nil || len(v.Names) != 1 || v.Names[0].Name != "DeBruijn64" || len(v.Values) != 1 {
		reject("unexpected original math/bits test constant shape")
	}
	if value, ok := v.Values[0].(*ast.Ident); !ok || value.Name != "deBruijn64" {
		reject("expected the original private constant alias")
	}
	exportFile := filepath.Join(p.Dir, "export_test.go")
	if !matchesRebuiltStockFile(exportFile, rebuiltTestExportDigest) {
		reject("unexpected stock source identity: export_test.go")
	}
	fmtRow, ok := listed[id]
	if !ok || fmtRow.Export == "" || fmtRow.ForTest != target {
		reject("missing exact rebuilt fmt export archive")
	}
	env := exec.Command("go", "env", "-json", "CGO_ENABLED", "GOROOT")
	env.Dir = c.root
	env.Env = append(os.Environ(), "GOWORK=off")
	var selected struct{ CGO_ENABLED, GOROOT string }
	if raw, err := env.Output(); err != nil || json.Unmarshal(raw, &selected) != nil || selected.CGO_ENABLED != "0" {
		reject("the pinned fmt source graph requires CGO_ENABLED=0")
	}
	if !filepath.IsAbs(selected.GOROOT) || filepath.Join(selected.GOROOT, "src") != c.root {
		reject("the rebuilt fmt graph requires the selected stock SDK")
	}

	// Some ordinary exports do not exist in the mixed go-list graph.
	// An independent ordinary metadata listing requires no compilation
	// and is used only for comparison; it never supplies the fmt export.
	list := externalUnitList(selected.GOROOT, "fmt")
	ordinary := listOrdinaryRebuiltInputs(list, "external-rebuilt-fmt", "fmt")
	seen := map[string]bool{}
	var visit func(string)
	visit = func(key string) {
		if seen[key] || key == augment {
			return // the full combined-source identity is checked by the caller
		}
		seen[key] = true
		row, listedOK := listed[key]
		plain, rebuilt := strings.CutSuffix(key, suffix)
		actual := ordinary[plain]
		if !listedOK || actual.ImportPath == "" || actual.ForTest != "" ||
			!row.Standard || !row.Goroot || row.Module != nil || !actual.Standard || !actual.Goroot || actual.Module != nil ||
			row.Dir != filepath.Join(c.root, filepath.FromSlash(plain)) || actual.Dir != row.Dir ||
			row.Name != actual.Name || rebuilt && row.ForTest != target || !rebuilt && row.ForTest != "" ||
			!sameRebuiltFmtInputFiles(row, actual) || c.pkgs[plain] != nil {
			reject("unsupported source identity for rebuilt fmt dependency: " + key)
		}
		canonical := make([]string, 0, len(row.Imports))
		remaps := map[string]string{}
		for _, dep := range row.Imports {
			name, changed := strings.CutSuffix(dep, suffix)
			if changed {
				remaps[name] = dep
			}
			canonical = append(canonical, name)
		}
		if !sameTestImportMultiset(canonical, actual.Imports) || !maps.Equal(row.ImportMap, remaps) {
			reject("fmt variant changes ordinary dependency edges: " + key)
		}
		for _, dep := range row.Imports {
			visit(dep)
		}
	}
	visit(id)
	if digest, ok := fmtStockInputsDigest(c.root, ordinary); !ok || digest != rebuiltFmtStockInputDigest {
		reject("active fmt dependency sources differ from the pinned stock closure")
	}
	if !slices.Contains(fmtRow.Imports, "math"+suffix) {
		reject("fmt variant did not import its real rebuilt math dependency")
	}
	archive, err := os.ReadFile(fmtRow.Export)
	if err != nil || len(archive) == 0 {
		reject("could not pin the context's exact exported fmt archive")
	}
	// The fmt proof also applies in include and examples modes. In those
	// modes capture the parser manifest without granting recovery proof authority.
	if c.externalUnitSelection == nil {
		c.captureExternalUnitSelection(p, false)
	}
	c.retainExternalUnitInputs(nil)
	c.externalUnitSDK = &rebuiltTestSources{
		list: list, digest: rebuiltFmtStockInputDigest, closure: "fmt",
		exportFile: exportFile, exportDigest: rebuiltTestExportDigest,
	}
	return &rebuiltFmtEdge{id: id, archive: archive}
}

func listOrdinaryRebuiltInputs(cmd *exec.Cmd, feature, label string) map[string]GoPackage {
	ordinary, err := readOrdinaryRebuiltInputs(cmd, label)
	if err != nil {
		fail(feature, err.Error())
	}
	return ordinary
}

func readOrdinaryRebuiltInputs(cmd *exec.Cmd, label string) (map[string]GoPackage, error) {
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("could not establish ordinary %s dependency metadata", label)
	}
	ordinary := map[string]GoPackage{}
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var row GoPackage
		err := dec.Decode(&row)
		if err == io.EOF {
			return ordinary, nil
		}
		if err != nil || row.ImportPath == "" || ordinary[row.ImportPath].ImportPath != "" {
			return nil, fmt.Errorf("malformed ordinary %s dependency listing", label)
		}
		ordinary[row.ImportPath] = row
	}
}

// Include active sources and assembly inputs. The ordinary graph describes
// source identity and does not supply any of the rebuilt exports.
func fmtStockInputsDigest(src string, packages map[string]GoPackage) (string, bool) {
	root := filepath.Dir(src)
	files := map[string]os.FileInfo{}
	add := func(file string) bool {
		local, err := filepath.Rel(root, file)
		resolved, pathErr := filepath.EvalSymlinks(file)
		st, statErr := os.Lstat(file)
		if err != nil || pathErr != nil || statErr != nil || !in(root, file) || file != resolved || !st.Mode().IsRegular() {
			return false
		}
		files[filepath.ToSlash(local)] = st
		return true
	}
	for key, pkg := range packages {
		if pkg.ForTest != "" || !pkg.Goroot || !pkg.Standard || pkg.Module != nil || pkg.Dir != filepath.Join(src, filepath.FromSlash(key)) || len(pkg.CgoFiles) != 0 {
			return "", false
		}
		for _, set := range [][]string{
			pkg.GoFiles, pkg.SFiles, pkg.CFiles, pkg.CXXFiles, pkg.HFiles, pkg.MFiles,
			pkg.FFiles, pkg.SwigFiles, pkg.SwigCXXFiles, pkg.SysoFiles, pkg.EmbedFiles,
		} {
			for _, name := range set {
				file := filepath.Join(pkg.Dir, filepath.FromSlash(name))
				if !in(pkg.Dir, file) || !add(file) {
					return "", false
				}
			}
		}
	}
	headers, err := filepath.Glob(filepath.Join(root, "pkg", "include", "*.h"))
	if err != nil || len(headers) == 0 {
		return "", false
	}
	for _, file := range headers {
		if !add(file) {
			return "", false
		}
	}
	// The Linux and generic amd64 runtime assembly include this header
	// even with CGO disabled. Go list reports it under neither the active
	// runtime package's HFiles nor the standard assembler header directory.
	if !add(filepath.Join(src, "runtime", "cgo", "abi_amd64.h")) {
		return "", false
	}
	sum := sha256.New()
	var buf [32 << 10]byte
	for _, rel := range slices.Sorted(maps.Keys(files)) {
		hash, ok := rebuiltFileDigest(filepath.Join(root, filepath.FromSlash(rel)), files[rel], buf[:])
		if !ok {
			return "", false
		}
		sum.Write([]byte(rel))
		sum.Write([]byte{0})
		sum.Write(hash[:])
	}
	return hex.EncodeToString(sum.Sum(nil)), true
}

func sameRebuiltFmtInputFiles(a, b GoPackage) bool {
	return sameRebuiltActiveInputFiles(a, b) &&
		slices.Equal(a.IgnoredGoFiles, b.IgnoredGoFiles) && slices.Equal(a.IgnoredOtherFiles, b.IgnoredOtherFiles)
}

func sameRebuiltActiveInputFiles(a, b GoPackage) bool {
	return slices.Equal(a.GoFiles, b.GoFiles) && slices.Equal(a.CgoFiles, b.CgoFiles) &&
		slices.Equal(a.SFiles, b.SFiles) &&
		slices.Equal(a.CFiles, b.CFiles) && slices.Equal(a.CXXFiles, b.CXXFiles) &&
		slices.Equal(a.MFiles, b.MFiles) && slices.Equal(a.HFiles, b.HFiles) &&
		slices.Equal(a.FFiles, b.FFiles) && slices.Equal(a.SysoFiles, b.SysoFiles) &&
		slices.Equal(a.SwigFiles, b.SwigFiles) && slices.Equal(a.SwigCXXFiles, b.SwigCXXFiles) &&
		slices.Equal(a.EmbedFiles, b.EmbedFiles) && slices.Equal(a.EmbedPatterns, b.EmbedPatterns)
}

type sourceOwnerImporter func(string) (*types.Package, error)

func (f sourceOwnerImporter) Import(path string) (*types.Package, error) { return f(path) }

func (c *Compiler) sourceImporter(p *Package) types.Importer {
	if c.officialRundir {
		return sourceOwnerImporter(func(path string) (*types.Package, error) {
			if id := p.ImportMap[path]; id != "" {
				path = id
			}
			return c.Import(path)
		})
	}

	fmtEdge := p.rebuiltFmt
	if fmtEdge == nil && len(p.rebuiltRuntimeTesting) == 0 {
		return c
	}
	local := importer.ForCompiler(c.fs, "gc", func(path string) (io.ReadCloser, error) {
		if path == "fmt" && fmtEdge != nil {
			return io.NopCloser(bytes.NewReader(fmtEdge.archive)), nil
		}
		if edge, ok := p.rebuiltRuntimeTesting[path]; ok {
			return io.NopCloser(bytes.NewReader(edge.archive)), nil
		}
		return nil, os.ErrNotExist
	})
	return sourceOwnerImporter(func(path string) (*types.Package, error) {
		isFmt := path == "fmt" && fmtEdge != nil
		if _, ok := p.rebuiltRuntimeTesting[path]; !isFmt && !ok {
			return c.Import(path)
		}
		pkg, err := local.Import(path)
		if err != nil {
			return nil, err
		}
		if isFmt {
			if pkg == nil || pkg.Path() != "fmt" {
				fail("external-rebuilt-fmt", "rebuilt export does not identify as canonical fmt")
			}
			fmtEdge.typed = pkg
		} else {
			checkRebuiltTestExportType(path, pkg)
		}
		return pkg, nil
	})
}

// The existing Rust stdout and test-number adapters handle the exact calls
// below, not an
// imported fmt function value, returned (n,error), custom formatter, or
// general Go stdlib execution.
func (c *Compiler) checkRebuiltFmtCalls(p *Package) {
	edge := p.rebuiltFmt
	if edge == nil {
		return
	}
	if edge.typed == nil {
		fail("external-rebuilt-fmt", "owner did not type check with its exact fmt export")
	}
	line, ok := edge.typed.Scope().Lookup("Println").(*types.Func)
	if !ok || !rebuiltFmtSignature(line.Type().(*types.Signature), false) {
		fail("external-rebuilt-fmt", "pinned fmt.Println export signature differs")
	}
	format, ok := edge.typed.Scope().Lookup("Printf").(*types.Func)
	if !ok || !rebuiltFmtSignature(format.Type().(*types.Signature), true) {
		fail("external-rebuilt-fmt", "pinned fmt.Printf export signature differs")
	}
	approved := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		for _, r := range c.testFileRoots(p, file) {
			if r.Kind != "example" {
				continue
			}
			for _, d := range file.Decls {
				decl, ok := d.(*ast.FuncDecl)
				if !ok || decl.Name.Name != r.Name || decl.Body == nil {
					continue
				}
				for _, s := range decl.Body.List {
					stmt, ok := s.(*ast.ExprStmt)
					if !ok {
						continue
					}
					call, ok := stmt.X.(*ast.CallExpr)
					if !ok || call.Ellipsis.IsValid() {
						continue
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					id, ok := sel.X.(*ast.Ident)
					if !ok {
						continue
					}
					f := p.Info.ObjectOf(sel.Sel)
					safe := f == line && len(call.Args) == 1 && rebuiltFmtBuiltinArgument(p.Info.TypeOf(call.Args[0])) ||
						f == format && rebuiltFmtPrintfArguments(p.Info, call)
					if safe {
						approved[id], approved[sel.Sel] = true, true
					}
				}
			}
		}
	}
	var rejectAt *ast.Ident
	for id, obj := range p.Info.Uses {
		pn, isImport := obj.(*types.PkgName)
		boundary := isImport && pn.Imported() == edge.typed || obj.Pkg() == edge.typed
		if boundary && !approved[id] && (rejectAt == nil || id.Pos() < rejectAt.Pos()) {
			rejectAt = id
		}
	}
	if rejectAt != nil {
		c.bad(rejectAt.Pos(), "external-rebuilt-fmt", "only direct Example fmt.Println (one built-in scalar) or fmt.Printf (scoped %b/%d integers) statements are supported; also bare %v for builtin uint32, uint64 and their ordinary slices")
	}
	if len(approved) == 0 {
		fail("external-rebuilt-fmt", "the rebuilt fmt edge has no native stdout adapter call")
	}
}

func rebuiltFmtSignature(sig *types.Signature, format bool) bool {
	arity := 1
	if format {
		arity = 2
	}
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != arity || sig.Results().Len() != 2 ||
		format && !types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) {
		return false
	}
	par, ok := sig.Params().At(arity - 1).Type().(*types.Slice)
	return ok && types.Identical(par.Elem(), types.Universe.Lookup("any").Type()) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) &&
		types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

func rebuiltFmtBuiltinArgument(t types.Type) bool {
	basic, ok := t.(*types.Basic)
	if !ok {
		return false
	}
	switch basic.Kind() {
	case types.Bool, types.UntypedBool, types.String, types.UntypedString,
		types.Int, types.UntypedInt, types.Uint, types.Int8, types.Uint8, types.Int16, types.Uint16,
		types.Int32, types.UntypedRune, types.Uint32, types.Int64, types.Uint64:
		return true
	default:
		return false
	}
}

func rebuiltFmtBinaryArgument(info *types.Info, expr ast.Expr) bool {
	t, ok := info.TypeOf(expr).(*types.Basic)
	if !ok || t.Kind() == types.Uintptr || t.Info()&types.IsInteger == 0 {
		return false
	}
	if t.Info()&types.IsUnsigned != 0 {
		return true
	}
	// Rust's binary formatting of a negative signed value is not Go's.
	// Nonnegative integer constants print identically and let the exact
	// unchanged stock Examples keep their ordinary arguments.
	v := info.Types[expr].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) >= 0
}

// Bare %v at an authenticated rebuilt-fmt Example call may see unsigned
// words and ordinary slices of those exact builtin words. Defined types
// are not interchangeable here: fmt may invoke their methods.
func rebuiltFmtUnsignedWord(t types.Type) bool {
	return t != nil && (types.Identical(t, types.Typ[types.Uint32]) ||
		types.Identical(t, types.Typ[types.Uint64]))
}

func rebuiltFmtUnsignedSlice(t types.Type) bool {
	s, ok := types.Unalias(t).(*types.Slice)
	return ok && rebuiltFmtUnsignedWord(s.Elem())
}

func rebuiltFmtPrintfArguments(info *types.Info, n *ast.CallExpr) bool {
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		return false
	}
	v := info.Types[n.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	f, arg := constant.StringVal(v), 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		at := i + 1
		d, issue := readFormatDirective(f, at, true)
		if issue != "" || d.decimalPadding != 0 {
			return false
		}
		i = d.end
		if d.verb == '%' {
			continue
		}
		if arg >= len(n.Args) {
			return false
		}
		a := n.Args[arg]
		arg++
		switch d.verb {
		case 'b':
			if !rebuiltFmtBinaryArgument(info, a) {
				return false
			}
		case 'd':
			t, ok := info.TypeOf(a).(*types.Basic)
			if !ok || t.Kind() == types.Uintptr || t.Info()&types.IsInteger == 0 {
				return false
			}
		case 'v':
			t := info.TypeOf(a)
			if d.end != at || t == nil || !rebuiltFmtUnsignedWord(t) && !rebuiltFmtUnsignedSlice(t) {
				return false
			}
		default:
			return false
		}
	}
	return arg == len(n.Args)
}
