package compiler

// Exact final bridge for the first explicit manual fresh byte / error
// result profile. It consumes existing ordinary native authority from
// the same actual final typed graph; it cannot create an error method
// key, record an import use, or manufacture a provider call site.
import (
	"fmt"
	"go/types"
)

type typedIRManualFreshResultErrorBridge struct {
	program     *IRProgram
	planner     *typedIRInterfacePlanner
	stock       *preparedTypedIRStock
	source      *typedIRManualFreshResultSourceProof
	errorMethod typedIRMethodID // zero exclusively in the nil-only profile
	sites       []*typedIRCheckedExternalFunctionSite
}

type typedIRManualFreshResultExistingNewSite struct {
	Function   IRSymbolID   `json:"function"`
	Instance   IRInstanceID `json:"instance"`
	Symbol     IRSymbolID   `json:"symbol"`
	Block      IRBlockID    `json:"block"`
	Index      int          `json:"index"`
	GoSpan     IRSpan       `json:"go_span"`
	GoFile     string       `json:"go_file"`
	GoSHA256   string       `json:"go_sha256"`
}

type typedIRManualFreshResultErrorBridgeReceipt struct {
	Schema            string                                  `json:"schema"`
	ID                string                                  `json:"id"`
	Family            string                                  `json:"family"`
	ErrorMethod       typedIRMethodID                         `json:"error_method"`
	ExistingNewSites  []typedIRManualFreshResultExistingNewSite `json:"existing_new_sites"`
}

// Unlike q.nativeErrorMethod, this does not call q.methodID or
// p.TypeID. The actual ordinary provider must already have interned
// the canonical checked method in this final graph. No name-only or
// Rust-side identity substitution is permitted.
func typedIRManualExistingErrorMethod(q *typedIRInterfacePlanner) (typedIRMethodID, error) {
	fail := func() (typedIRMethodID, error) {
		return 0, fmt.Errorf("manual fresh result lacks an existing canonical runtime Error method")
	}
	obj := types.Universe.Lookup("error")
	if q == nil || q.program == nil || obj == nil || !typedIRManualCanonicalCheckedError(obj.Type()) {
		return fail()
	}
	set := types.NewMethodSet(obj.Type())
	if set.Len() != 1 {
		return fail()
	}
	sel := set.At(0)
	fn, ok := sel.Obj().(*types.Func)
	sig := typedIRSignatureWithoutReceiver(sel.Type())
	if !ok || fn == nil || sig == nil {
		return fail()
	}
	name := types.Id(fn.Pkg(), fn.Name())
	var key typedIRMethodID
	for index, actual := range q.methods {
		if actual.IDName != name || actual.Signature == nil ||
			!types.Identical(actual.Signature, sig) {
			continue
		}
		if key != 0 || actual.ID == 0 || actual.ID != typedIRMethodID(index+1) ||
			actual.SignatureID == 0 {
			return fail()
		}
		if _, ok := typedIRExternalFunctionSignature(q.program, actual.SignatureID, sig); !ok {
			return fail()
		}
		key = actual.ID
	}
	if key == 0 {
		return fail()
	}
	return key, nil
}

