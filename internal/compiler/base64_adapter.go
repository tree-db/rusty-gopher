package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const base64Path = "encoding/base64"
const base64Feature = "stock padded base64"
const base64SourceSHA = "e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc"

//go:embed runtime/base64_core.rs
var base64CoreRuntime string

//go:embed runtime/base64_decode.rs
var base64DecodeRuntime string

//go:embed runtime/base64_raw_standard.rs
var base64RawStandardRuntime string

type base64Site struct {
	decode, url, rawStandard bool
}

func base64PackageQualifier(p *Package, sel *ast.SelectorExpr) (*ast.Ident, *types.Package) {
	if p.Info.Selections[sel] != nil {
		return nil, nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	imp, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || imp.Imported().Path() != base64Path {
		return nil, nil
	}
	return id, imp.Imported()
}

func base64StdPaddingQualifier(p *Package, sel *ast.SelectorExpr) *ast.Ident {
	id, lib := base64PackageQualifier(p, sel)
	if id == nil {
		return nil
	}
	c, ok := p.Info.Uses[sel.Sel].(*types.Const)
	if !ok || c.Pkg() != lib || c != lib.Scope().Lookup("StdPadding") || !types.Identical(c.Type(), types.Typ[types.Rune]) {
		return nil
	}
	if v, ok := constant.Int64Val(c.Val()); ok && v == '=' {
		return id
	}
	return nil
}

func collectBase64StdPadding(p *Package, f *ast.File, allowed map[*ast.Ident]bool) bool {
	// Exact stock aliases are admitted; direct calls are still required for
	// the mutable Encoding variables. Skip files without a named import.
	for _, spec := range f.Imports {
		imp := p.Info.PkgNameOf(spec)
		if imp == nil || imp.Imported().Path() != base64Path || imp.Name() == "." || imp.Name() == "_" {
			continue
		}
		found := false
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id := base64StdPaddingQualifier(p, sel); id != nil {
					allowed[id] = true
					found = true
				}
			}
			return true
		})
		return found
	}
	return false
}

func fixedBase64Site(p *Package, call *ast.CallExpr) (*ast.SelectorExpr, base64Site) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil, base64Site{}
	}
	s := p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
		return nil, base64Site{}
	}
	receiver, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if !ok {
		return nil, base64Site{}
	}
	_, lib := base64PackageQualifier(p, receiver)
	if lib == nil {
		return nil, base64Site{}
	}
	v, ok := p.Info.Uses[receiver.Sel].(*types.Var)
	if !ok || v.Pkg() != lib || v != lib.Scope().Lookup(v.Name()) {
		return nil, base64Site{}
	}
	raw := v.Name() == "RawStdEncoding"
	if !raw && v.Name() != "StdEncoding" && v.Name() != "URLEncoding" {
		return nil, base64Site{}
	}
	typ := lib.Scope().Lookup("Encoding")
	if typ == nil || !types.Identical(v.Type(), types.NewPointer(typ.Type())) || !types.Identical(s.Recv(), v.Type()) {
		return nil, base64Site{}
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok || fn.Pkg() != lib {
		return nil, base64Site{}
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), v.Type()) || sig.Variadic() || sig.Params().Len() != 1 {
		return nil, base64Site{}
	}
	arg, param, out := p.Info.TypeOf(call.Args[0]), sig.Params().At(0).Type(), sig.Results()
	str := types.Typ[types.String]
	switch fn.Name() {
	case "EncodeToString":
		if !raw && types.Identical(arg, param) && goBytes(param) && out.Len() == 1 && types.Identical(out.At(0).Type(), str) {
			return receiver, base64Site{url: v.Name() == "URLEncoding"}
		}
	case "DecodeString":
		if goStr(arg) && types.Identical(param, str) && out.Len() == 2 && goBytes(out.At(0).Type()) && goError(out.At(1).Type()) {
			return receiver, base64Site{decode: true, url: v.Name() == "URLEncoding", rawStandard: raw}
		}
	}
	return nil, base64Site{}
}

func (c *Compiler) base64Graph() bool { return len(c.base64Calls) != 0 || c.base64StdPadding }

