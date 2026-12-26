package compiler

// Checked declaration and actual instance identity for diagnostic reports.
// This is read-only source/IR evidence, not a lowering fallback, a partial
// executable, a new manual override ABI, or a claim of complete support.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"sort"
	"strings"
)

type typedIRDiagnosticDeclaration struct {
	ID                string                    `json:"id"`
	Package           string                    `json:"package"`
	Function          string                    `json:"function"`
	ReceiverType      string                    `json:"receiver_type,omitempty"`
	Pointer           bool                      `json:"pointer,omitempty"`
	Role              string                    `json:"role"`
	Generic           bool                      `json:"generic"`
	GoFile            string                    `json:"go_file"`
	GoSHA256          string                    `json:"go_sha256"`
	GoFileVersion     string                    `json:"go_file_version"`
	DeclarationSHA256 string                    `json:"declaration_sha256"`
	BodySHA256        string                    `json:"body_sha256,omitempty"`
	GoSignature       string                    `json:"go_signature"` // display, never ABI authority
	Line              int                       `json:"line"`
	Column            int                       `json:"column"`
	ProbeEligible     bool                      `json:"probe_eligible"`
	ManualContract    *typedIRManualContractRow  `json:"manual_contract,omitempty"` // eligibility only
	origin            *types.Func
	decl              *ast.FuncDecl
}

type typedIRDiagnosticInstance struct {
	DeclarationID  string       `json:"declaration_id"`
	Role           string       `json:"role"`
	Instance       IRInstanceID `json:"instance"` // current graph only
	Symbol         IRSymbolID   `json:"symbol"` // current graph only
	Closure        IRClosureID  `json:"closure,omitempty"`
	GoFile         string       `json:"go_file"`
	Span           IRSpan       `json:"span"`
	Signature      string       `json:"signature"` // current checked concrete display
	TypeArguments  []string     `json:"type_arguments"` // display, not cross-graph equality
	ProbeEligible  bool         `json:"probe_eligible"`
	ManualOwned    bool         `json:"manual_owned"`
	origin         *types.Func
}

type typedIRDiagnosticDependency struct {
	Kind        string                    `json:"kind"`
	Target      typedIRDiagnosticInstance `json:"target"`
	Span        IRSpan                    `json:"span"`
	Block       IRBlockID                 `json:"block"`
	Instruction int                       `json:"instruction"`
}
type typedIRDiagnosticUnresolved struct {
	Kind        string    `json:"kind"`
	Span        IRSpan    `json:"span"`
	Block       IRBlockID `json:"block"`
	Instruction int       `json:"instruction"`
}
type typedIRDiagnosticDependencies struct {
	Known      []typedIRDiagnosticDependency `json:"known"`
	Unresolved []typedIRDiagnosticUnresolved `json:"unresolved"`
}
type typedIRDiagnosticBlockedPath struct {
	FailedDeclarationID string   `json:"failed_declaration_id"`
	Path                []string `json:"path"`
}

func typedIRDiagnosticTypeDisplay(t types.Type) string {
	if t == nil {
		return ""
	}
	return types.TypeString(t, func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Path()
	})
}

func typedIRDiagnosticDeclarationFor(p *IRProgram, fileID IRFileID, decl *ast.FuncDecl) (typedIRDiagnosticDeclaration, error) {
	fail := func() (typedIRDiagnosticDeclaration, error) {
		return typedIRDiagnosticDeclaration{}, fmt.Errorf("unproved actual checked diagnostic declaration")
	}
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || fileID == 0 ||
		int(fileID) >= len(p.Files) || decl == nil || decl.Name == nil {
		return fail()
	}
	file := p.Files[fileID]
	pkg := p.SourcePackage(file.Package)
	if file.ID != fileID || file.AST == nil || file.Source == nil || file.Path == "" ||
		p.fileIDs[file.AST] != fileID || pkg == nil || pkg.Type == nil || pkg.Info == nil ||
		p.packageIDs[pkg.Type] != file.Package || p.Packages[file.Package].Path != pkg.Type.Path() {
		return fail()
	}
	actualFiles := 0
	for _, source := range pkg.Files {
		if source == file.AST {
			actualFiles++
		}
	}
	actualDecls := 0
	for _, node := range file.AST.Decls {
		if node == decl {
			actualDecls++
		}
	}
	if actualFiles != 1 || actualDecls != 1 {
		return fail()
	}
	return typedIRDiagnosticDeclarationChecked(p, fileID, decl, pkg, typedIRManualDigest(file.Source), true)
}

