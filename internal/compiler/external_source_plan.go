package compiler

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const externalSourceFeature = "external-source"

type externalSourcePin struct {
	Package string            `json:"package"`
	Module  string            `json:"module"`
	Version string            `json:"version"`
	Sum     string            `json:"sum"`
	GoMod   string            `json:"app_go_mod_sha256"`
	GoSum   string            `json:"app_go_sum_sha256"`
	GoFiles map[string]string `json:"go_files_sha256"`
}

type externalSourcePlan struct {
	pin     externalSourcePin
	rows    map[string]GoPackage
	raw     map[string][]byte
	env     []string
	cache   string
	receipt []byte
}

var externalSourcePath = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)+$`)
var externalSourceVersion = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+([a-z0-9.-]*)$`)
var externalSourceFile = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*\.go$`)

func externalReject(detail string) { fail(externalSourceFeature, detail) }

func externalSHA(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func externalDigest(s string) bool {
	raw, err := hex.DecodeString(s)
	return err == nil && len(raw) == 32 && s == strings.ToLower(s)
}

func externalReadPin(name string) (externalSourcePin, error) {
	var p externalSourcePin
	before, err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() || before.Size() > 16384 {
		return p, fmt.Errorf("invalid bounded dependency source pin")
	}
	f, err := os.Open(name)
	if err != nil {
		return p, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || !os.SameFile(before, stat) || !stat.Mode().IsRegular() || stat.Size() > 16384 {
		return p, fmt.Errorf("invalid bounded dependency source pin")
	}
	d := json.NewDecoder(io.LimitReader(f, 16385))
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil {
		return p, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return p, fmt.Errorf("unexpected data after dependency source pin")
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(p.Sum, "h1:"))
	if err != nil || !strings.HasPrefix(p.Sum, "h1:") || len(decoded) != 32 ||
		!externalSourcePath.MatchString(p.Module) || !externalSourcePath.MatchString(p.Package) ||
		(p.Package != p.Module && !strings.HasPrefix(p.Package, p.Module+"/")) ||
		!externalSourceVersion.MatchString(p.Version) || !externalDigest(p.GoMod) ||
		!externalDigest(p.GoSum) || len(p.GoFiles) == 0 || len(p.GoFiles) > 16 {
		return p, fmt.Errorf("invalid dependency module, version or file pin")
	}
	for file, digest := range p.GoFiles {
		if !fs.ValidPath(file) || path.Base(file) != file || !externalSourceFile.MatchString(file) ||
			strings.HasSuffix(file, "_test.go") || !externalDigest(digest) {
			return p, fmt.Errorf("invalid dependency Go file pin")
		}
	}
	return p, nil
}

func externalCheckApp(root string, p externalSourcePin) {
	for _, item := range []struct{ name, digest string }{{"go.mod", p.GoMod}, {"go.sum", p.GoSum}} {
		name, digest := item.name, item.digest
		raw, err := externalSourceReadCache(root, name, 1<<20)
		if err != nil || externalSHA(raw) != digest {
			externalReject("app " + name + " pin mismatch")
		}
		if name == "go.sum" {
			want := p.Module + " " + p.Version + " " + p.Sum
			found := false
			for _, line := range strings.Split(string(raw), "\n") {
				found = found || line == want
			}
			if !found {
				externalReject("dependency module sum absent from pinned app go.sum")
			}
		}
	}
}

func externalGo(root string, env []string, args ...string) []byte {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Env = root, env
	raw, err := cmd.Output()
	if err != nil {
		externalReject("pinned offline Go metadata command failed")
	}
	return raw
}

func newExternalSourcePlan(root, manifest string) *externalSourcePlan {
	p, err := externalReadPin(manifest)
	if err != nil {
		externalReject(err.Error())
	}
	externalCheckApp(root, p)
	if _, err := os.Lstat(filepath.Join(root, "@modules")); !os.IsNotExist(err) {
		externalReject("app occupies reserved module source namespace")
	}
	if work := os.Getenv("GOWORK"); work != "" && work != "off" {
		externalReject("Go workspace is not admitted")
	}
	if flags := strings.TrimSpace(os.Getenv("GOFLAGS")); flags != "" && flags != "-mod=readonly" {
		externalReject("ambient Go flags, overlays and alternate modfiles are not admitted")
	}
	if os.Getenv("GOEXPERIMENT") != "" {
		externalReject("Go experiments are not admitted")
	}
	env := []string{}
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if (strings.HasPrefix(key, "GO") && key != "GOROOT" && key != "GOPATH" && key != "GOMODCACHE") || key == "GODEBUG" {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "GOENV=off", "GOTOOLCHAIN=local", "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOSUMDB=off", "GOTELEMETRY=off",
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0")
	if os.Getenv("GOWORK") == "" && strings.TrimSpace(string(externalGo(root, env, "env", "GOWORK"))) != "" {
		externalReject("Go workspace is not admitted")
	}
	env = append(env, "GOWORK=off")
	var metadata struct{ GOVERSION, GOROOT, GOMODCACHE, GOMOD string }
	if err := json.Unmarshal(externalGo(root, env, "env", "-json", "GOVERSION", "GOROOT", "GOMODCACHE", "GOMOD"), &metadata); err != nil ||
		metadata.GOVERSION != "go1.26.3" || !filepath.IsAbs(metadata.GOROOT) ||
		!filepath.IsAbs(metadata.GOMODCACHE) || filepath.Clean(metadata.GOMOD) != filepath.Join(root, "go.mod") {
		externalReject("requires the pinned Go 1.26.3 module profile")
	}
	var module struct{ Replace []json.RawMessage }
	if err := json.Unmarshal(externalGo(root, env, "mod", "edit", "-json"), &module); err != nil || len(module.Replace) != 0 {
		externalReject("Go module replacements are not admitted")
	}
	return &externalSourcePlan{pin: p, rows: map[string]GoPackage{}, raw: map[string][]byte{}, env: env, cache: filepath.Clean(metadata.GOMODCACHE)}
}

func (s *externalSourcePlan) note(row GoPackage) {
	if _, exists := s.rows[row.ImportPath]; exists || row.ForTest != "" ||
		(row.Module != nil && row.Module.Replace != nil) {
		externalReject("duplicate, test variant or replaced Go package metadata")
	}
	s.rows[row.ImportPath] = row
}

// Reject an opaque-to-source cut crossing anywhere in the complete graph;
// every transitive opaque path into source must cross one such edge.
func (s *externalSourcePlan) checkCut(selected map[string]*Package) {
	keys := make([]string, 0, len(s.rows))
	for key := range s.rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		row := s.rows[key]
		edges := append([]string(nil), row.Imports...)
		for alias := range row.ImportMap {
			edges = append(edges, alias)
		}
		sort.Strings(edges)
		for _, declared := range edges {
			id := declared
			if resolved := row.ImportMap[declared]; resolved != "" {
				id = resolved
			}
			if _, ok := s.rows[id]; !ok {
				externalReject("missing canonical Go import metadata: " + id)
			}
			if selected[row.ImportPath] == nil && selected[id] != nil {
				externalReject("opaque Go package imports a source-selected package: " + row.ImportPath + " -> " + id)
			}
			if selected[row.ImportPath] != nil && id != declared {
				externalReject("remapped imports in selected packages are not admitted")
			}
		}
	}
}

func externalZipFiles(raw []byte, pin externalSourcePin) map[string][]byte {
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(z.File) > 4096 {
		externalReject("invalid bounded dependency module zip")
	}
	entries := append([]*zip.File(nil), z.File...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	outer := sha256.New()
	prefix := pin.Module + "@" + pin.Version + "/"
	target := prefix
	if pin.Package != pin.Module {
		target += strings.TrimPrefix(pin.Package, pin.Module+"/") + "/"
	}
	files := map[string][]byte{}
	names := map[string]bool{}
	var total uint64
	for _, f := range entries {
		if f.UncompressedSize64 > 8<<20 {
			externalReject("oversized dependency module zip entry")
		}
		total += f.UncompressedSize64
		if !fs.ValidPath(f.Name) || strings.ContainsAny(f.Name, "\\\r\n") ||
			!strings.HasPrefix(f.Name, prefix) || !f.Mode().IsRegular() ||
			names[strings.ToLower(f.Name)] || total > 64<<20 {
			externalReject("invalid, duplicate, linked or oversized dependency module zip entry")
		}
		names[strings.ToLower(f.Name)] = true
		reader, err := f.Open()
		if err != nil {
			externalReject("invalid dependency module zip entry data")
		}
		body, err := io.ReadAll(io.LimitReader(reader, int64(f.UncompressedSize64)+1))
		reader.Close()
		if err != nil || uint64(len(body)) != f.UncompressedSize64 {
			externalReject("invalid dependency module zip entry size")
		}
		fmt.Fprintf(outer, "%s  %s\n", externalSHA(body), f.Name)
		if name, ok := strings.CutPrefix(f.Name, target); ok && pin.GoFiles[name] != "" {
			if externalSHA(body) != pin.GoFiles[name] {
				externalReject("dependency Go file pin mismatch: " + name)
			}
			files[name] = body
		}
	}
	if "h1:"+base64.StdEncoding.EncodeToString(outer.Sum(nil)) != pin.Sum || len(files) != len(pin.GoFiles) {
		externalReject("dependency module zip or selected file set does not match pin")
	}
	return files
}

func externalFileCheck(file *ast.File) {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			text := comment.Text
			if strings.Contains(text, "go:") || strings.HasPrefix(text, "//line ") || strings.HasPrefix(text, "/*line ") {
				externalReject("dependency source directives are not admitted")
			}
		}
	}
	for _, d := range file.Decls {
		switch decl := d.(type) {
		case *ast.GenDecl:
			if decl.Tok != token.IMPORT {
				externalReject("dependency globals and other package declarations are not admitted")
			}
		case *ast.FuncDecl:
			if decl.Name.Name == "init" || decl.Recv != nil || decl.Body == nil {
				externalReject("dependency init, receiver or bodyless declaration is not admitted")
			}
		default:
			externalReject("unrecognized dependency declaration")
		}
	}
	for _, spec := range file.Imports {
		if spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
			externalReject("dependency side-effect or dot import is not admitted")
		}
	}
}

func (s *externalSourcePlan) materialize(c *Compiler, primary *Package) {
	row, ok := s.rows[s.pin.Package]
	if !ok || primary == nil || primary.Name != "main" || c.pkgs[s.pin.Package] != nil ||
		row.Standard || row.Goroot || row.Name == "main" || !row.DepOnly ||
		row.Module == nil || row.Module.Main || row.Module.Path != s.pin.Module || row.Module.Version != s.pin.Version ||
		len(row.GoFiles) != len(s.pin.GoFiles) ||
		len(row.CgoFiles)+len(row.SFiles)+len(row.CFiles)+len(row.CXXFiles)+len(row.MFiles)+len(row.HFiles)+len(row.FFiles)+
			len(row.SwigFiles)+len(row.SwigCXXFiles)+len(row.SysoFiles)+len(row.EmbedFiles)+len(row.EmbedPatterns) > 0 {
		externalReject("dependency is not the exact ordinary module package")
	}
	moduleDir := filepath.Join(s.cache, filepath.FromSlash(s.pin.Module+"@"+s.pin.Version))
	packageDir := moduleDir
	if row.ImportPath != s.pin.Module {
		packageDir = filepath.Join(moduleDir, filepath.FromSlash(strings.TrimPrefix(row.ImportPath, s.pin.Module+"/")))
	}
	if rr, err := filepath.EvalSymlinks(row.Dir); err != nil || rr != packageDir ||
		row.Dir != packageDir || row.Module.Dir != moduleDir {
		externalReject("dependency package metadata does not identify the pinned Go module cache directory")
	}
	for _, imp := range row.Imports {
		meta := s.rows[imp]
		// The audit is intentionally limited to the stock language helpers
		// with no extra application initializer at this pinned Go profile.
		if imp != "cmp" && imp != "slices" || !meta.Standard || !meta.Goroot {
			externalReject("dependency has an unproved import: " + imp)
		}
	}
	archive := "cache/download/" + s.pin.Module + "/@v/" + s.pin.Version + ".zip"
	raw, err := externalSourceReadCache(s.cache, archive, 16<<20)
	if err != nil {
		externalReject("read pinned dependency zip: " + err.Error())
	}
	files := externalZipFiles(raw, s.pin)
	row.TestGoFiles, row.XTestGoFiles, row.IgnoredGoFiles = nil, nil, nil
	p := &Package{GoPackage: row}
	fileSeen := map[string]bool{}
	actualImports := map[string]bool{}
	for _, name := range row.GoFiles {
		b := files[name]
		if fileSeen[name] || b == nil {
			externalReject("dependency build-selected Go file list does not match pin")
		}
		fileSeen[name] = true
		// Use a reserved logical filename for tokens and provenance. No
		// operation in the compiler may reread this nonexistent path.
		rel := "@modules/" + s.pin.Module + "@" + s.pin.Version
		if row.ImportPath != s.pin.Module {
			rel += "/" + strings.TrimPrefix(row.ImportPath, s.pin.Module+"/")
		}
		fname := filepath.Join(c.root, filepath.FromSlash(rel+"/"+name))
		s.raw[fname] = b
		f, err := parser.ParseFile(c.fs, fname, b, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			externalReject("cannot parse authenticated dependency Go source")
		}
		externalFileCheck(f)
		for _, imported := range f.Imports {
			name, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				externalReject("invalid authenticated dependency import")
			}
			actualImports[name] = true
		}
		p.Files = append(p.Files, f)
	}
	for _, name := range row.Imports {
		if !actualImports[name] {
			externalReject("dependency source imports do not match Go metadata")
		}
		delete(actualImports, name)
	}
	if len(actualImports) != 0 {
		externalReject("dependency source imports do not match Go metadata")
	}
	c.pkgs[row.ImportPath] = p
	s.checkCut(c.pkgs)
	externalCheckApp(c.root, s.pin)
}

// A first-pass proof binds direct call nodes and rejects package alias
// uses outside those exact nodes. Import declarations use Defs/Implicits,
// not Uses, and are therefore not confused with source references here.
func externalCallee(p *Package, call *ast.CallExpr) (ast.Expr, *ast.Ident) {
	fun := ast.Unparen(call.Fun)
	switch x := fun.(type) {
	case *ast.IndexExpr:
		if !p.Info.Types[fun].IsType() {
			fun = ast.Unparen(x.X)
		}
	case *ast.IndexListExpr:
		fun = ast.Unparen(x.X)
	}
	switch x := fun.(type) {
	case *ast.Ident:
		return x, x
	case *ast.SelectorExpr:
		return x, x.Sel
	}
	return fun, nil
}

func (s *externalSourcePlan) retain(c *Compiler) {
	owner := c.pkgs[s.pin.Package]
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, file := range owner.Files {
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				fn, ok := owner.Info.Defs[f.Name].(*types.Func)
				if !ok || fn.Pkg() != owner.Type || fn.Parent() != owner.Type.Scope() {
					externalReject("dependency declaration lost its canonical Go identity")
				}
				decls[fn] = f
			}
		}
	}
	selected := map[*types.Func]bool{}
	var todo []*types.Func
	add := func(fn *types.Func) {
		fn = fn.Origin()
		if decls[fn] == nil {
			externalReject("missing source declaration for selected dependency call")
		}
		if !selected[fn] {
			selected[fn] = true
			todo = append(todo, fn)
		}
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == owner {
			continue
		}
		for _, imported := range p.Type.Imports() {
			if imported.Path() == s.pin.Package && imported != owner.Type {
				externalReject("selected source and caller do not share one canonical Go package")
			}
		}
		for _, f := range p.Files {
			direct := map[*ast.Ident]bool{}
			ast.Inspect(f, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				fun, id := externalCallee(p, call)
				sel, ok := fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				q, ok := ast.Unparen(sel.X).(*ast.Ident)
				if !ok {
					return true
				}
				name, ok := p.Info.Uses[q].(*types.PkgName)
				if !ok || name.Imported().Path() != s.pin.Package {
					return true
				}
				fn, ok := p.Info.Uses[id].(*types.Func)
				if !ok || name.Imported() != owner.Type || fn.Pkg() != owner.Type ||
					fn.Origin() != owner.Type.Scope().Lookup(id.Name) {
					c.bad(call.Pos(), externalSourceFeature, "dependency call has no canonical typed source binding")
				}
				direct[q] = true
				add(fn)
				return true
			})
			ast.Inspect(f, func(node ast.Node) bool {
				id, ok := node.(*ast.Ident)
				if !ok {
					return true
				}
				if name, ok := p.Info.Uses[id].(*types.PkgName); ok && name.Imported().Path() == s.pin.Package && !direct[id] {
					c.bad(id.Pos(), externalSourceFeature, "dependency references require a direct typed call")
				}
				return true
			})
		}
	}
	if len(todo) == 0 {
		externalReject("no direct typed calls into the selected dependency source")
	}
	for i := 0; i < len(todo); i++ {
		f := decls[todo[i]]
		direct := map[*ast.Ident]bool{}
		ast.Inspect(f.Body, func(node ast.Node) bool {
			switch x := node.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt, *ast.TypeAssertExpr:
				c.bad(node.Pos(), externalSourceFeature, "unsupported dependency closure operation")
			case *ast.UnaryExpr:
				if x.Op == token.ARROW {
					c.bad(x.Pos(), externalSourceFeature, "dependency channel receive is not admitted")
				}
			case *ast.CallExpr:
				if owner.Info.Types[ast.Unparen(x.Fun)].IsType() {
					return true
				}
				_, id := externalCallee(owner, x)
				switch fn := owner.Info.Uses[id].(type) {
				case *types.Builtin:
					// Builtins still face their ordinary semantic lowering.
				case *types.Func:
					if fn.Pkg() == owner.Type && decls[fn.Origin()] != nil {
						add(fn)
						direct[id] = true
					} else if fn.Pkg() == nil || (fn.Pkg().Path() != "cmp" && fn.Pkg().Path() != "slices") ||
						fn.Type().(*types.Signature).Recv() != nil || fn.Origin() != fn.Pkg().Scope().Lookup(fn.Name()) {
						c.bad(x.Pos(), externalSourceFeature, "dependency call leaves checked source and stock helpers")
					} else {
						direct[id] = true
					}
				default:
					c.bad(x.Pos(), externalSourceFeature, "dynamic dependency calls are not admitted")
				}
			}
			return true
		})
		ast.Inspect(f.Body, func(node ast.Node) bool {
			id, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			switch value := owner.Info.Uses[id].(type) {
			case *types.Func:
				if !direct[id] {
					c.bad(id.Pos(), externalSourceFeature, "dependency function values are not admitted")
				}
			case *types.Var:
				if _, callable := value.Type().Underlying().(*types.Signature); callable {
					c.bad(id.Pos(), externalSourceFeature, "dependency function values are not admitted")
				}
			}
			return true
		})
	}
	var retained, unavailable []string
	for i, file := range owner.Files {
		view := *file
		view.Decls = nil
		for _, d := range file.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok {
				view.Decls = append(view.Decls, d)
			} else if fn := owner.Info.Defs[f.Name].(*types.Func); selected[fn] {
				view.Decls = append(view.Decls, d)
				retained = append(retained, fn.Name())
			} else {
				unavailable = append(unavailable, fn.Name())
			}
		}
		owner.Files[i] = &view
	}
	sort.Strings(retained)
	sort.Strings(unavailable)
	data, err := json.MarshalIndent(struct {
		Schema      string            `json:"schema"`
		Pin         externalSourcePin `json:"pin"`
		Retained    []string          `json:"retained_declarations"`
		Unavailable []string          `json:"unavailable_declarations"`
	}{"go2rust-external-source/v1", s.pin, retained, unavailable}, "", "  ")
	if err != nil {
		externalReject("cannot encode checked dependency source receipt")
	}
	s.receipt = append(data, '\n')
}
