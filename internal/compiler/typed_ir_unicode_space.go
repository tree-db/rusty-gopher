package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// Unicode has no imports in this profile. Its package variables include
// exported, mutable tables. The pure projection is valid only while the
// checked client graph cannot access them, including through Properties.
type typedIRUnicodeSpaceProvider struct {
	stock         *preparedTypedIRStock
	graph         *typedIRStockDependencyGraph
	fn            *types.Func
	ranges        [][2]uint32
	checkedRanges [][2]uint32
	ops           unicodeRuneOperation
	sites         []typedIRUnicodeSite
}

func unicodeSpaceInventory() typedIRStockInventorySpec {
	spec := typedIRStockInventorySpec{path: "unicode", name: "unicode", sources: map[string]string{}}
	for _, source := range runeUnicodeSources {
		name := strings.TrimPrefix(source.path, "unicode/")
		spec.sources[name] = source.hash
		spec.selected = append(spec.selected, name)
	}
	return spec
}

func prepareTypedIRUnicodeSpace(s *preparedTypedIRStock) (*typedIRUnicodeSpaceProvider, error) {
	p := s.program
	var owner *types.Package
	if !p.StockPaths["unicode"] {
		return nil, nil
	}
	for _, pkg := range p.Packages[1:] {
		for _, dep := range pkg.Source.Type.Imports() {
			if dep.Path() == "unicode" && p.packageIDs[dep] == 0 {
				owner = dep
			}
		}
	}
	if owner == nil {
		return nil, nil
	}
	fn, _ := owner.Scope().Lookup("IsSpace").(*types.Func)
	if fn == nil || fn.Pkg() != owner || fn.Origin() != fn || !owner.Complete() || len(owner.Imports()) != 0 {
		return nil, fmt.Errorf("different actual unicode.IsSpace owner")
	}
	u := &typedIRUnicodeSpaceProvider{stock: s, fn: fn}
	var err error
	u.sites, u.ops, err = u.census(true)
	if err != nil {
		return nil, err
	}
	if u.ops == 0 {
		return nil, nil
	}
	if err := typedIRUnicodeClients(p, owner); err != nil {
		return nil, err
	}
	if s.profile.GoVersion != runeUnicodeGo || s.profile.GoFlags != "" || s.profile.GoExperiment != "" || s.profile.GoAMD64 != "v1" || p.IntBits != 64 {
		return nil, fmt.Errorf("unicode.IsSpace requires the ordinary Go 1.26.3 linux/amd64 v1 profile")
	}
	g, err := prepareTypedIRStockDependencyGraph(s.owner, s.profile, unicodeSpaceInventory())
	if err != nil {
		return nil, err
	}
	node := g.nodes["unicode"]
	if len(g.roots) == 0 || len(g.order) != 1 || len(g.unresolved) != 0 || node == nil || node.owner != owner ||
		len(node.imports) != 0 || len(node.blockers) != 0 {
		return nil, fmt.Errorf("incomplete unicode.IsSpace source and startup evidence")
	}
	// The five pinned files initialize package-owned tables with no init
	// functions, imports, foreign calls or other observable operations.
	for _, site := range node.local {
		if site.kind != "variable" {
			return nil, fmt.Errorf("unsupported Unicode startup operation")
		}
	}
	source, err := typedIRByteLexicalCheckedDependency(g, "unicode")
	if err != nil {
		return nil, err
	}
	u.graph = g
	for _, name := range []string{"IsLetter", "IsNumber", "ToLower"} {
		target, _ := owner.Scope().Lookup(name).(*types.Func)
		if target == nil {
			return nil, fmt.Errorf("missing Unicode declaration: %s", name)
		}
		op := typedIRRuneOp(owner, target)
		if u.ops&op == 0 {
			continue
		}
		_, checked, err := typedIRByteLexicalFunc(source, name, []types.Type{types.Typ[types.Int32]}, []types.Type{typedIRUnicodeResult(op)})
		if err != nil {
			return nil, err
		}
		if !types.Identical(checked.Type(), target.Type()) {
			return nil, fmt.Errorf("different Unicode declaration: %s", name)
		}
	}
	if u.ops&typedIRRuneSpace == 0 {
		return u, nil
	}
	members := map[string]ast.Node{}
	for _, pin := range typedIRByteLexicalKnownPins() {
		if pin.pkg != "unicode" {
			continue
		}
		decl, _, err := typedIRByteLexicalSourceMember(source, pin.name, pin.start)
		if err != nil {
			return nil, err
		}
		if err := typedIRByteLexicalCheckRegion(source, decl, pin); err != nil {
			return nil, err
		}
		members[pin.name] = decl
	}
	d, checked, err := typedIRByteLexicalFunc(source, "IsSpace", []types.Type{types.Typ[types.Int32]}, []types.Type{types.Typ[types.Bool]})
	if err != nil {
		return nil, err
	}
	if members["IsSpace"] != d || !types.Identical(checked.Type(), fn.Type()) ||
		!typedIRByteLexicalUses(source, d.Body, source.checked.Scope().Lookup("isExcludingLatin")) {
		return nil, fmt.Errorf("different checked unicode.IsSpace declaration")
	}
	u.ranges, err = typedIRUnicodeWhitespace(source, d, members["_White_Space"], members["White_Space"])
	if err != nil {
		return nil, err
	}
	u.checkedRanges = slices.Clone(u.ranges)
	return u, nil
}