// Callers must authenticate the exact selected file, package and declaration
// membership before sharing this checked row encoder. The ordinary standalone
// path above keeps its complete independent validation and optional contract.
func typedIRDiagnosticDeclarationChecked(p *IRProgram, fileID IRFileID, decl *ast.FuncDecl, pkg *Package, fileSHA string, includeManual bool) (typedIRDiagnosticDeclaration, error) {
	fail := func() (typedIRDiagnosticDeclaration, error) {
		return typedIRDiagnosticDeclaration{}, fmt.Errorf("unproved actual checked diagnostic declaration")
	}
	file := p.Files[fileID]
	origin, ok := pkg.Info.Defs[decl.Name].(*types.Func)
	if !ok || origin == nil || origin.Origin() != origin || origin.Pkg() != pkg.Type ||
		origin.Name() != decl.Name.Name || origin.Pos() != decl.Name.Pos() {
		return fail()
	}
	sig, _ := origin.Type().(*types.Signature)
	if sig == nil {
		return fail()
	}
	path, name := pkg.Type.Path(), origin.Name()
	if path == "" || strings.Contains(path, "#") || !token.IsIdentifier(name) {
		return fail()
	}
	declSHA, err := typedIRManualMaintenanceRegionSHA(p, fileID, decl)
	if err != nil {
		return typedIRDiagnosticDeclaration{}, err
	}
	var bodySHA string
	if decl.Body != nil {
		bodySHA, err = typedIRManualMaintenanceRegionSHA(p, fileID, decl.Body)
		if err != nil {
			return typedIRDiagnosticDeclaration{}, err
		}
	}
	effective := pkg.Info.FileVersions[file.AST]
	pos := p.Compiler.fs.PositionFor(decl.Name.Pos(), false)
	if !version.IsValid(effective) || pos.Line < 1 || pos.Column < 1 {
		return fail()
	}
	row := typedIRDiagnosticDeclaration{
		Package: path, Function: name, Role: "function",
		Generic: typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0,
		GoFile: file.Path, GoSHA256: fileSHA, GoFileVersion: effective,
		DeclarationSHA256: declSHA, BodySHA256: bodySHA, GoSignature: typedIRDiagnosticTypeDisplay(sig),
		Line: pos.Line, Column: pos.Column, origin: origin, decl: decl,
	}
	if sig.Recv() != nil {
		if decl.Recv == nil {
			return fail()
		}
		receiver := types.Unalias(sig.Recv().Type())
		if ptr, ok := receiver.(*types.Pointer); ok {
			row.Pointer = true
			receiver = types.Unalias(ptr.Elem())
		}
		named, ok := receiver.(*types.Named)
		if !ok || named.Origin() == nil || named.Origin().Obj() == nil {
			return fail()
		}
		obj := named.Origin().Obj()
		if obj.Pkg() != pkg.Type || obj.Parent() != pkg.Type.Scope() ||
			pkg.Type.Scope().Lookup(obj.Name()) != obj {
			return fail()
		}
		row.ReceiverType = obj.Name()
		if name == "_" {
			// A blank method is not a named member of this receiver.
			// Distinct original declarations must not share a key.
			row.Role = "blank"
			row.ID = fmt.Sprintf("go.source-region/v1:%s#%s:%d", path, file.Path, p.Span(fileID, decl).Start)
		} else {
			row.Role = "method"
			row.ID = "go.method/v1:" + path + "#" + obj.Name() + "." + name
		}
	} else {
		if decl.Recv != nil {
			return fail()
		}
		switch name {
		case "init", "_":
			// There can be multiple original init or blank declarations.
			// This is a physical source-region key, not an override key.
			row.Role = "init"
			if name == "_" {
				row.Role = "blank"
			}
			row.ID = fmt.Sprintf("go.source-region/v1:%s#%s:%d", path, file.Path, p.Span(fileID, decl).Start)
		default:
			if origin.Parent() != pkg.Type.Scope() || pkg.Type.Scope().Lookup(name) != origin {
				return fail()
			}
			row.ID = "go.func/v1:" + path + "#" + name
			if p.Entry != 0 {
				if int(p.Entry) >= len(p.Symbols) {
					return fail()
				}
				if p.Symbols[p.Entry].Object == origin {
					row.Role = "entry"
				}
			}
			for _, test := range p.TestRoots {
				if test.Object == origin {
					row.Role = "test"
				}
			}
			if row.Generic {
				row.Role = "generic_template"
			}
		}
	}
	if decl.Body == nil && !(sig.Recv() != nil && name == "_") {
		row.Role = "bodyless"
	}
	row.ProbeEligible = (row.Role == "function" || row.Role == "entry") &&
		!row.Generic && sig.Recv() == nil && decl.Body != nil && !strings.HasSuffix(file.Path, "_test.go")
	// The existing maintenance selector reserves the name main even
	// when it belongs to an ordinary non-entry library function.
	// Such a body remains probeable, but not a v1 override candidate.
	if includeManual && p.archiveSource == nil && row.Role == "function" && row.ProbeEligible && name != "main" {
		modes := make([]typedIRManualArgMode, sig.Params().Len())
		for j := range modes {
			if typedIRManualVisibleBytes(sig.Params().At(j).Type()) {
				modes[j] = typedIRManualVisibleBytesArg
			} else {
				modes[j] = typedIRManualValueArg
			}
		}
		if typedIRManualRelative(file.Path, ".go") && typedIRManualSignature(sig, modes) == nil {
			// The source object, package, exact physical declaration and
			// file version have just been checked here; use the same
			// contract encoder without rescanning every package file.
			contract, err := typedIRManualMaintenanceCheckedContract(p, pkg, fileID, decl, origin, modes)
			// The optional manual ABI can be narrower than the actual
			// checked declaration inventory. An unproved deep contract
			// cannot become a candidate or erase this original body row.
			if err == nil && contract.ID == row.ID && contract.GoFile == row.GoFile &&
				contract.DeclarationSHA256 == row.DeclarationSHA256 && contract.BodySHA256 == row.BodySHA256 &&
				contract.GoFileVersion == row.GoFileVersion && contract.GoSHA256 == row.GoSHA256 {
				row.ManualContract = &contract
			}
		}
	}
	return row, nil
}

