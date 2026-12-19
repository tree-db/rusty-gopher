package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"sort"
	"strings"
)

const staticEmbedFeature = "closed static embedded assets"

type staticEmbedPlan struct {
	main     *ast.FuncDecl
	mainRust string
	imports  map[*ast.ImportSpec]bool
	decls    map[*ast.GenDecl]bool
	runtime  string
	assets   []staticEmbedAsset
}
type staticEmbedAsset struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int    `json:"bytes"`
}
type embedOwner struct {
	kind  string
	slots map[string]int
	leaf  string
}

func validEmbedPath(s string) bool {
	if s == "" || s == "." || strings.HasPrefix(s, "/") || path.Clean(s) != s {
		return false
	}
	for _, part := range strings.Split(s, "/") {
		if part == "" || part == "." || part == ".." || part[0] == '.' || part[0] == '_' {
			return false
		}
		for _, r := range part {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.') {
				return false
			}
		}
	}
	return true
}
func embedPattern(s string) bool {
	if validEmbedPath(s) {
		return true
	}
	leaf := path.Base(s)
	if !strings.HasPrefix(leaf, "*.") || !validEmbedPath(strings.Replace(s, "*", "x", 1)) {
		return false
	}
	return strings.Count(s, "*") == 1
}

func (c *Compiler) collectStaticEmbedCommand() {
	if !c.stockEmbed || len(c.pkgs) != 1 || c.pkgs["embed"] != nil || !c.workspaceOff || c.heapProfileName != "" {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] || len(p.EmbedFiles) == 0 || len(p.EmbedFiles) > 32 {
			return
		}
		plan := &staticEmbedPlan{imports: map[*ast.ImportSpec]bool{}, decls: map[*ast.GenDecl]bool{}}
		owners := map[*types.Var]*embedOwner{}
		ownerDirs := map[*types.Var][]string{}
		directives := map[*ast.Comment]bool{}
		allPatterns := map[string]bool{}
		for _, f := range p.Files {
			if phys := c.fs.File(f.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return
			}
			for _, im := range f.Imports {
				b := testImportObject(p, im)
				if b == nil || b.Imported().Path() != "embed" || b.Name() == "." {
					return
				}
				plan.imports[im] = true
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.FuncDecl:
					if n.Name.Name != "main" || n.Recv != nil || n.Body == nil || plan.main != nil {
						return
					}
					plan.main = n
				case *ast.GenDecl:
					if n.Tok == token.IMPORT {
						continue
					}
					if n.Tok != token.VAR || n.Doc == nil || len(n.Specs) != 1 {
						return
					}
					vs, ok := n.Specs[0].(*ast.ValueSpec)
					if !ok || len(vs.Names) != 1 || len(vs.Values) != 0 {
						return
					}
					v, ok := p.Info.Defs[vs.Names[0]].(*types.Var)
					if !ok || v.Name() == "_" {
						return
					}
					o := &embedOwner{}
					switch t := types.Unalias(v.Type()); {
					case types.Identical(t, types.Typ[types.String]):
						o.kind = "string"
					case goBytes(t):
						o.kind = "bytes"
					case exactEmbedFS(t):
						o.kind = "fs"
					default:
						return
					}
					for _, x := range n.Doc.List {
						if !strings.HasPrefix(x.Text, "//go:embed ") {
							continue
						}
						fields := strings.Fields(strings.TrimPrefix(x.Text, "//go:embed "))
						if len(fields) == 0 {
							return
						}
						for _, pat := range fields {
							if !embedPattern(pat) {
								return
							}
							ownerDirs[v] = append(ownerDirs[v], pat)
							allPatterns[pat] = true
						}
						directives[x] = true
					}
					if len(ownerDirs[v]) == 0 {
						return
					}
					owners[v], plan.decls[n] = o, true
				default:
					return
				}
			}
			for _, comments := range f.Comments {
				for _, x := range comments.List {
					if strings.HasPrefix(x.Text, "//go:") && !directives[x] {
						return
					}
				}
			}
		}
		if plan.main == nil || len(plan.imports) == 0 || len(allPatterns) != len(p.EmbedPatterns) {
			return
		}
		for _, pat := range p.EmbedPatterns {
			if !allPatterns[pat] {
				return
			}
		}
		files := append([]string{}, p.EmbedFiles...)
		sort.Strings(files)
		indices := map[string]int{}
		for i, f := range files {
			if !validEmbedPath(f) || i > 0 && files[i-1] == f {
				return
			}
			indices[f] = i
		}
		matched := map[string][]string{}
		for pat := range allPatterns {
			for _, f := range files {
				accepts, err := path.Match(pat, f)
				if err != nil {
					return
				}
				if accepts {
					matched[pat] = append(matched[pat], f)
				}
			}
			if len(matched[pat]) == 0 {
				return
			}
		}
		for v, o := range owners {
			o.slots = map[string]int{}
			for _, pat := range ownerDirs[v] {
				for _, name := range matched[pat] {
					o.slots[name] = indices[name]
				}
			}
			if o.kind != "fs" {
				if len(o.slots) != 1 {
					return
				}
				for name := range o.slots {
					o.leaf = name
				}
			}
		}
		rust, ok := embedMainRust(p, plan.main, owners, indices)
		if !ok {
			return
		}
		if !c.literalNumericProfile() {
			c.bad(plan.main.Pos(), "unsupported", staticEmbedFeature+" requires pinned Go1.26.3 Linux amd64-v1")
		}
		data, checked, err := nativeEmbedAssets(p.Dir, files, allPatterns)
		if err != nil {
			c.bad(plan.main.Pos(), "unsupported", staticEmbedFeature+": "+err.Error())
		}
		for pat, want := range matched {
			got := checked[pat]
			sort.Strings(got)
			if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
				c.bad(plan.main.Pos(), "unsupported", staticEmbedFeature+": mismatched rooted asset selection")
			}
		}
		var rt strings.Builder
		rt.WriteString("pub(crate) fn raw_print(x: &[u8]) { use std::io::Write as _; let _ = std::io::stderr().lock().write_all(x); }\n")
		for i, f := range files {
			raw := data[f]
			fmt.Fprintf(&rt, "pub(crate) static ASSET_%d: &[u8] = %s;\n", i, rustByteLiteral(string(raw)))
			plan.assets = append(plan.assets, staticEmbedAsset{f, fmt.Sprintf("%x", sha256.Sum256(raw)), len(raw)})
		}
		plan.mainRust, plan.runtime = rust, rt.String()
		c.staticEmbed = plan
	}
}
func exactEmbedFS(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "embed" &&
		n.Obj().Pkg().Scope().Lookup("FS") == n.Obj()
}
func embedVar(p *Package, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v
}
func embedConstant(p *Package, x ast.Expr) (string, bool) {
	v := p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}
