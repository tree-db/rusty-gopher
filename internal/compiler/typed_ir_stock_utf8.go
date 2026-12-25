package compiler

// Two canonical UTF-8 string operations over the ordinary Go byte carrier.
// Startup is a separate checked projection of selected static data. Stock
// function identity is from the actual IR and selected Go importer, never a
// client spelling, position or fixture. Exact qualification pins live in proof.
import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const typedIRUTF8Path = "unicode/utf8"

// A static-data startup is stricter than "no init function": no imports,
// foreign code, directives, exported mutable data, or dynamic initializer
// rows. The accepted private fixed-value aggregates are represented by the
// versioned native API, not by a pretend execution of an init body.
func typedIRStaticScalarAggregate(t types.Type) bool {
	switch x := t.Underlying().(type) {
	case *types.Basic:
		return x.Info()&(types.IsBoolean|types.IsInteger) != 0
	case *types.Array:
		return typedIRStaticScalarAggregate(x.Elem())
	case *types.Struct:
		for i := 0; i < x.NumFields(); i++ {
			if !typedIRStaticScalarAggregate(x.Field(i).Type()) {
				return false
			}
		}
		return true
	}
	return false
}

func typedIRStaticAggregateValue(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	t := info.TypeOf(x)
	if t == nil || !typedIRStaticScalarAggregate(t) {
		return false
	}
	if info.Types[x].Value != nil {
		return true
	}
	lit, ok := x.(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, element := range lit.Elts {
		if entry, keyed := element.(*ast.KeyValueExpr); keyed {
			if info.Types[entry.Key].Value == nil {
				return false
			}
			element = entry.Value
		}
		if !typedIRStaticAggregateValue(info, element) {
			return false
		}
	}
	return true
}

func typedIRCheckStaticStockSource(path, name string, raw []byte) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name+".go", raw, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	if file.Name.Name != name || len(file.Imports) != 0 {
		return fmt.Errorf("static stock startup has an import or changed package identity")
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				return fmt.Errorf("static stock startup has an unmodeled directive")
			}
		}
	}
	declared := 0
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE, token.CONST:
			case token.VAR:
				for _, spec := range d.Specs {
					v, ok := spec.(*ast.ValueSpec)
					if !ok || len(v.Names) != len(v.Values) {
						return fmt.Errorf("static stock startup lacks one value per variable")
					}
					for _, id := range v.Names {
						if id.Name == "_" || id.IsExported() {
							return fmt.Errorf("static stock startup has exported or blank mutable data")
						}
						declared++
					}
				}
			default:
				return fmt.Errorf("static stock startup has an unmodeled declaration")
			}
		case *ast.FuncDecl:
			if d.Body == nil || (d.Recv == nil && d.Name.Name == "init") {
				return fmt.Errorf("static stock startup has an initializer or foreign function")
			}
		default:
			return fmt.Errorf("static stock startup has an unmodeled declaration")
		}
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := &types.Config{GoVersion: "go1.26", Sizes: types.SizesFor("gc", "amd64")}
	if _, err = conf.Check(path, fset, []*ast.File{file}, info); err != nil {
		return fmt.Errorf("selected static stock source failed type check: %w", err)
	}
	if len(info.InitOrder) != declared {
		return fmt.Errorf("selected static stock initializer census differs")
	}
	for _, row := range info.InitOrder {
		if len(row.Lhs) != 1 || row.Rhs == nil || !typedIRStaticAggregateValue(info, row.Rhs) {
			return fmt.Errorf("stock initializer is not a compile-time fixed-value aggregate")
		}
	}
	return nil
}

type typedIRUTF8Provider struct {
	transaction *preparedTypedIRStock
	owner       *types.Package
	digest      [32]byte // Same selected source until publication, not a version allowlist.
	inventory   *typedIRStockInventoryReceipt
}