// All actual selected original checked declarations, not a claim that
// all are reachable, lowerable, replaceable or supported.
func typedIRDiagnosticDeclarations(p *IRProgram) ([]typedIRDiagnosticDeclaration, error) {
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || len(p.Files) < 2 {
		return nil, fmt.Errorf("missing checked diagnostic source inventory")
	}
	rows := make([]typedIRDiagnosticDeclaration, 0)
	seen := map[string]bool{}
	for j, file := range p.Files[1:] {
		id := IRFileID(j + 1)
		if file.ID != id || file.AST == nil || file.Source == nil || p.fileIDs[file.AST] != id {
			return nil, fmt.Errorf("different actual selected diagnostic source file")
		}
		for _, node := range file.AST.Decls {
			decl, ok := node.(*ast.FuncDecl)
			if !ok {
				continue
			}
			row, err := typedIRDiagnosticDeclarationFor(p, id, decl)
			if err != nil {
				return nil, err
			}
			if seen[row.ID] {
				return nil, fmt.Errorf("duplicate actual diagnostic declaration identity %s", row.ID)
			}
			seen[row.ID] = true
			rows = append(rows, row)
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows, nil
}

// Authenticate one actual shell in the fully expanded checked graph.
// Instance numbers and concrete displays describe this graph only;
// they cannot identify specializations in another probe/compiler.
func typedIRDiagnosticInstanceForFunction(b *typedIRInstanceBindings, f *IRFunction) (typedIRDiagnosticInstance, error) {
	fail := func() (typedIRDiagnosticInstance, error) {
		return typedIRDiagnosticInstance{}, fmt.Errorf("unproved actual diagnostic function instance")
	}
	if b == nil || b.Program == nil || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) || f == nil {
		return fail()
	}
	p, g := b.Program, b.Graph
	if f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f ||
		f.File == 0 || int(f.File) >= len(p.Files) || f.Signature == 0 ||
		int(f.Signature) >= len(p.Types) || p.Types[f.Signature].Go == nil {
		return fail()
	}
	x := g.Instance(f.Instance)
	if x == nil || x.ID != f.Instance || x.External || x.Package == nil ||
		p.SourcePackage(f.Package) != x.Package || p.Files[f.File].Package != f.Package {
		return fail()
	}
	row := typedIRDiagnosticInstance{
		Instance: f.Instance, Symbol: f.Symbol, Closure: f.Closure, GoFile: p.Files[f.File].Path,
		Signature: typedIRDiagnosticTypeDisplay(p.Types[f.Signature].Go),
		TypeArguments: make([]string, 0, len(x.Args)), ManualOwned: f.ManualAdapter != 0, origin: x.Origin,
	}
	for _, arg := range x.Args {
		if arg == nil {
			return fail()
		}
		row.TypeArguments = append(row.TypeArguments, typedIRDiagnosticTypeDisplay(arg))
	}
	if x.InitOwner {
		if x.Origin != nil || x.Decl != nil {
			return fail()
		}
		row.DeclarationID = "go.init-owner/v1:" + x.Package.Type.Path()
		row.Role = "package_initializer"
	} else {
		file := b.sourceFile(x.Package, x.Decl)
		decl, err := typedIRDiagnosticDeclarationFor(p, file, x.Decl)
		if err != nil {
			return typedIRDiagnosticInstance{}, err
		}
		if decl.origin != x.Origin || x.Signature == nil {
			return fail()
		}
		row.DeclarationID = decl.ID
		row.Role = decl.Role
		row.ProbeEligible = decl.ProbeEligible && len(x.Args) == 0 && !row.ManualOwned
	}
	if f.Closure != 0 {
		c := g.Closure(f.Closure)
		if c == nil || c.Instance != x.ID || c.Package != x.Package || b.closures[c.ID] != f.Symbol ||
			c.Signature == nil || !types.Identical(p.Types[f.Signature].Go, c.Signature) ||
			f.InitOwner || f.Decl != nil || (c.Literal == nil) == (c.Range == nil) {
			return fail()
		}
		var owner ast.Node
		if c.Literal != nil {
			if c.Literal.Body != f.Body {
				return fail()
			}
			row.Role, owner = "closure", c.Literal
		} else {
			if c.Range.Body != f.Body {
				return fail()
			}
			row.Role, owner = "range_callback", c.Range
		}
		if b.sourceFile(c.Package, owner) != f.File {
			return fail()
		}
		row.Span = p.Span(f.File, owner)
		// The enclosing declaration is the probe owner. A synthetic
		// frame is not separately replaceable.
		row.ProbeEligible = false
	} else {
		if b.functions[x.ID] != f.Symbol || f.InitOwner != x.InitOwner {
			return fail()
		}
		if x.InitOwner {
			if f.Decl != nil || len(x.Package.Info.InitOrder) == 0 ||
				b.sourceFile(x.Package, x.Package.Info.InitOrder[0].Rhs) != f.File {
				return fail()
			}
			row.Span = p.SpanNode(x.Package.Info.InitOrder[0].Rhs)
		} else {
			if f.Decl != x.Decl || f.Body != x.Decl.Body || b.sourceFile(x.Package, x.Decl) != f.File ||
				p.Symbols[f.Symbol].Object != x.Origin ||
				!types.Identical(p.Types[f.Signature].Go, x.Signature) {
				return fail()
			}
			row.Span = p.Span(f.File, f.Decl)
		}
	}
	if row.DeclarationID == "" || row.Span.File != f.File || row.Span.End <= row.Span.Start {
		return fail()
	}
	return row, nil
}

// A physical direct call (including registration of a static defer or Go invocation) in a
// successfully lowered body is a known dependency only when the original
// CallExpr, caller frame, checked resolution and actual local target all agree.
// For a defer or go statement, require the actual original statement to own
// that exact CallExpr; a nested argument call is not its eventual callee.
func typedIRDiagnosticDirectCallSource(b *typedIRInstanceBindings, f *IRFunction, op IRInstr, target *typedIRInstance) bool {
	p := b.Program
	if op.Span.File == 0 || int(op.Span.File) >= len(p.Files) || p.Files[op.Span.File].AST == nil {
		return false
	}
	var expression *ast.CallExpr
	count := 0
	ast.Inspect(p.Files[op.Span.File].AST, func(n ast.Node) bool {
		var call *ast.CallExpr
		if op.Op == IRDefer {
			if stmt, ok := n.(*ast.DeferStmt); ok {
				call = stmt.Call
			}
		} else if op.Op == IRGo {
			if stmt, ok := n.(*ast.GoStmt); ok { call = stmt.Call }
		} else if op.Op == IRCall {
			call, _ = n.(*ast.CallExpr)
		}
		if call == nil || p.SpanNode(call) != op.Span {
			return true
		}
		source, parent := typedIRMethodSiteSourceOwner(b, f, call)
		if source == p.SourcePackage(f.Package) && parent == b.Graph.Instance(f.Instance) {
			expression = call
			count++
		}
		return true
	})
	if count != 1 {
		return false
	}
	ref, ok := b.Graph.Resolve(f.Instance, expression.Fun)
	return ok && ref.Kind == typedIRDirectFunction && !ref.DynamicInterface && !ref.Indirect &&
		ref.Instance == target.ID && ref.Origin == target.Origin && ref.Closure == 0
}

// Dependencies are compile-time body requirements, not executed call
// traces. Unknown and external routes are explicit and never inferred
// from a matching signature or an unlowered/failed partial body.
func typedIRDiagnosticDirectDependencies(b *typedIRInstanceBindings, f *IRFunction) (typedIRDiagnosticDependencies, error) {
	result := typedIRDiagnosticDependencies{
		Known: make([]typedIRDiagnosticDependency, 0), Unresolved: make([]typedIRDiagnosticUnresolved, 0),
	}
	if _, err := typedIRDiagnosticInstanceForFunction(b, f); err != nil {
		return result, err
	}
	p := b.Program
	if err := verifyTypedIRFunction(p, f); err != nil {
		return result, err
	}
	for _, block := range f.Blocks[1:] {
		for j, op := range block.Instrs {
			unknown := func(kind string) {
				result.Unresolved = append(result.Unresolved, typedIRDiagnosticUnresolved{
					Kind: kind, Span: op.Span, Block: block.ID, Instruction: j,
				})
			}
			kind := ""
			switch op.Op {
			case IRCall:
				if op.Callee != 0 {
					unknown("indirect_call")
					continue
				}
				if op.Symbol != 0 && int(op.Symbol) < len(p.Symbols) &&
					p.Symbols[op.Symbol].Kind == IRSymbolBuiltin {
					continue // not a local function dependency
				}
				kind = "direct_call"
			case IRFuncRef:
				kind = "function_reference"
			case IRMethodRef:
				unknown("method_reference")
				continue
			case IRCallInterface:
				unknown("interface_call")
				continue
			case IRDefer:
				// The sampled callable and builtin routes remain unknown
				// here. A direct local deferred function must pass the same
				// exact target and source checks as an ordinary direct call.
				if op.Callee != 0 || op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) ||
					p.Symbols[op.Symbol].Kind == IRSymbolBuiltin || op.Receiver != 0 ||
					op.Closure != 0 {
					unknown("deferred_call")
					continue
				}
				kind = "direct_defer"
			case IRGoIndirect:
				unknown("indirect_go_invocation")
				continue
			case IRGo:
				if err:=verifyTypedIRGoInstruction(p,f,op);err!=nil{
					unknown("go_invocation")
					continue
				}
				kind = "direct_go"
            case IRGoMethod:
                if err:=verifyTypedIRGoMethodBinding(b,f,op);err!=nil{
                    unknown("go_method_invocation")
                    continue
                }
                kind = "direct_go_method"
            case IRGoClosure:
                if err:=verifyTypedIRGoClosureBinding(b,f,op,false);err!=nil{
                    unknown("go_closure_invocation")
                    continue
                }
                target,err:=typedIRDiagnosticInstanceForFunction(b,p.Function(op.Symbol))
                if err!=nil||target.Closure!=op.Closure||target.Instance!=op.Instance{
                    unknown("go_closure_invocation")
                    continue
                }
                result.Known=append(result.Known,typedIRDiagnosticDependency{
                    Kind:"go_closure_reference",Target:target,Span:op.Span,Block:block.ID,Instruction:j,
                })
                continue
			case IRRangeFuncCall:
				unknown("range_function_call")
				continue
			case IRMakeClosure:
				if op.Closure == 0 || b.closures[op.Closure] != op.Symbol || p.Function(op.Symbol) == nil {
					unknown("closure_reference")
					continue
				}
				target, err := typedIRDiagnosticInstanceForFunction(b, p.Function(op.Symbol))
				if err != nil || target.Closure != op.Closure || target.Instance != op.Instance {
					unknown("closure_reference")
					continue
				}
				result.Known = append(result.Known, typedIRDiagnosticDependency{
					Kind: "closure_reference", Target: target, Span: op.Span, Block: block.ID, Instruction: j,
				})
				continue
			case IRManualInvoke, IRManualInit:
				unknown("manual_owner")
				continue
			default:
				continue
			}
			target := b.Graph.Instance(op.Instance)
			if target == nil || target.Origin == nil || op.Symbol == 0 ||
				int(op.Symbol) >= len(p.Symbols) || b.functions[target.ID] != op.Symbol ||
				p.Symbols[op.Symbol].Object != target.Origin {
				unknown("unproved_" + kind)
				continue
			}
			if target.External {
				unknown("external_" + kind)
				continue
			}
			actual := p.Function(op.Symbol)
			if actual == nil || actual.Instance != target.ID || actual.Closure != 0 {
				unknown("unproved_" + kind)
				continue
			}
			if (kind == "direct_call" || kind == "direct_defer" || kind == "direct_go") && !typedIRDiagnosticDirectCallSource(b, f, op, target) {
				unknown("unproved_" + kind)
				continue
			}
			row, err := typedIRDiagnosticInstanceForFunction(b, actual)
			if err != nil {
				unknown("unproved_" + kind)
				continue
			}
			result.Known = append(result.Known, typedIRDiagnosticDependency{
				Kind: kind, Target: row, Span: op.Span, Block: block.ID, Instruction: j,
			})
		}
	}
	return result, nil
}