func embedMainRust(p *Package, f *ast.FuncDecl, owners map[*types.Var]*embedOwner, indices map[string]int) (string, bool) {
	read := map[*types.Var]int{}
	var b strings.Builder
	b.WriteString("pub fn g_main() {\n")
	asset := func(i int) string { return fmt.Sprintf("crate::go_static_embed::ASSET_%d", i) }
	for _, stmt := range f.Body.List {
		switch n := stmt.(type) {
		case *ast.EmptyStmt:
			continue
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE || len(n.Lhs) != 2 || len(n.Rhs) != 1 {
				return "", false
			}
			id, _ := n.Lhs[0].(*ast.Ident)
			blank, _ := n.Lhs[1].(*ast.Ident)
			call, ok := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
			if id == nil || id.Name == "_" || blank == nil || blank.Name != "_" || !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
				return "", false
			}
			v, ok := p.Info.Defs[id].(*types.Var)
			sel, selected := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok || !goBytes(v.Type()) || !selected {
				return "", false
			}
			m := p.Info.Selections[sel]
			o := owners[embedVar(p, sel.X)]
			if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || !exactEmbedFS(m.Recv()) ||
				m.Obj().Name() != "ReadFile" || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "embed" || o == nil || o.kind != "fs" {
				return "", false
			}
			file, ok := embedConstant(p, call.Args[0])
			i, found := o.slots[file]
			if !ok || !found {
				return "", false
			} // Preserve unknown/read error through ordinary refusal.
			read[v] = i
			fmt.Fprintf(&b, "let _g_embed_%d = %s;\n", v.Pos(), asset(i))
		case *ast.ExprStmt:
			call, ok := ast.Unparen(n.X).(*ast.CallExpr)
			if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
				return "", false
			}
			fun, _ := ast.Unparen(call.Fun).(*ast.Ident)
			if fun == nil || p.Info.Uses[fun] != types.Universe.Lookup("print") {
				return "", false
			}
			x := ast.Unparen(call.Args[0])
			render := ""
			if s, ok := embedConstant(p, x); ok {
				render = rustByteLiteral(s)
			} else if o := owners[embedVar(p, x)]; o != nil && o.kind == "string" {
				render = asset(indices[o.leaf])
			} else if cast, ok := x.(*ast.CallExpr); ok && len(cast.Args) == 1 && !cast.Ellipsis.IsValid() &&
				p.Info.Types[cast.Fun].IsType() && types.Identical(p.Info.TypeOf(cast), types.Typ[types.String]) {
				v := embedVar(p, cast.Args[0])
				if o := owners[v]; o != nil && o.kind == "bytes" {
					render = asset(indices[o.leaf])
				} else if _, ok := read[v]; ok {
					render = fmt.Sprintf("_g_embed_%d", v.Pos())
				}
			}
			if render == "" {
				return "", false
			}
			fmt.Fprintf(&b, "crate::go_static_embed::raw_print(%s);\n", render)
		default:
			return "", false
		}
	}
	b.WriteString("}\n")
	return b.String(), true
}
func (c *Compiler) emitStaticEmbed(top *strings.Builder) {
	p := c.staticEmbed
	if p == nil {
		return
	}
	top.WriteString("mod go_static_embed;\n")
	c.files["src/go_static_embed.rs"] = []byte(p.runtime)
	out, err := json.MarshalIndent(p.assets, "", "  ")
	if err != nil {
		fail("embed-manifest", err.Error())
	}
	c.files["go2rust-static-embed-assets.json"] = append(out, '\n')
}