func (u *typedIRUnicodeSpaceProvider) operation(i IRInstr) unicodeRuneOperation {
	if u.fn == nil {
		return 0
	}
	symbols := u.stock.program.Symbols
	if i.Symbol == 0 || int(i.Symbol) >= len(symbols) {
		return 0
	}
	return typedIRRuneOp(u.fn.Pkg(), symbols[i.Symbol].Object)
}

func (u *typedIRUnicodeSpaceProvider) checkCall(f *IRFunction, i IRInstr) error {
	p := u.stock.program
	fn := p.Symbols[i.Symbol].Object.(*types.Func)
	fail := func() error {
		return irUnsupported(i.Span, "unicode."+fn.Name()+" requires a direct checked rune call")
	}
	if !p.Symbols[i.Symbol].External || i.Op != IRCall || i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone ||
		i.Spread || i.Ellipsis || len(i.Inputs) != 1 || len(i.Results) > 1 || len(i.Places) != 0 || len(i.FieldPath) != 0 ||
		i.Type == 0 || int(i.Type) >= len(p.Types) {
		return fail()
	}
	decl, callable := typedIRStockFunctionSignatures(fn, p.Types[i.Type].Go)
	in, out := types.Typ[types.Int32], typedIRUnicodeResult(u.operation(i))
	if !irStdSignature(decl, false, []types.Type{in}, []types.Type{out}) || !types.Identical(decl, callable) || typedIRParamLen(decl.TypeParams()) != 0 {
		return fail()
	}
	if a, err := irInterfaceValueType(p, f, i.Inputs[0]); err != nil || !types.Identical(a, in) {
		return fail()
	}
	for _, id := range i.Results {
		if r, err := irInterfaceValueType(p, f, id); err != nil || !types.Identical(r, out) {
			return fail()
		}
	}
	return u.stock.checkExternalInstance(i)
}

func (u *typedIRUnicodeSpaceProvider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	op := u.operation(i)
	if op == 0 {
		return "", false, nil
	}
	if u.ops&op == 0 || !u.stock.matches(e.p, e.interfaces) || e.interfaces.stock != u.stock || u.stock.unicodeSpace != u {
		return "", true, fmt.Errorf("different unicode.IsSpace transaction")
	}
	if err := u.checkCall(e.fn, i); err != nil {
		return "", true, err
	}
	var name string
	switch op {
	case typedIRRuneSpace:
		name = "is_space"
	case unicodeRuneIsLetter:
		name = "is_letter"
	case unicodeRuneIsNumber:
		name = "is_number"
	case unicodeRuneToLower:
		name = "to_lower"
	default:
		return "", true, fmt.Errorf("missing Unicode call")
	}
	call := "crate::go_native_unicode_space::" + name + "(" + e.value(i.Inputs[0]) + ");\n"
	if len(i.Results) == 1 {
		call = e.value(i.Results[0]) + " = " + call
	}
	return call, true, nil
}

func (u *typedIRUnicodeSpaceProvider) asset() ([]byte, error) {
	if u == nil || u.stock == nil || u.stock.owner == nil || u.stock.owner.stock != u.stock ||
		u.stock.unicodeSpace != u || u.stock.preparedUnicodeSpace != u || u.graph == nil ||
		u.graph.planner != u.stock.owner || u.graph.program != u.stock.program ||
		u.graph.profile != u.stock.profile || u.fn == nil ||
		typedIRRuneOp(u.graph.owners["unicode"], u.fn) != typedIRRuneSpace ||
		!slices.Equal(u.ranges, u.checkedRanges) {
		return nil, fmt.Errorf("different final unicode.IsSpace owner")
	}
	if err := u.graph.revalidateSource(); err != nil {
		return nil, err
	}
	if err := typedIRUnicodeClients(u.stock.program, u.fn.Pkg()); err != nil {
		return nil, err
	}
	if err := u.validateSites(); err != nil {
		return nil, err
	}
	data, err := typedIRUnicodeRuneData(u.ops)
	if err != nil {
		return nil, err
	}
	if u.ops&typedIRRuneSpace == 0 {
		return []byte(data), nil
	}
	predicate, err := typedIRUnicodeSpacePredicate(u.ranges)
	if err != nil {
		return nil, err
	}
	return []byte(data + predicate), nil
}

func typedIRUnicodeSpacePredicate(ranges [][2]uint32) (string, error) {
	if len(ranges) == 0 {
		return "", fmt.Errorf("missing whitespace ranges")
	}
	var predicates []string
	for _, r := range ranges {
		term := fmt.Sprintf("%d", r[0])
		if r[0] != r[1] {
			term += fmt.Sprintf("..=%d", r[1])
		}
		predicates = append(predicates, term)
	}
	return "// Selected Go unicode.IsSpace ranges, including the Latin-1 switch.\npub(crate) fn is_space(r: i32) -> bool {\n    matches!(r, " + strings.Join(predicates, " | ") + ")\n}\n", nil
}