// Given only independently rejected declarations and actual successful
// body dependency evidence, find one deterministic shortest known path
// to each failed eligible declaration. An absent path says nothing
// about unknown/unprobed calls. Do not infer a direct failure from a
// blocked caller or an incomplete graph.
func typedIRDiagnosticKnownBlocked(start string, graph map[string]typedIRDiagnosticDependencies, failed map[string]bool) []typedIRDiagnosticBlockedPath {
	out := make([]typedIRDiagnosticBlockedPath, 0)
	if start == "" || failed[start] {
		return out
	}
	if _, ok := graph[start]; !ok {
		return out
	}
	paths := map[string][]string{start: {start}}
	queue := []string{start}
	for len(queue) != 0 {
		id := queue[0]
		queue = queue[1:]
		targets := make([]string, 0)
		for _, edge := range graph[id].Known {
			target := edge.Target
			if (edge.Kind != "direct_call" && edge.Kind != "function_reference" && edge.Kind != "direct_defer" && edge.Kind != "direct_go" && edge.Kind != "direct_go_method") ||
				!target.ProbeEligible || target.ManualOwned || len(target.TypeArguments) != 0 ||
				target.Closure != 0 || target.DeclarationID == "" {
				continue
			}
			targets = append(targets, target.DeclarationID)
		}
		sort.Strings(targets)
		for _, to := range targets {
			if _, seen := paths[to]; seen {
				continue
			}
			path := append(append([]string(nil), paths[id]...), to)
			paths[to] = path
			if failed[to] {
				out = append(out, typedIRDiagnosticBlockedPath{FailedDeclarationID: to, Path: path})
			} else if _, known := graph[to]; known {
				queue = append(queue, to)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FailedDeclarationID < out[j].FailedDeclarationID })
	return out
}


// Original source reference parents for the diagnostic action gate.
// The graph already identifies actual live callable expressions;
// parent identity proves whether each is an ordinary direct call
// rather than a retained value or deferred/concurrent invocation.
type typedIRDiagnosticSourceParents struct {
	parent map[ast.Node]ast.Node
	ambiguous map[ast.Node]bool
}

func typedIRDiagnosticParents(file *ast.File) typedIRDiagnosticSourceParents {
	out := typedIRDiagnosticSourceParents{parent: map[ast.Node]ast.Node{}, ambiguous: map[ast.Node]bool{}}
	stack := []ast.Node{}
	seen := map[ast.Node]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		var parent ast.Node
		if len(stack) != 0 {
			parent = stack[len(stack)-1]
		}
		if seen[n] {
			out.ambiguous[n] = true
		}
		seen[n] = true
		out.parent[n] = parent
		stack = append(stack, n)
		return true
	})
	return out
}

