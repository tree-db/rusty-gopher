package compiler

// Report-only observation of the already lowered real ordinary archive graph
// at the inherited process-stream inventory refusal. No provider, graph growth,
// type interning, independent lowering, runtime asset or emission may occur.
import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
)

const typedIRDiagnosticPreInventoryProcessGate = "ordinary inherited stream requires the actual ordinary command graph"

type typedIRDiagnosticPreInventoryProcessReport struct {
	Schema                 string                                   `json:"schema"`
	Stage                  string                                   `json:"stage"`
	Complete               bool                                     `json:"complete"` // complete bounded INITIAL graph observation only
	Failure                string                                   `json:"failure,omitempty"`
	DynamicFixedPoint      bool                                     `json:"dynamic_fixed_point"`
	StockPrepared          bool                                     `json:"stock_prepared"`
	StartupActionsPrepared bool                                     `json:"startup_actions_prepared"`
	EmissionAuthority      bool                                     `json:"emission_authority"`
	Entry                  IRSymbolID                               `json:"entry"`
	ArchiveSource          bool                                     `json:"archive_source"`
	InitPackages           []IRPackageID                            `json:"initialization_package_order,omitempty"` // not actual runtime actions
	StockPaths             []string                                 `json:"selected_stock_paths,omitempty"`
	Files                  []typedIRPreInventoryFile                `json:"files,omitempty"`
	Packages               []typedIRPreInventoryPackage             `json:"packages,omitempty"`
	Types                  []typedIRPreInventoryType                `json:"types,omitempty"`
	Symbols                []typedIRPreInventorySymbol              `json:"symbols,omitempty"`
	SourceContacts         []typedIRPreInventorySourceContact       `json:"canonical_process_source_contacts,omitempty"`
	PhysicalContacts       []typedIRPreInventoryPhysicalContact     `json:"physical_process_contacts,omitempty"`
	Instances              []typedIRPreInventoryInstance            `json:"instances,omitempty"`
	Closures               []typedIRPreInventoryClosure             `json:"closures,omitempty"`
	References             []typedIRPreInventoryReference           `json:"checked_callable_references,omitempty"`
	Frames                 []typedIRPreInventoryFrame               `json:"frames,omitempty"`
	CarrierGeometry        *typedIRDiagnosticInheritedCarrierReport `json:"inherited_carrier_geometry,omitempty"`
}
type typedIRPreInventoryFile struct {
	ID      IRFileID
	Package IRPackageID
	Logical string
	Bytes   int
	SHA256  string
}
type typedIRPreInventoryPackage struct {
	ID           IRPackageID
	Path, Name   string
	Files        []IRFileID
	Globals      []IRSymbolID
	InitFuncs    []IRSymbolID
	InitFunction IRSymbolID
	Imports      []string
}
type typedIRPreInventoryObject struct {
	Package, Name, Kind, Type string
	Span                      IRSpan
}
type typedIRPreInventoryField struct {
	Ordinal  int
	Name     string
	Type     IRTypeID
	Embedded bool
	Tag      string
	Object   typedIRPreInventoryObject
}
type typedIRPreInventoryType struct {
	ID                                          IRTypeID
	Kind                                        IRTypeKind
	GoType                                      string // display only; IDs and exact captured relationships below
	Basic                                       int
	Underlying, Elem, Key                       IRTypeID
	Len                                         int64
	Fields                                      []typedIRPreInventoryField
	Params, Results                             []IRTypeID
	Receiver, RangeSource, RangeKey, RangeValue IRTypeID
	Variadic                                    bool
}
type typedIRPreInventorySymbol struct {
	ID               IRSymbolID
	Name             string
	Type             IRTypeID
	Package          IRPackageID
	Kind             IRSymbolKind
	Span             IRSpan
	Global, External bool
	Object           typedIRPreInventoryObject
}
type typedIRPreInventorySourceContact struct {
	File                               IRFileID
	Selector, Identifier, LexicalOwner IRSpan
	Object                             typedIRPreInventoryObject
	Qualifier                          string
	QualifierSpan                      IRSpan
	// The physical checked-source receipt authenticates exact lexical owner;
	// it does not prove reachability, load, store, field or operation authority.
}
type typedIRPreInventoryPhysicalContact struct {
	Frame       IRSymbolID
	Block       IRBlockID
	Instruction int
	Operand     int // -1 for an instruction symbol; otherwise actual Place operand ordinal
	Place       IRPlaceID
	Symbol      IRSymbolID
	Object      typedIRPreInventoryObject
	Span        IRSpan
}
type typedIRPreInventoryInstance struct {
	ID                  IRInstanceID
	BoundSymbol         IRSymbolID
	Package             string
	External, InitOwner bool
	Origin              typedIRPreInventoryObject
	Declaration         IRSpan
	Signature           string
	TypeArguments       []string
}
type typedIRPreInventoryCapture struct {
	Object             typedIRPreInventoryObject
	Type               string
	Owner, Declaration IRSpan
	Iteration          typedIRCaptureIteration
	SharedCell         bool
}
type typedIRPreInventoryClosure struct {
	ID, Parent                   IRClosureID
	Instance                     IRInstanceID
	BoundSymbol                  IRSymbolID
	Package                      string
	Literal, Range, LexicalOwner IRSpan
	Signature                    string
	Captures                     []typedIRPreInventoryCapture
}
type typedIRPreInventoryReference struct {
	Owner                          IRInstanceID
	Expr                           IRSpan
	ExprKind                       string
	Kind                           typedIRCallableKind
	Instance                       IRInstanceID
	Closure                        IRClosureID
	Origin                         typedIRPreInventoryObject
	Signature                      string
	ReceiverMode                   typedIRReceiverMode
	ReceiverBase                   IRSpan
	ReceiverType, DeclaredReceiver string
	SelectionIndex, ReceiverPath   []int
	Indirect, DynamicInterface     bool
}
type typedIRPreInventoryInstruction struct {
	// The exact common instruction fields are retained, including composite
	// keys and select communication operands. Constant is replaced by its
	// immutable exact type/kind/spelling, not JSON of a Go implementation.
	IRInstr
	ConstantKind  string `json:"constant_kind,omitempty"`
	ConstantExact string `json:"constant_exact,omitempty"`
}
type typedIRPreInventoryBlock struct {
	ID           IRBlockID
	Instructions []typedIRPreInventoryInstruction
	Term         IRTerminator
}
type typedIRPreInventoryFrame struct {
	Identity                                         typedIRDiagnosticInstance
	File                                             IRFileID
	Package                                          IRPackageID
	Signature                                        IRTypeID
	Entry                                            IRBlockID
	Receiver                                         IRSymbolID
	Params, Results, Locals, Captures, CapturedCells []IRSymbolID
	InitOwner                                        bool
	RangeDeferOwner                                  IRSymbolID
	Values                                           []IRValue
	Places                                           []IRPlace
	Blocks                                           []typedIRPreInventoryBlock
}

