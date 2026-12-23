package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/build"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type liveLogicalRawBufioBinding struct {
	file *ast.File
	spec *ast.ImportSpec
	pkg  *types.PkgName
	ctor *ast.CallExpr
	read *ast.CallExpr
}

func (r *liveLogicalInputRuntime) ownsRawBufioBinding(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	return r != nil && p == r.pkg && r.rawBufio != nil && file == r.rawBufio.file &&
		spec == r.rawBufio.spec && checkedInitImport(p, spec) == r.rawBufio.pkg
}

// Let the whole init caller reuse the exact selected Raw option without
// treating a mere bufio import as a certificate or changing the choice.
func (c *Compiler) prepareLogicalRawBufio(p *Package, in *logicalDecoderReaderInputs) *liveLogicalRawBufioBinding {
	if p == nil || p.Info == nil || in == nil || c.pkgs["bufio"] != nil {
		return nil
	}
	info := p.Info
	for _, target := range in.alternates {
		f := logicalDecl(p, target)
		sig, _ := target.Type().(*types.Signature)
		if f == nil || f.Body == nil || len(f.Body.List) != 1 || sig == nil || sig.Params().Len() != 2 ||
			logicalNominal(sig.Params().At(0).Type(), "io", "Reader") == nil {
			continue
		}
		ret, _ := f.Body.List[0].(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 1 {
			continue
		}
		_, rec := logicalAddrRecord(ret.Results[0])
		if rec == nil {
			continue
		}
		for _, v := range rec.Elts {
			kv, _ := v.(*ast.KeyValueExpr)
			if kv == nil {
				continue
			}
			ctor := logicalCall(kv.Value)
			if logicalStockFunc(info, ctor, "bufio", "NewReader") == nil {
				continue
			}
			addr, _ := ast.Unparen(kv.Key).(*ast.Ident)
			slot, _ := logicalID(info, kv.Key, false).(*types.Var)
			if addr == nil || slot == nil || slot.Exported() || !slot.IsField() ||
				!liveFileStockPtr(slot.Type(), "bufio", "Reader") || len(ctor.Args) != 1 ||
				logicalID(info, ctor.Args[0], false) != sig.Params().At(0) {
				return nil
			}
			factory, _ := ast.Unparen(ctor.Fun).(*ast.SelectorExpr)
			pkg, _ := logicalID(info, factory.X, false).(*types.PkgName)
			claim := proveLogicalRawBufioUse(p, addr, slot, ctor, factory, pkg)
			if claim == nil || !c.pinnedLogicalRawBufioInitializer() {
				return nil
			}
			return claim
		}
	}
	return nil
}

func proveLogicalRawBufioUse(p *Package, key *ast.Ident, slot *types.Var, ctor *ast.CallExpr,
	factory *ast.SelectorExpr, pkg *types.PkgName) *liveLogicalRawBufioBinding {
	info := p.Info
	if pkg == nil || pkg.Imported() == nil || pkg.Imported().Path() != "bufio" {
		return nil
	}
	allowedField := map[*ast.Ident]bool{key: true}
	allowedBinding := make(map[*ast.Ident]bool)
	c, _ := ast.Unparen(factory.X).(*ast.Ident)
	allowedBinding[c] = true
	var site *liveLogicalRawBufioBinding
	var use *ast.CallExpr
	var sourceType bool
	for _, file := range p.Files {
		for _, spec := range file.Imports {
			this := checkedInitImport(p, spec)
			if this == nil || this.Imported() == nil || this.Imported().Path() != "bufio" {
				continue
			}
			if this != pkg || site != nil {
				return nil // no other bufio binding inherits this proof
			}
			site = &liveLogicalRawBufioBinding{file: file, spec: spec, pkg: pkg, ctor: ctor}
		}
		for n := range ast.Preorder(file) {
			switch x := n.(type) {
			case *ast.Field:
				if len(x.Names) != 1 || info.Defs[x.Names[0]] != slot {
					continue
				}
				typ := liveLogicalJSONPointerSelector(x.Type)
				if typ == nil || logicalID(info, typ.X, false) != pkg ||
					info.Uses[typ.Sel] != pkg.Imported().Scope().Lookup("Reader") || sourceType {
					return nil
				}
				id, _ := ast.Unparen(typ.X).(*ast.Ident)
				allowedBinding[id], sourceType = true, true
			case *ast.CallExpr:
				head, method := logicalSelector(info, x.Fun, types.MethodVal, nil)
				if head == nil {
					continue
				}
				sel, field := logicalSelector(info, head.X, types.FieldVal, nil)
				if sel == nil || field.Obj() != slot {
					continue
				}
				f, _ := method.Obj().(*types.Func)
				// This is the same type-level predicate used by normal
				// emission. The current Go numeric profile is checked by the
				// caller and no emitter/runtime flags are changed here.
				if f == nil || !exactBufferedReadStringMethod(info, x, f) || use != nil {
					return nil
				}
				allowedField[sel.Sel] = true
				use = x
			}
		}
	}
	if site == nil || use == nil || !sourceType {
		return nil
	}
	for id, value := range info.Uses {
		if (value == slot && !allowedField[id]) || (value == pkg && !allowedBinding[id]) {
			return nil
		}
	}
	site.read = use
	return site
}

func (c *Compiler) pinnedLogicalRawBufioInitializer() bool {
	known := map[string]struct {
		size int64
		hash string
	}{
		"bufio.go": {22499, "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"},
		"scan.go":  {14585, "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"},
	}
	folder := filepath.Join(c.heapGoRoot, "src", "bufio")
	entries, err := os.ReadDir(folder)
	if err != nil {
		return false
	}
	profile := build.Default
	profile.GOOS, profile.GOARCH, profile.CgoEnabled = "linux", "amd64", false
	profile.BuildTags = nil
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if !entry.Type().IsRegular() {
			return false
		}
		use, err := profile.MatchFile(folder, name)
		if err != nil {
			return false
		}
		if !use {
			continue
		}
		pin, ok := known[name]
		if !ok {
			return false
		}
		f, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			return false
		}
		raw, err := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		if err != nil || closeErr != nil || int64(len(raw)) != pin.size ||
			fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.hash {
			return false
		}
		delete(known, name)
	}
	return len(known) == 0
}