func typedIRDiagnosticDirectManualRef(b *typedIRInstanceBindings, inst, target *typedIRInstance,
	expression ast.Expr, ref typedIRCallableRef, parents typedIRDiagnosticSourceParents, frames []*IRFunction) bool {
	if b == nil || b.Program == nil || b.Graph == nil || inst == nil || target == nil ||
		inst.External || inst.Package == nil || inst.Package.Info == nil || expression == nil ||
		target.Origin == nil || target.Signature == nil || ref.Origin != target.Origin ||
		ref.Instance != target.ID || ref.Kind != typedIRDirectFunction || ref.Closure != 0 ||
		ref.Indirect || ref.DynamicInterface || ref.Selection != nil ||
		ref.ReceiverMode != typedIRNoReceiver || ref.ReceiverBase != nil ||
		ref.ReceiverType != nil || ref.DeclaredReceiver != nil || len(ref.ReceiverPath) != 0 ||
		ref.Signature == nil || ref.Signature.Recv() != nil || !types.Identical(ref.Signature, target.Signature) {
		return false
	}
	p, source := b.Program, inst.Package
	resolved, ok := b.Graph.Resolve(inst.ID, expression)
	if !ok || resolved.Kind != typedIRDirectFunction || resolved.Origin != target.Origin ||
		resolved.Instance != target.ID || resolved.Indirect || resolved.DynamicInterface ||
		resolved.Closure != 0 || resolved.Selection != nil || resolved.ReceiverMode != typedIRNoReceiver ||
		resolved.ReceiverBase != nil || resolved.ReceiverType != nil || resolved.DeclaredReceiver != nil ||
		len(resolved.ReceiverPath) != 0 || resolved.Signature == nil || resolved.Signature.Recv() != nil ||
		!types.Identical(resolved.Signature, ref.Signature) {
		return false
	}
	// Check the actual original object as well as the resolved graph
	// descriptor. Qualified local-package calls retain their original
	// checked import qualifier; first-class selector expressions do not
	// gain permission from a matching signature.
	switch x := expression.(type) {
	case *ast.Ident:
		if source.Info.Uses[x] != target.Origin {
			return false
		}
	case *ast.SelectorExpr:
		qualifier, _ := x.X.(*ast.Ident)
		if qualifier == nil || source.Info.Selections[x] != nil || source.Info.Uses[x.Sel] != target.Origin {
			return false
		}
		imported, _ := source.Info.Uses[qualifier].(*types.PkgName)
		if imported == nil || imported.Pkg() != source.Type || imported.Imported() != target.Origin.Pkg() {
			return false
		}
	default:
		return false
	}
	if typ := source.Info.TypeOf(expression); typ == nil || !types.Identical(typ, ref.Signature) {
		return false
	}

	// Walk only parentheses that contain this exact original callee.
	// A CallExpr in another argument or a value assigned to a function
	// variable is not the actual direct invocation of this reference.
	var child ast.Node = expression
	var call *ast.CallExpr
	for {
		if parents.ambiguous[child] {
			return false
		}
		parent, ok := parents.parent[child]
		if !ok || parent == nil {
			return false
		}
		if paren, ok := parent.(*ast.ParenExpr); ok && paren.X == child {
			child = paren
			continue
		}
		c, ok := parent.(*ast.CallExpr)
		if !ok || parents.ambiguous[c] || c.Fun != child ||
			ast.Unparen(c.Fun) != expression || c.Ellipsis.IsValid() {
			return false
		}
		call = c
		break
	}
	// The ordinary direct body contract does not cover retained or
	// deferred/concurrent receiverless calls. Be conservative about
	// calls used inside a go/defer statement in this same lexical body.
	// A nested literal has its own actual ordinary frame.
	for parent := parents.parent[call]; parent != nil; parent = parents.parent[parent] {
		if parents.ambiguous[parent] {
			return false
		}
		switch parent.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			return false
		case *ast.FuncLit, *ast.FuncDecl:
			parent = nil
		}
		if parent == nil {
			break
		}
	}
	span := p.SpanNode(call)
	if span.File == 0 || int(span.File) >= len(p.Files) ||
		p.SpanNode(expression).File != span.File ||
		p.SourcePackage(p.Files[span.File].Package) != source {
		return false
	}
	owners := 0
	for _, f := range frames {
		actualSource, actualParent := typedIRMethodSiteSourceOwner(b, f, call)
		if actualSource == source && actualParent == inst {
			owners++
		}
	}
	return owners == 1
}