func captureTypedIRDiagnosticPreInventoryProcess(p *IRProgram, b *typedIRInstanceBindings) (out *typedIRDiagnosticPreInventoryProcessReport) {
	empty := func() *typedIRDiagnosticPreInventoryProcessReport {
		return &typedIRDiagnosticPreInventoryProcessReport{Schema: "go2rust-typed-ir-preinventory-process/v1", Stage: "lowered_pre_inventory"}
	}
	fail := func(why string) *typedIRDiagnosticPreInventoryProcessReport { r := empty(); r.Failure = why; return r }
	// This observer cannot change the ordinary refusal even if observation
	// itself fails. Incomplete/budget failures do not expose partial rows.
	defer func() {
		if x := recover(); x != nil {
			out = fail("initial graph observation interrupted")
			if why, ok := x.(string); ok && len(why) < 256 {
				out.Failure += ": " + why
			}
		}
	}()
	if p == nil || b == nil || b.Program != p || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) || p.archiveSource == nil ||
		!typedIRProcessExitOrdinary(p) || p.pureSDKDiagnostic != nil || p.ownedV7 != nil || p.exampleSourceProofMode || !typedIRProcessStreamDemand(p) {
		return fail("missing actual lowered ordinary archive process observation")
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return fail(err.Error())
	}
	g := b.Graph
	if len(p.Files) == 0 || len(p.Packages) == 0 || len(p.Types) == 0 || len(p.Symbols) == 0 || len(p.Files) > 1024 || len(p.Packages) > 512 || len(p.Types) > 32768 || len(p.Symbols) > 65536 ||
		len(p.Functions) > 4096 || len(g.instances) > 8192 || len(g.closures) > 4096 || len(p.StockPaths) > 2048 {
		return fail("initial graph table extent exceeds bound")
	}
	// Charge variable-sized rows before cloning, including all operands,
	// source text displays and checked reference rows. JSON has a separate
	// final size fence; source bytes are only hashed, never included.
	budget := 2 << 20
	charge := func(n int) {
		if n < 0 || n > budget {
			panic("initial graph row extent exceeded")
		}
		budget -= n
	}
	show := func(t types.Type) string {
		if !typedIRProcessTypePresent(t) {
			return ""
		}
		s := typedIRDiagnosticTypeDisplay(t)
		charge(len(s))
		return s
	}
	span := func(s IRSpan) IRSpan {
		if s.File != 0 && (int(s.File) >= len(p.Files) || p.Files[s.File].ID != s.File || s.Start < 0 || s.End < s.Start || s.End > len(p.Files[s.File].Source)) {
			panic("invalid actual physical source span")
		}
		return s
	}
	node := func(n ast.Node) IRSpan {
		if n == nil || reflect.ValueOf(n).Kind() == reflect.Ptr && reflect.ValueOf(n).IsNil() {
			return IRSpan{}
		}
		return span(p.SpanNode(n))
	}
	object := func(o types.Object) typedIRPreInventoryObject {
		if !typedIRProcessObjectPresent(o) {
			return typedIRPreInventoryObject{}
		}
		r := typedIRPreInventoryObject{Name: o.Name(), Kind: fmt.Sprintf("%T", o), Type: show(o.Type()), Span: span(p.objectSpan(o))}
		if o.Pkg() != nil {
			r.Package = o.Pkg().Path()
		}
		charge(len(r.Name) + len(r.Kind) + len(r.Package) + 1)
		return r
	}
	canonicalProcess := func(id IRSymbolID) bool {
		if id == 0 || int(id) >= len(p.Symbols) {
			return false
		}
		s := p.Symbols[id]
		o := s.Object
		if !s.External || !typedIRProcessObjectPresent(o) || o.Pkg() == nil || o.Pkg().Scope().Lookup(o.Name()) != o {
			return false
		}
		pkg, name := o.Pkg().Path(), o.Name()
		return pkg == "os" && (name == "Stdin" || name == "Stdout" || name == "Stderr" || name == "Args" || name == "Exit") || pkg == "fmt" && name == "Fprintf"
	}
	typeID := func(id IRTypeID) {
		if id != 0 && (int(id) >= len(p.Types) || p.Types[id].ID != id) {
			panic("invalid actual physical type identity")
		}
	}
	symbolID := func(id IRSymbolID) {
		if id != 0 && (int(id) >= len(p.Symbols) || p.Symbols[id].ID != id) {
			panic("invalid actual physical symbol identity")
		}
	}
	symbols := func(ids []IRSymbolID) []IRSymbolID {
		charge(len(ids))
		for _, id := range ids {
			symbolID(id)
		}
		return append([]IRSymbolID(nil), ids...)
	}
	typesCopy := func(ids []IRTypeID) []IRTypeID {
		charge(len(ids))
		for _, id := range ids {
			typeID(id)
		}
		return append([]IRTypeID(nil), ids...)
	}
	out = empty()
	out.Entry = p.Entry
	out.ArchiveSource = true
	out.InitPackages = append([]IRPackageID(nil), p.InitPackages...)
	for _, id := range out.InitPackages {
		if id == 0 || int(id) >= len(p.Packages) || p.Packages[id].ID != id {
			return fail("different actual initializer package identity")
		}
	}
	for k, v := range p.StockPaths {
		if v {
			charge(len(k) + 1)
			out.StockPaths = append(out.StockPaths, k)
		}
	}
	sort.Strings(out.StockPaths)
	sourceBytes := 0
	for i, f := range p.Files[1:] {
		if f.ID != IRFileID(i+1) || f.Package == 0 || int(f.Package) >= len(p.Packages) || f.AST == nil || p.fileIDs[f.AST] != f.ID || f.Path == "" || f.Source == nil {
			return fail("different actual checked process source file")
		}
		if len(f.Source) > 4<<20 || sourceBytes > (64<<20)-len(f.Source) {
			return fail("selected source observation extent exceeds bound")
		}
		sourceBytes += len(f.Source)
		charge(len(f.Path) + 1)
		out.Files = append(out.Files, typedIRPreInventoryFile{ID: f.ID, Package: f.Package, Logical: f.Path, Bytes: len(f.Source), SHA256: fmt.Sprintf("%x", sha256.Sum256(f.Source))})
	}
	for i, row := range p.Packages[1:] {
		source := row.Source
		if row.ID != IRPackageID(i+1) || source == nil || source.Type == nil || source.Info == nil || p.packageIDs[source.Type] != row.ID || source.Type.Path() != row.Path {
			return fail("different actual checked process package")
		}
		r := typedIRPreInventoryPackage{ID: row.ID, Path: row.Path, Name: row.Name, Files: append([]IRFileID(nil), row.Files...), Globals: symbols(row.Globals), InitFuncs: symbols(row.InitFuncs), InitFunction: row.InitFunction}
		symbolID(r.InitFunction)
		charge(len(r.Path) + len(r.Name) + len(r.Files) + 1)
		for _, id := range r.Files {
			if id == 0 || int(id) >= len(p.Files) || p.Files[id].Package != row.ID {
				return fail("different actual package file identity")
			}
		}
		for _, dep := range source.Type.Imports() {
			if dep == nil {
				return fail("missing checked import identity")
			}
			name := dep.Path()
			charge(len(name) + 1)
			r.Imports = append(r.Imports, name)
		}
		out.Packages = append(out.Packages, r)
		if receipt := source.typedIRProcessOriginal; receipt != nil {
			if err := receipt.validate(source); err != nil {
				return fail(err.Error())
			}
			parents := map[*ast.File]map[ast.Node]ast.Node{}
			for id, contact := range receipt.occurrences {
				if contact.object == nil || contact.object.Pkg() == nil {
					continue
				}
				pkg, name := contact.object.Pkg().Path(), contact.object.Name()
				if !((pkg == "os" && (name == "Stdin" || name == "Stdout" || name == "Stderr" || name == "Args" || name == "Exit")) || (pkg == "fmt" && name == "Fprintf")) {
					continue
				}
				if contact.object.Pkg().Scope().Lookup(name) != contact.object || !receipt.owns(contact.file, id, contact.object, contact.selector, contact.qualifierObject) {
					return fail("different actual canonical checked process source contact")
				}
				fid := p.fileIDs[contact.file]
				if fid == 0 || int(fid) >= len(p.Files) || p.Files[fid].Package != row.ID {
					return fail("different source contact file")
				}
				parent := parents[contact.file]
				if parent == nil {
					parent = parentNodes(contact.file)
					parents[contact.file] = parent
				}
				x := typedIRPreInventorySourceContact{File: fid, Identifier: node(id), LexicalOwner: node(typedIRNearestOwner(parent, id)), Object: object(contact.object)}
				if contact.selector != nil {
					x.Selector = node(contact.selector)
				}
				if contact.qualifier != nil {
					x.Qualifier = contact.qualifier.Name
					x.QualifierSpan = node(contact.qualifier)
				}
				charge(len(x.Qualifier) + 1)
				out.SourceContacts = append(out.SourceContacts, x)
			}
		}
	}
	sort.Slice(out.SourceContacts, func(i, j int) bool {
		a, c := out.SourceContacts[i], out.SourceContacts[j]
		if a.File != c.File {
			return a.File < c.File
		}
		return a.Identifier.Start < c.Identifier.Start
	})
	for i, t := range p.Types[1:] {
		if t.ID != IRTypeID(i+1) {
			return fail("different physical type table")
		}
		if t.Go == nil && t.Kind != IRTypeRangeState {
			return fail("unowned physical type")
		}
		r := typedIRPreInventoryType{ID: t.ID, Kind: t.Kind, GoType: show(t.Go), Basic: int(t.Basic), Underlying: t.Underlying, Elem: t.Elem, Key: t.Key, Len: t.Len, Params: typesCopy(t.Params), Results: typesCopy(t.Results), Receiver: t.Receiver, RangeSource: t.RangeSource, RangeKey: t.RangeKey, RangeValue: t.RangeValue, Variadic: t.Variadic}
		for _, id := range []IRTypeID{t.Underlying, t.Elem, t.Key, t.Receiver, t.RangeSource, t.RangeKey, t.RangeValue} {
			typeID(id)
		}
		for j, f := range t.Fields {
			typeID(f.Type)
			charge(len(f.Name) + len(f.Tag) + 1)
			r.Fields = append(r.Fields, typedIRPreInventoryField{Ordinal: j, Name: f.Name, Type: f.Type, Embedded: f.Embedded, Tag: f.Tag, Object: object(f.Go)})
		}
		out.Types = append(out.Types, r)
	}
	for i, s := range p.Symbols[1:] {
		if s.ID != IRSymbolID(i+1) || int(s.Package) >= len(p.Packages) {
			return fail("different physical symbol table")
		}
		typeID(s.Type)
		charge(len(s.Name) + 1)
		out.Symbols = append(out.Symbols, typedIRPreInventorySymbol{ID: s.ID, Name: s.Name, Type: s.Type, Package: s.Package, Kind: s.Kind, Span: span(s.Span), Global: s.Global, External: s.External, Object: object(s.Object)})
	}
	for i, x := range g.instances {
		if x == nil || x.ID != IRInstanceID(i+1) || g.Instance(x.ID) != x {
			return fail("different actual callable instance table")
		}
		r := typedIRPreInventoryInstance{ID: x.ID, BoundSymbol: b.functions[x.ID], External: x.External, InitOwner: x.InitOwner, Origin: object(x.Origin), Signature: show(x.Signature)}
		if x.Package != nil && x.Package.Type != nil {
			r.Package = x.Package.Type.Path()
		} else if x.Origin != nil && x.Origin.Pkg() != nil {
			r.Package = x.Origin.Pkg().Path()
		}
		if x.Decl != nil {
			r.Declaration = node(x.Decl)
		}
		for _, a := range x.Args {
			r.TypeArguments = append(r.TypeArguments, show(a))
		}
		symbolID(r.BoundSymbol)
		charge(len(r.Package) + 1)
		out.Instances = append(out.Instances, r)
	}
	for i, x := range g.closures {
		if x == nil || x.ID != IRClosureID(i+1) || g.Closure(x.ID) != x || g.Instance(x.Instance) == nil || x.Package == nil || x.Package.Type == nil {
			return fail("different actual closure table")
		}
		r := typedIRPreInventoryClosure{ID: x.ID, Parent: x.Parent, Instance: x.Instance, BoundSymbol: b.closures[x.ID], Package: x.Package.Type.Path(), Signature: show(x.Signature)}
		if x.Literal != nil {
			r.Literal = node(x.Literal)
		}
		if x.Range != nil {
			r.Range = node(x.Range)
		}
		if x.LexicalOwner != nil {
			r.LexicalOwner = node(x.LexicalOwner)
		}
		symbolID(r.BoundSymbol)
		charge(len(r.Package) + 1)
		for _, c := range x.Captures {
			r.Captures = append(r.Captures, typedIRPreInventoryCapture{Object: object(c.Var), Type: show(c.Type), Owner: node(c.Owner), Declaration: node(c.Declaration), Iteration: c.Iteration, SharedCell: c.SharedCell})
		}
		out.Closures = append(out.Closures, r)
	}
	for owner, refs := range g.refs {
		if g.Instance(owner) == nil {
			return fail("different actual checked callable reference owner")
		}
		for expr, ref := range refs {
			r := typedIRPreInventoryReference{Owner: owner, Expr: node(expr), ExprKind: fmt.Sprintf("%T", expr), Kind: ref.Kind, Instance: ref.Instance, Closure: ref.Closure, Origin: object(ref.Origin), Signature: show(ref.Signature), ReceiverMode: ref.ReceiverMode, ReceiverBase: node(ref.ReceiverBase), ReceiverType: show(ref.ReceiverType), DeclaredReceiver: show(ref.DeclaredReceiver), ReceiverPath: append([]int(nil), ref.ReceiverPath...), Indirect: ref.Indirect, DynamicInterface: ref.DynamicInterface}
			if ref.Selection != nil {
				r.SelectionIndex = append([]int(nil), ref.Selection.Index()...)
			}
			charge(len(r.ExprKind) + len(r.ReceiverPath) + len(r.SelectionIndex) + 1)
			out.References = append(out.References, r)
		}
	}
	// Actual reference-map keys are AST object identities. Serialization
	// must not depend on map iteration. A duplicate physical key is a
	// refusal instead of inventing a stable order from pointer addresses.
	sort.Slice(out.References, func(i, j int) bool {
		a, c := out.References[i], out.References[j]
		if a.Owner != c.Owner {
			return a.Owner < c.Owner
		}
		if a.Expr.File != c.Expr.File {
			return a.Expr.File < c.Expr.File
		}
		if a.Expr.Start != c.Expr.Start {
			return a.Expr.Start < c.Expr.Start
		}
		if a.Expr.End != c.Expr.End {
			return a.Expr.End < c.Expr.End
		}
		return a.ExprKind < c.ExprKind
	})
	for i, r := range out.References {
		if r.Expr.File == 0 || i > 0 && r.Owner == out.References[i-1].Owner && r.Expr == out.References[i-1].Expr && r.ExprKind == out.References[i-1].ExprKind {
			return fail("unproved distinct physical checked callable reference")
		}
	}
	for _, f := range p.Functions {
		identity, err := typedIRDiagnosticInstanceForFunction(b, f)
		if err != nil {
			return fail(err.Error())
		}
		identity.origin = nil
		charge(len(identity.DeclarationID) + len(identity.Role) + len(identity.GoFile) + len(identity.Signature) + 1)
		for _, a := range identity.TypeArguments {
			charge(len(a) + 1)
		}
		r := typedIRPreInventoryFrame{Identity: identity, File: f.File, Package: f.Package, Signature: f.Signature, Entry: f.Entry, Receiver: f.Receiver, Params: symbols(f.Params), Results: symbols(f.Results), Locals: symbols(f.Locals), Captures: symbols(f.Captures), CapturedCells: symbols(f.CapturedCells), InitOwner: f.InitOwner, RangeDeferOwner: f.RangeDeferOwner}
		typeID(f.Signature)
		symbolID(f.Receiver)
		symbolID(f.RangeDeferOwner)
		if f.Entry == 0 || int(f.Entry) >= len(f.Blocks) || len(f.Values) == 0 || len(f.Places) == 0 {
			return fail("different actual lowered frame extent")
		}
		valueID := func(id IRValueID) {
			if id != 0 && (int(id) >= len(f.Values) || f.Values[id].ID != id) {
				panic("invalid actual frame value")
			}
		}
		placeID := func(id IRPlaceID) {
			if id != 0 && (int(id) >= len(f.Places) || f.Places[id].ID != id) {
				panic("invalid actual frame place")
			}
		}
		blockID := func(id IRBlockID) {
			if id == 0 || int(id) >= len(f.Blocks) || f.Blocks[id].ID != id {
				panic("invalid actual frame block")
			}
		}
		charge(len(f.Values) + len(f.Places) + len(f.Blocks) + 1)
		for i, v := range f.Values[1:] {
			if v.ID != IRValueID(i+1) {
				return fail("different actual frame value row")
			}
			typeID(v.Type)
			span(v.Span)
			r.Values = append(r.Values, v)
		}
		for i, pl := range f.Places[1:] {
			if pl.ID != IRPlaceID(i+1) {
				return fail("different actual frame place row")
			}
			typeID(pl.Type)
			symbolID(pl.Symbol)
			placeID(pl.Parent)
			valueID(pl.Base)
			valueID(pl.Index)
			span(pl.Span)
			charge(len(pl.Field))
			pl.Field = append([]int(nil), pl.Field...)
			r.Places = append(r.Places, pl)
		}
		for i, block := range f.Blocks[1:] {
			if block.ID != IRBlockID(i+1) {
				return fail("different actual frame block row")
			}
			charge(len(block.Instrs) + len(block.Term.Inputs) + len(block.Term.Targets))
			br := typedIRPreInventoryBlock{ID: block.ID, Term: block.Term}
			br.Term.Inputs = append([]IRValueID(nil), block.Term.Inputs...)
			br.Term.Targets = append([]IRBlockID(nil), block.Term.Targets...)
			span(block.Term.Span)
			for _, id := range block.Term.Inputs {
				valueID(id)
			}
			for _, id := range block.Term.Targets {
				blockID(id)
			}
			for k, op := range block.Instrs {
				typeID(op.Type)
				typeID(op.DeclaringReceiver)
				symbolID(op.Symbol)
				valueID(op.Callee)
				span(op.Span)
				charge(len(op.Inputs) + len(op.Results) + len(op.Places) + len(op.FieldPath) + len(op.SelectCases) + len(op.CompositeKeys))
				for _, ids := range op.CompositeKeys {
					charge(len(ids))
				}
				for _, id := range op.Inputs {
					valueID(id)
				}
				for _, id := range op.Results {
					valueID(id)
				}
				for _, id := range op.Places {
					placeID(id)
				}
				for _, c := range op.SelectCases {
					valueID(c.Channel)
					valueID(c.Send)
					typeID(c.ChannelType)
				}
				if canonicalProcess(op.Symbol) {
					out.PhysicalContacts = append(out.PhysicalContacts, typedIRPreInventoryPhysicalContact{Frame: f.Symbol, Block: block.ID, Instruction: k, Operand: -1, Symbol: op.Symbol, Object: object(p.Symbols[op.Symbol].Object), Span: op.Span})
				}
				for ordinal, id := range op.Places {
					if id != 0 {
						pl := f.Places[id]
						if canonicalProcess(pl.Symbol) {
							out.PhysicalContacts = append(out.PhysicalContacts, typedIRPreInventoryPhysicalContact{Frame: f.Symbol, Block: block.ID, Instruction: k, Operand: ordinal, Place: id, Symbol: pl.Symbol, Object: object(p.Symbols[pl.Symbol].Object), Span: op.Span})
						}
					}
				}
				row := typedIRPreInventoryInstruction{IRInstr: typedIRInterfaceInventoryCloneInstruction(op)}
				if op.Constant != nil {
					row.ConstantKind = op.Constant.Kind().String()
					row.ConstantExact = op.Constant.ExactString()
					charge(len(row.ConstantKind) + len(row.ConstantExact))
					row.IRInstr.Constant = nil
				}
				br.Instructions = append(br.Instructions, row)
			}
			r.Blocks = append(r.Blocks, br)
		}
		out.Frames = append(out.Frames, r)
	}
	if len(out.SourceContacts) == 0 || len(out.Frames) != len(p.Functions) {
		return fail("missing actual process contacts or frame census")
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return fail(err.Error())
	}
	out.Complete = true
	raw, err := json.Marshal(out)
	if err != nil || len(raw) > 24<<20 {
		return fail("initial graph receipt serialization exceeds bound")
	}
	return out
}