func typedIRReadUTF8Profile(profile *typedIRStockProfile) ([32]byte, *typedIRStockInventoryReceipt, error) {
	if profile == nil || profile.GoVersion != "go1.26.3" || profile.GoOS != "linux" || profile.GoArch != "amd64" {
		return [32]byte{}, nil, fmt.Errorf("typed unicode/utf8 provider requires Go 1.26.3 linux/amd64")
	}
	metadata, err := typedIRPrivateInitActualStockMetadata(profile, typedIRUTF8Path, "utf8")
	if err != nil {
		return [32]byte{}, nil, err
	}
	if len(metadata.Imports)+len(metadata.ImportMap) != 0 {
		return [32]byte{}, nil, fmt.Errorf("static unicode/utf8 startup has a selected dependency")
	}
	root, err := filepath.EvalSymlinks(profile.GoRoot)
	if err != nil {
		return [32]byte{}, nil, err
	}
	name := filepath.Join(root, "src", "unicode", "utf8", "utf8.go")
	st, err := os.Lstat(name)
	if err != nil || !st.Mode().IsRegular() {
		return [32]byte{}, nil, fmt.Errorf("static unicode/utf8 source is not regular")
	}
	raw, err := os.ReadFile(name)
	if err != nil {
		return [32]byte{}, nil, err
	}
	sum := sha256.Sum256(raw)
	inventory, err := authenticateTypedIRStockInventory(profile, typedIRStockInventorySpec{
		path: typedIRUTF8Path, name: "utf8", selected: []string{"utf8.go"},
		sources: map[string]string{"utf8.go": fmt.Sprintf("%x", sum)},
	})
	if err != nil {
		return [32]byte{}, nil, err
	}
	if err := typedIRCheckStaticStockSource(typedIRUTF8Path, "utf8", raw); err != nil {
		return [32]byte{}, nil, err
	}
	return sum, inventory, nil
}

func (u *typedIRUTF8Provider) operation(f *IRFunction, i IRInstr) (string, error) {
	s := u.transaction
	p := s.program
	obj, _ := p.Symbols[i.Symbol].Object.(*types.Func)
	fail := func() (string, error) {
		return "", irUnsupported(i.Span, "unicode/utf8 provider only supports direct canonical ValidString and RuneCountInString calls")
	}
	if obj == nil || obj.Pkg() != u.owner || !p.Symbols[i.Symbol].External || i.Op != IRCall ||
		i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone || i.Spread || i.Ellipsis ||
		len(i.Inputs) != 1 || len(i.Places) != 0 || len(i.FieldPath) != 0 ||
		len(i.Results) > 1 || i.Type == 0 || int(i.Type) >= len(p.Types) {
		return fail()
	}
	var output types.Type
	var op string
	switch obj.Name() {
	case "ValidString":
		op, output = "valid", types.Typ[types.Bool]
	case "RuneCountInString":
		op, output = "count", types.Typ[types.Int]
	default:
		return fail()
	}
	input := types.Typ[types.String]
	declared, callable := typedIRStockFunctionSignatures(obj, p.Types[i.Type].Go)
	if !irStdSignature(declared, false, []types.Type{input}, []types.Type{output}) ||
		!types.Identical(declared, callable) || typedIRParamLen(declared.TypeParams()) != 0 {
		return fail()
	}
	arg, err := irInterfaceValueType(p, f, i.Inputs[0])
	if err != nil || !types.Identical(arg, input) {
		return fail()
	}
	if len(i.Results) == 1 {
		result, err := irInterfaceValueType(p, f, i.Results[0])
		if err != nil || !types.Identical(result, output) {
			return fail()
		}
	}
	if err = s.checkExternalInstance(i); err != nil {
		return "", err
	}
	return op, nil
}

func (u *typedIRUTF8Provider) matchesSymbol(id IRSymbolID) bool {
	p := u.transaction.program
	return id != 0 && int(id) < len(p.Symbols) && p.Symbols[id].Object != nil &&
		p.Symbols[id].Object.Pkg() == u.owner
}