// Candidate actions are narrower than the diagnostic body inventory.
// Authenticate every observed original graph reference to an actual
// reached eligible ordinary declaration. No reference, an incomplete
// graph, or any nonordinary callable use cannot suggest a current
// direct-body manual override. This is still not manifest admission.
func typedIRDiagnosticDirectManualCandidates(b *typedIRInstanceBindings) map[*types.Func]bool {
	out := map[*types.Func]bool{}
	if b == nil || b.Program == nil || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) {
		return out
	}
	p, g := b.Program, b.Graph
	targets := map[*types.Func]*typedIRInstance{}
	frames := map[IRInstanceID][]*IRFunction{}
	for _, f := range p.Functions {
		if f == nil || p.Function(f.Symbol) != f || g.Instance(f.Instance) == nil {
			return map[*types.Func]bool{}
		}
		frames[f.Instance] = append(frames[f.Instance], f)
		if f.Closure != 0 || f.InitOwner || f.Receiver != 0 || f.ManualAdapter != 0 || f.Symbol == p.Entry {
			continue
		}
		row, err := typedIRDiagnosticInstanceForFunction(b, f)
		if err != nil || row.Role != "function" || !row.ProbeEligible || row.ManualOwned ||
			row.origin == nil || row.origin.Name() == "main" {
			continue
		}
		target := g.Instance(f.Instance)
		if target == nil || targets[row.origin] != nil {
			return map[*types.Func]bool{}
		}
		targets[row.origin] = target
	}
	bad := map[*types.Func]bool{}
	seen := map[*types.Func]bool{}
	parents := map[IRFileID]typedIRDiagnosticSourceParents{}
	for _, inst := range g.Instances() {
		if inst == nil || g.refs[inst.ID] == nil {
			return map[*types.Func]bool{}
		}
		for expression, ref := range g.refs[inst.ID] {
			target := targets[ref.Origin]
			if target == nil {
				continue
			}
			seen[ref.Origin] = true
			span := p.SpanNode(expression)
			if span.File == 0 || int(span.File) >= len(p.Files) ||
				p.Files[span.File].ID != span.File || p.Files[span.File].AST == nil ||
				p.fileIDs[p.Files[span.File].AST] != span.File {
				bad[ref.Origin] = true
				continue
			}
			book, ok := parents[span.File]
			if !ok {
				book = typedIRDiagnosticParents(p.Files[span.File].AST)
				parents[span.File] = book
			}
			if !typedIRDiagnosticDirectManualRef(b, inst, target, expression, ref, book, frames[inst.ID]) {
				bad[ref.Origin] = true
			}
		}
	}
	for origin := range targets {
		if seen[origin] && !bad[origin] {
			out[origin] = true
		}
	}
	return out
}

func typedIRDiagnosticDirectManualCandidate(b *typedIRInstanceBindings, origin *types.Func) bool {
	return typedIRDiagnosticDirectManualCandidates(b)[origin]
}
