package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"runtime"
	"strings"
	"unicode"
)

// IsSpace already has a separately derived whitespace proof. Other operations
// use the same checked SDK and the same pinned data generators as legacy.
const typedIRRuneSpace unicodeRuneOperation = 1 << 15

func typedIRRuneOp(owner *types.Package, obj types.Object) unicodeRuneOperation {
	fn, ok := obj.(*types.Func)
	if !ok || fn == nil || owner == nil || fn.Pkg() != owner || fn.Origin() != fn || owner.Scope().Lookup(fn.Name()) != fn {
		return 0
	}
	switch fn.Name() {
	case "IsSpace":
		return typedIRRuneSpace
	case "IsLetter":
		return unicodeRuneIsLetter
	case "IsNumber":
		return unicodeRuneIsNumber
	case "ToLower":
		return unicodeRuneToLower
	}
	return 0
}

func typedIRUnicodeResult(op unicodeRuneOperation) *types.Basic {
	if op == unicodeRuneToLower {
		return types.Typ[types.Int32]
	}
	return types.Typ[types.Bool]
}

// Inspect definitions and use sites in the entire checked source closure,
// including initializers and dormant tests. Even a read via a table alias
// can expose writable Go data. Only a direct call consumes an admitted name.
func typedIRUnicodeClients(p *IRProgram, owner *types.Package) error {
	bad := func() error {
		return fmt.Errorf("direct Unicode package use is outside case projection: expected isolated direct rune calls")
	}
	for _, pkg := range p.Packages[1:] {
		if pkg.Source == nil || pkg.Source.Type == nil || pkg.Source.Info == nil {
			return bad()
		}
		direct := false
		for _, dep := range pkg.Source.Type.Imports() {
			if dep.Path() != "unicode" {
				continue
			}
			if owner == nil {
				owner = dep
			}
			if owner != dep || !owner.Complete() || owner.Name() != "unicode" || p.packageIDs[owner] != 0 || !p.StockPaths["unicode"] {
				return bad()
			}
			direct = true
		}
		info := pkg.Source.Info
		sites := make(map[*ast.Ident]bool)
		for _, file := range pkg.Source.Files {
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if text := strings.Fields(comment.Text); len(text) > 0 && text[0] == "//go:linkname" {
						return fmt.Errorf("linker alias outside case projection")
					}
				}
			}
			if !direct {
				continue
			}
			for node := range ast.Preorder(file) {
				call, ok := node.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					continue
				}
				var id *ast.Ident
				switch fn := ast.Unparen(call.Fun).(type) {
				case *ast.SelectorExpr:
					id = fn.Sel
				case *ast.Ident:
					id = fn
				}
				if id != nil && typedIRRuneOp(owner, info.Uses[id]) != 0 {
					sites[id] = true
				}
			}
		}
		if !direct {
			continue
		}
		if len(sites) == 0 {
			return bad()
		}
		for id, obj := range info.Uses {
			if obj.Pkg() == owner && !sites[id] {
				return bad()
			}
		}
	}
	return nil
}

type typedIRUnicodeSite struct {
	function *IRFunction
	object   types.Object
	instr    IRInstr
}

func (u *typedIRUnicodeSpaceProvider) census(record bool) ([]typedIRUnicodeSite, unicodeRuneOperation, error) {
	var sites []typedIRUnicodeSite
	var active unicodeRuneOperation
	p := u.stock.program
	for _, f := range p.Functions {
		for _, block := range f.Blocks[1:] {
			for _, i := range block.Instrs {
				op := u.operation(i)
				if op == 0 {
					continue
				}
				if err := u.checkCall(f, i); err != nil {
					return nil, 0, err
				}
				if record {
					if err := u.stock.owner.recordStandardUse(f.Package, i.Symbol); err != nil {
						return nil, 0, err
					}
				}
				sites = append(sites, typedIRUnicodeSite{f, p.Symbols[i.Symbol].Object, typedIRInterfaceInventoryCloneInstruction(i)})
				active |= op
			}
		}
	}
	return sites, active, nil
}

func (u *typedIRUnicodeSpaceProvider) validateSites() error {
	sites, active, err := u.census(false)
	if err != nil {
		return err
	}
	if active == 0 || active != u.ops || len(sites) != len(u.sites) {
		return fmt.Errorf("changed typed Unicode operation census")
	}
	for j, site := range sites {
		before := u.sites[j]
		if site.function != before.function || site.object != before.object || !reflect.DeepEqual(site.instr, before.instr) {
			return fmt.Errorf("changed typed Unicode call")
		}
	}
	return nil
}

func typedIRUnicodeRuneData(ops unicodeRuneOperation) (string, error) {
	ops &^= typedIRRuneSpace
	if ops&^(unicodeRuneIsLetter|unicodeRuneIsNumber|unicodeRuneToLower) != 0 {
		return "", fmt.Errorf("unsupported typed Unicode operation")
	}
	if ops == 0 {
		return "", nil
	}
	if runtime.Version() != runeUnicodeGo || unicode.Version != runeUnicodeVersion {
		return "", fmt.Errorf("different Go compiler Unicode tables")
	}
	var data strings.Builder
	data.WriteString("// Go 1.26.3 Unicode table data. See LICENSE-Go and PATENTS-Go.\n")
	if ops&(unicodeRuneIsLetter|unicodeRuneIsNumber) != 0 {
		data.WriteString(unicodeMembershipRuntime)
	}
	for _, item := range runeUnicodeTables() {
		if ops&item.op == 0 {
			continue
		}
		table, _ := item.data()
		if fmt.Sprintf("%x", sha256.Sum256([]byte(table))) != item.hash {
			return "", fmt.Errorf("changed selected Go table for %s", item.name)
		}
		data.WriteString(table)
		data.WriteString(item.code)
		ops &^= item.op
	}
	if ops != 0 {
		return "", fmt.Errorf("unknown typed Unicode table")
	}
	return data.String(), nil
}