func prepareTypedIRUTF8Provider(s *preparedTypedIRStock) (*typedIRUTF8Provider, error) {
	p := s.program
	// Export data often mentions an incomplete transitive package in
	// otherwise unrelated stock programs. Probe identity only for a
	// direct local stock import, never claim those transitive references.
	var o *types.Package
	for _, pkg := range p.Packages[1:] {
		source := p.SourcePackage(pkg.ID)
		if source == nil || source.Type == nil {
			return nil, fmt.Errorf("missing checked source package for unicode/utf8 preparation")
		}
		for _, dep := range source.Type.Imports() {
			if dep == nil || dep.Path() != typedIRUTF8Path || !p.StockPaths[typedIRUTF8Path] || p.packageIDs[dep] != 0 {
				continue
			}
			if o != nil && o != dep {
				return nil, fmt.Errorf("conflicting direct checked unicode/utf8 packages")
			}
			o = dep
		}
	}
	if o == nil {
		return nil, nil
	}
	actual, err := s.owner.actualStockPackage(typedIRUTF8Path)
	if err != nil {
		return nil, err
	}
	if actual != o || !o.Complete() || o.Name() != "utf8" || len(o.Imports()) != 0 || p.IntBits != 64 {
		return nil, fmt.Errorf("different actual checked unicode/utf8 owner")
	}
	u := &typedIRUTF8Provider{transaction: s, owner: o}
	active := false
	for _, f := range p.Functions {
		for _, b := range f.Blocks[1:] {
			for _, i := range b.Instrs {
				if !u.matchesSymbol(i.Symbol) {
					continue
				}
				if _, err = u.operation(f, i); err != nil {
					return nil, err
				}
				if err = s.owner.recordStandardUse(f.Package, i.Symbol); err != nil {
					return nil, err
				}
				active = true
			}
		}
	}
	if !active {
		return nil, nil
	}
	u.digest, u.inventory, err = typedIRReadUTF8Profile(s.profile)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (u *typedIRUTF8Provider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if !u.matchesSymbol(i.Symbol) {
		return "", false, nil
	}
	if e.p != u.transaction.program || e.interfaces != u.transaction.owner || e.interfaces.stock != u.transaction {
		return "", true, fmt.Errorf("different prepared unicode/utf8 transaction")
	}
	op, err := u.operation(e.fn, i)
	if err != nil {
		return "", true, err
	}
	code := fmt.Sprintf("crate::go_native_utf8_string::%s(&%s);\n", op, e.value(i.Inputs[0]))
	if len(i.Results) == 1 {
		code = e.value(i.Results[0]) + " = " + code
	}
	return code, true, nil
}

func (u *typedIRUTF8Provider) asset() ([]byte, error) {
	s := u.transaction
	if s.owner.stock != s || s.utf8 != u {
		return nil, fmt.Errorf("different final unicode/utf8 asset owner")
	}
	now, inv, err := typedIRReadUTF8Profile(s.profile)
	if err != nil {
		return nil, err
	}
	if now != u.digest || !u.inventory.same(inv) {
		return nil, fmt.Errorf("selected unicode/utf8 startup source changed")
	}
	return []byte(typedIRUTF8Runtime), nil
}

const typedIRUTF8Runtime = `// unicode/utf8 string operations; private static decode tables represented
// by semantic UTF-8 decoding, not a Go runtime or UTF-8 String value.
pub(crate) fn valid(bytes: &[u8]) -> bool {
    std::str::from_utf8(bytes).is_ok()
}

pub(crate) fn count(bytes: &[u8]) -> i64 {
    let (mut at, mut count) = (0, 0);
    while at < bytes.len() {
        at += crate::go_string_range::raw_rune_width(&bytes[at..]);
        count += 1;
    }
    count
}
`
