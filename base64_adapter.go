package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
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

//go:embed licenses/go-1.26.3/LICENSE
var base64License []byte

//go:embed licenses/go-1.26.3/PATENTS
var base64Patents []byte

type base64Site struct {
	decode, url bool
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
	if !ok || p.Info.Selections[receiver] != nil {
		return nil, base64Site{}
	}
	id, ok := ast.Unparen(receiver.X).(*ast.Ident)
	if !ok {
		return nil, base64Site{}
	}
	imp, ok := p.Info.ObjectOf(id).(*types.PkgName)
	if !ok || imp.Imported().Path() != base64Path {
		return nil, base64Site{}
	}
	lib := imp.Imported()
	v, ok := p.Info.ObjectOf(receiver.Sel).(*types.Var)
	if !ok || v.Pkg() != lib || v != lib.Scope().Lookup(v.Name()) || v.Name() != "StdEncoding" && v.Name() != "URLEncoding" {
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
		if types.Identical(arg, param) && goBytes(param) && out.Len() == 1 && types.Identical(out.At(0).Type(), str) {
			return receiver, base64Site{url: v.Name() == "URLEncoding"}
		}
	case "DecodeString":
		if goStr(arg) && types.Identical(param, str) && out.Len() == 2 && goBytes(out.At(0).Type()) && goError(out.At(1).Type()) {
			return receiver, base64Site{decode: true, url: v.Name() == "URLEncoding"}
		}
	}
	return nil, base64Site{}
}

func (c *Compiler) base64Graph() bool { return len(c.base64Calls) != 0 }

func (c *Compiler) collectBase64Calls() {
	if !c.stockBase64 || c.pkgs[base64Path] != nil {
		return
	}
	c.base64Calls = make(map[*ast.CallExpr]base64Site)
	allowed := map[*ast.Ident]bool{}
	var corruptType *types.Named
	for _, k := range c.keys() {
		p := c.pkgs[k]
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
	// a Rust alphabet symbol. Rebinding, aliasing, escapes, function values,
	// alternate alphabets, and streaming cannot change these two receivers.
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
						c.bad(id.Pos(), "unsupported", "stock padded base64 requires unchanged direct StdEncoding or URLEncoding method calls")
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

func (e Emitter) emitBase64Call(n *ast.CallExpr, plan base64Site) string {
	e.c.usesSlice = true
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
	top.WriteString("mod go_base64;\n")
	rt := base64CoreRuntime
	if c.base64Error != nil {
		rt += strings.ReplaceAll(base64DecodeRuntime, "GO_BASE64_ERROR_TAG", fmt.Sprint(c.base64Error.id))
	}
	c.files["src/go_base64.rs"] = []byte(rt)
	c.files["LICENSE-Go"] = base64License
	c.files["PATENTS-Go"] = base64Patents
	var provides []string
	for _, p := range c.base64Calls {
		if !p.decode {
			provides = append(provides, "EncodeToString")
			break
		}
	}
	if c.base64Error != nil {
		provides = append(provides, "DecodeString")
	}
	data, err := json.MarshalIndent(struct {
		Source string   `json:"go_source"`
		SHA    string   `json:"go_source_sha256"`
		Scope  string   `json:"scope"`
		Calls  []string `json:"calls"`
	}{rel, base64SourceSHA, "stock Go 1.26.3 padded StdEncoding/URLEncoding direct calls only", provides}, "", "  ")
	if err != nil {
		fail("base64-profile", err.Error())
	}
	c.files["go2rust-base64-profile.json"] = append(data, '\n')
}