func (c *Compiler) collectBase64Calls() {
	if !c.stockBase64 || c.pkgs[base64Path] != nil {
		return
	}
	c.base64Calls = make(map[*ast.CallExpr]base64Site)
	allowed := map[*ast.Ident]bool{}
	c.base64StdPadding = false
	var corruptType *types.Named
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			if collectBase64StdPadding(p, file, allowed) {
				c.base64StdPadding = true
			}
		}
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Name.Name == "init" {
					continue
				}
				fn := p.Info.Defs[f.Name].(*types.Func)
				sig := fn.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, no := n.(*ast.FuncLit); no {
						return false
					}
					if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
						return false
					}
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					if recv, plan := fixedBase64Site(p, call); recv != nil {
						c.base64Calls[call] = plan
						allowed[ast.Unparen(recv.X).(*ast.Ident)] = true
						if plan.decode {
							pkgID := ast.Unparen(recv.X).(*ast.Ident)
							pkg := p.Info.ObjectOf(pkgID).(*types.PkgName).Imported()
							obj := pkg.Scope().Lookup("CorruptInputError")
							if obj == nil {
								c.bad(recv.Pos(), "unsupported", "missing pinned Base64 corruption type")
							}
							corruptType, _ = obj.Type().(*types.Named)
							if corruptType == nil || !types.Identical(corruptType.Underlying(), types.Typ[types.Int64]) ||
								!types.Implements(corruptType, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
								c.bad(recv.Pos(), "unsupported", "unsupported pinned Base64 corruption type")
							}
						}
					}
					return true
				})
			}
		}
	}
	if !c.base64Graph() {
		return
	}
	// Go exports mutable package variables. Resolve every package use in
	// the selected graph, not merely the direct method calls, before using
	// a Rust alphabet symbol. Disallow rebinding, aliasing, escapes, function
	// values, alternate alphabets and streaming; StdPadding alone is constant.
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					words := strings.Fields(comment.Text)
					if len(words) != 0 && words[0] == "//go:linkname" {
						c.bad(comment.Pos(), "unsupported", "stock padded base64 cannot prove unchanged receivers in a go:linkname graph")
					}
				}
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if imp, ok := p.Info.Uses[id].(*types.PkgName); ok && imp.Imported().Path() == base64Path && !allowed[id] {
						detail := "stock padded base64 requires unchanged direct StdEncoding or URLEncoding method calls"
						// Keep the old typed receiver guard and its diagnostic
						// for existing padded-only programs.
						if c.base64StdPadding || c.usesBase64RawStandard() {
							detail += "; only RawStdEncoding.DecodeString and the StdPadding constant are additionally admitted"
						}
						c.bad(id.Pos(), "unsupported", detail)
					}
				}
				return true
			})
		}
	}
	// Reuse the ordinary comparable error representation, not pointer-
	// identity text: two Go CorruptInputError values at one offset compare
	// equal, as do errors.Is targets. Concrete assertions remain out of scope.
	if corruptType != nil {
		plan := &taggedErrorPlan{
			n:  corruptType,
			id: uint32(len(c.taggedErrorPlans)), name: "encoding/base64.CorruptInputError",
			render: "crate::go_base64::render_error",
		}
		c.taggedErrorPlans = append(c.taggedErrorPlans, plan)
		c.base64Error = plan
	}
}

func (c *Compiler) usesBase64RawStandard() bool {
	for _, site := range c.base64Calls {
		if site.rawStandard {
			return true
		}
	}
	return false
}

func (e Emitter) emitBase64Call(n *ast.CallExpr, plan base64Site) string {
	e.c.usesSlice = true
	if plan.rawStandard {
		return "crate::go_base64::decode_raw_standard(" + e.eval(n.Args[0], types.Typ[types.String]) + ")"
	}
	if plan.decode {
		return fmt.Sprintf("crate::go_base64::decode(%s, %t)", e.eval(n.Args[0], types.Typ[types.String]), plan.url)
	}
	// A fresh conversion cannot escape through this sole read-only input.
	// Preserve the normal checked conversion (including operand effects).
	e.c.noteByteContentsArgument(n.Args[0])
	return fmt.Sprintf("crate::go_base64::encode(%s, %t)", e.eval(n.Args[0], types.NewSlice(types.Typ[types.Byte])), plan.url)
}

func (c *Compiler) emitBase64Runtime(top *strings.Builder) {
	if !c.base64Graph() {
		return
	}
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var profile map[string]string
	if err != nil || json.Unmarshal(raw, &profile) != nil ||
		profile["GOVERSION"] != "go1.26.3" || profile["GOOS"] != "linux" || profile["GOARCH"] != "amd64" ||
		profile["GOAMD64"] != "v1" || profile["GOEXPERIMENT"] != "" || profile["GOFLAGS"] != "" {
		fail("base64-profile", "requires stock Go 1.26.3 Linux/amd64 v1, empty GOEXPERIMENT and GOFLAGS")
	}
	const rel = "encoding/base64/base64.go"
	src, err := os.ReadFile(filepath.Join(profile["GOROOT"], "src", rel))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != base64SourceSHA {
		fail("base64-profile", "toolchain source differs: "+rel)
	}
	rawStandard := c.usesBase64RawStandard()
	if len(c.base64Calls) != 0 {
		top.WriteString("mod go_base64;\n")
		rt := base64CoreRuntime
		if c.base64Error != nil {
			rt += strings.ReplaceAll(base64DecodeRuntime, "GO_BASE64_ERROR_TAG", fmt.Sprint(c.base64Error.id))
		}
		if rawStandard {
			rt += strings.ReplaceAll(base64RawStandardRuntime, "GO_BASE64_ERROR_TAG", fmt.Sprint(c.base64Error.id))
		}
		c.files["src/go_base64.rs"] = []byte(rt)
	}
	c.emitGo1263Licenses()
	encode, decode := false, false
	for _, p := range c.base64Calls {
		encode = encode || !p.decode
		decode = decode || (p.decode && !p.rawStandard)
	}
	scope := "stock Go 1.26.3 padded StdEncoding/URLEncoding direct calls only"
	var provides, constants []string
	if encode {
		provides = append(provides, "EncodeToString")
	}
	if decode {
		provides = append(provides, "DecodeString")
	}
	if rawStandard {
		scope = "stock Go 1.26.3 direct RawStdEncoding.DecodeString and selected padded calls"
		provides = append(provides, "RawStdEncoding.DecodeString")
	}
	if c.base64StdPadding {
		if len(c.base64Calls) == 0 {
			scope = "stock Go 1.26.3 typed immutable StdPadding only"
		} else {
			scope += "; typed immutable StdPadding"
		}
		constants = append(constants, "StdPadding")
	}
	data, err := json.MarshalIndent(struct {
		Source    string   `json:"go_source"`
		SHA       string   `json:"go_source_sha256"`
		Scope     string   `json:"scope"`
		Calls     []string `json:"calls"`
		Constants []string `json:"constants,omitempty"`
	}{rel, base64SourceSHA, scope, provides, constants}, "", "  ")
	if err != nil {
		fail("base64-profile", err.Error())
	}
	c.files["go2rust-base64-profile.json"] = append(data, '\n')
}