// The first fresh-text profile requires an independently retained
// ordinary call to the same canonical stock errors.New from the
// same original checked source package. New inside the untranslated
// manual body is source authority only, never a synthetic IR call.
// Nil-only source needs no native factory; its generated wrapper must
// accept only the Nil descriptor and explicitly refuse FreshText.
func prepareTypedIRManualFreshResultErrorBridge(q *typedIRInterfacePlanner,
	source *typedIRManualFreshResultSourceProof) (*typedIRManualFreshResultErrorBridge, error) {
	fail := func() (*typedIRManualFreshResultErrorBridge, error) {
		return nil, fmt.Errorf("manual fresh result lacks actual final canonical error source and provider authority")
	}
	if q == nil || q.program == nil || q.inventoryPending || q.stock == nil ||
		!q.stock.matches(q.program, q) || q.familyBindings != q.stock.bindings ||
		source == nil || source.program != q.program || source.declaration == nil ||
		source.pkg == nil || source.pkg.Type == nil || source.origin == nil ||
		source.signature == nil || source.signature.Results().Len() != 2 {
		return fail()
	}
	if err := source.revalidate(); err != nil {
		return nil, err
	}
	p := q.program
	s := q.stock
	pkgID := p.packageIDs[source.pkg.Type]
	if pkgID == 0 || int(pkgID) >= len(p.Packages) ||
		p.SourcePackage(pkgID) != source.pkg ||
		!typedIRManualCanonicalCheckedError(source.signature.Results().At(1).Type()) {
		return fail()
	}
	out := &typedIRManualFreshResultErrorBridge{
		program: p, planner: q, stock: s, source: source,
		sites: []*typedIRCheckedExternalFunctionSite{},
	}
	newOrigin := source.newOrigin
	if newOrigin == nil {
		for _, row := range source.returns {
			if row.errorRole != "nil" || row.newCall != nil {
				return fail()
			}
		}
		return out, nil
	}
	owner, err := q.actualStockPackage("errors")
	if err != nil {
		return nil, err
	}
	if owner == nil || owner.Path() != "errors" || owner.Name() != "errors" || !owner.Complete() ||
		p.packageIDs[owner] != 0 || !p.StockPaths[owner.Path()] ||
		newOrigin.Pkg() != owner || newOrigin.Origin() != newOrigin ||
		newOrigin.Parent() != owner.Scope() || owner.Scope().Lookup("New") != newOrigin ||
		newOrigin.Name() != "New" || !q.standardUses[source.pkg.Type][owner] ||
		!q.ownsStandardImport(source.pkg.Type, owner) {
		return fail()
	}
	meta, ok := s.profile.packages[owner.Path()]
	if !ok || !meta.Standard || !meta.Goroot || meta.ImportPath != owner.Path() ||
		meta.Name != owner.Name() || meta.ForTest != "" || meta.Export == "" {
		return fail()
	}
	sig, _ := newOrigin.Type().(*types.Signature)
	if !irStdSignature(sig, false, []types.Type{types.Typ[types.String]},
		[]types.Type{types.Universe.Lookup("error").Type()}) ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 {
		return fail()
	}
	key, err := typedIRManualExistingErrorMethod(q)
	if err != nil {
		return nil, err
	}
	out.errorMethod = key
	for _, f := range p.Functions {
		if f == nil || len(f.Blocks) == 0 {
			return fail()
		}
		if f.Package != pkgID || f.ManualAdapter != 0 {
			continue
		}
		for _, block := range f.Blocks[1:] {
			for index, op := range block.Instrs {
				if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) ||
					p.Symbols[op.Symbol].Object != newOrigin {
					continue
				}
				site, err := typedIRCheckedDirectDependencyFunctionCall(s.bindings, f, block.ID, index, newOrigin)
				if err != nil {
					return nil, err
				}
				if site == nil || site.source != source.pkg || site.origin != newOrigin ||
					site.program != p || site.bindings != s.bindings || site.caller != f ||
					len(site.instruction.Results) != 1 {
					return fail()
				}
				out.sites = append(out.sites, site)
			}
		}
	}
	if len(out.sites) == 0 {
		return fail()
	}
	return out, nil
}

func (b *typedIRManualFreshResultErrorBridge) revalidate() error {
	if b == nil || b.program == nil || b.planner == nil || b.source == nil || b.stock == nil {
		return fmt.Errorf("missing final manual fresh-result error bridge")
	}
	now, err := prepareTypedIRManualFreshResultErrorBridge(b.planner, b.source)
	if err != nil {
		return err
	}
	if now.program != b.program || now.planner != b.planner || now.stock != b.stock ||
		now.source != b.source || now.errorMethod != b.errorMethod ||
		len(now.sites) != len(b.sites) {
		return fmt.Errorf("different final manual fresh-result error bridge authority")
	}
	for index, site := range b.sites {
		if !site.same(now.sites[index]) {
			return fmt.Errorf("different actual independently retained canonical New site")
		}
	}
	return nil
}

func (b *typedIRManualFreshResultErrorBridge) receipt() (typedIRManualFreshResultErrorBridgeReceipt, error) {
	var out typedIRManualFreshResultErrorBridgeReceipt
	if err := b.revalidate(); err != nil {
		return out, err
	}
	out.Schema = "go2rust-manual-fresh-result-error-bridge/v1"
	out.ID = "go.func/v1:" + b.source.pkg.Type.Path() + "#" + b.source.origin.Name()
	out.Family = "nil_only"
	out.ErrorMethod = b.errorMethod
	out.ExistingNewSites = []typedIRManualFreshResultExistingNewSite{}
	if b.errorMethod == 0 {
		return out, nil
	}
	out.Family = "canonical_fresh_text"
	for _, site := range b.sites {
		span := site.instruction.Span
		if span.File == 0 || int(span.File) >= len(b.program.Files) {
			return typedIRManualFreshResultErrorBridgeReceipt{}, fmt.Errorf("missing actual existing New source span")
		}
		file := b.program.Files[span.File]
		if file.ID != span.File || file.Source == nil || span.Start < 0 ||
			span.End <= span.Start || span.End > len(file.Source) {
			return typedIRManualFreshResultErrorBridgeReceipt{}, fmt.Errorf("different actual existing New source span")
		}
		out.ExistingNewSites = append(out.ExistingNewSites, typedIRManualFreshResultExistingNewSite{
			Function: site.caller.Symbol, Instance: site.instance.ID, Symbol: site.symbol,
			Block: site.block, Index: site.index, GoSpan: span, GoFile: file.Path,
			GoSHA256: typedIRManualDigest(file.Source),
		})
	}
	return out, nil
}
