package compiler

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// One exact stock os binding's prepared Args and borrowed process files.
// Recording this plan does not admit the import and does not emit anything.
type preparedBorrowedProcessArgv struct {
	compiler   *Compiler
	profile    string
	pinned     bool
	terminal   *terminalExitPlan
	input      *processInputPlan
	binding    *borrowedProcessBindingPlan
	readyOther map[*ast.SelectorExpr]processOSRole
	owner      *closedArgvPackage
	file       *ast.File
	files      []*ast.File
	proof      *closedArgvProof
	entry      *preparedProcessEntry
}

// This is an extra closed path, not a change to ordinary process admission.
// Only the existing default profile or the actual pinned heap profile fit.
// In the latter, no original argv capacity, high bound or header observation
// is permitted by the same local typed argv proof, regardless of allocator.
func (c *Compiler) prepareBorrowedProcessArgv(p *Package, file *ast.File, spec *ast.ImportSpec) *preparedBorrowedProcessArgv {
	plan := c.collectBorrowedProcessArgv(p, file, spec)
	if plan == nil || !c.literalNumericProfile() {
		return nil
	}
	plan.pinned = true
	return plan
}

// Typed source and ordinary emitter evidence can be inspected without
// treating a Go test executable as the real translator's build profile.
func (c *Compiler) collectBorrowedProcessArgv(p *Package, file *ast.File, spec *ast.ImportSpec) *preparedBorrowedProcessArgv {
	if c == nil || !c.stockProcessOS || c.pkgs["os"] != nil || c.pkgs["fmt"] != nil ||
		c.closedPackageInit != nil || c.processInput != nil || c.terminalExit != nil ||
		p == nil || p.Info == nil || p.Type == nil || c.pkgs[p.ImportPath] != p ||
		file == nil || spec == nil || !slices.Contains(p.Files, file) || !slices.Contains(file.Imports, spec) ||
		p.ForTest != "" || c.testOnly[p.ImportPath] || len(p.TestGoFiles)+len(p.XTestGoFiles) != 0 {
		return nil
	}
	switch c.heapProfileName {
	case "":
	case heapMode:
		if c.heapClasses == "" || c.heapGoRoot == "" {
			return nil
		}
	default:
		return nil
	}
	stock := testImportObject(p, spec)
	if stock == nil || stock.Pkg() != p.Type || stock.Imported() == nil ||
		stock.Imported().Path() != "os" || stock.Name() == "." || stock.Name() == "_" {
		return nil
	}
	terminal := c.planCrossPackageTerminalExit()
	if terminal == nil {
		return nil
	}
	owner, ok := closedArgvMetadata(p)
	if !ok {
		return nil
	}
	proof := &closedArgvProof{
		functions: map[*types.Func]closedArgvFunction{},
		active:    map[closedArgvParameter]bool{},
		approved:  map[closedArgvParameter]bool{},
	}
	for _, f := range p.Files {
		for _, group := range f.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:") &&
					!strings.HasPrefix(comment.Text, "//go:build ") &&
					!strings.HasPrefix(comment.Text, "//go:generate ") {
					return nil
				}
			}
		}
		if !proof.registerArgvFunctions(owner, f) {
			return nil
		}
	}

	var claims []processOSClaim
	ready := make(map[*ast.SelectorExpr]processOSRole)
	args := make(map[*ast.SelectorExpr]bool)
	clean := true
	ast.Inspect(file, func(n ast.Node) bool {
		if !clean {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, _ := sel.X.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != stock || sel.Sel.Name != "Args" {
			return true
		}
		if p.Info.Selections[sel] != nil ||
			!processOSRoleMatches(stock.Imported(), p.Info.Uses[sel.Sel], processOSArgs) ||
			!proof.argvUse(owner, sel, true) {
			clean = false
			return false
		}
		args[sel], ready[sel] = true, processOSArgs
		claims = append(claims, processOSClaim{selector: sel, role: processOSArgs})
		return true
	})
	if !clean || len(args) == 0 {
		return nil
	}
	binding := c.planBorrowedProcessBinding(p, file, spec, claims)
	if binding == nil {
		return nil
	}
	plan := &preparedBorrowedProcessArgv{
		compiler: c, profile: c.heapProfileName, terminal: terminal,
		input:   &processInputPlan{args: args, imports: map[*ast.ImportSpec]bool{spec: true}},
		binding: binding, readyOther: ready, owner: owner,
		file: file, files: slices.Clone(p.Files), proof: proof,
	}
	plan.entry = c.prepareProcessEntry(plan)
	if plan.entry == nil {
		return nil
	}
	return plan
}

// The future explicit startup coordinator calls this only after admitting
// the complete startup graph. The native field installer itself must check
// its whole typed binding and only mutate compiler state on success. There
// is no fallible step after the installer succeeds. The first mixed live
// route additionally requires the pinned explicit heap profile used by the
// native stream ABI. Default preparation is useful for the source role
// proof but cannot install that ABI. Opaque imports still need their own
// proofs; a declaration-only census never admits a mixed os binding.
func (c *Compiler) installPreparedBorrowedProcessArgv(p *preparedBorrowedProcessArgv,
	installNative func([]*borrowedProcessBindingPlan, map[*ast.SelectorExpr]processOSRole) bool) bool {
	if c == nil || installNative == nil || !c.checkPreparedBorrowedProcessArgv(p, c.closedPackageInit) ||
		!installNative([]*borrowedProcessBindingPlan{p.binding}, maps.Clone(p.readyOther)) {
		return false
	}
	c.processInput, c.terminalExit = p.input, p.terminal
	return true
}

func (c *Compiler) checkPreparedBorrowedProcessArgv(p *preparedBorrowedProcessArgv, init *closedPackageInitPlan) bool {
	return init != nil && !init.stockTestOnly && c.checkPreparedBorrowedProcessArgvBeforeInit(p)
}

// Validate only the prospective physical process argv owner. This cannot
// commit a Writer, input provider or startup plan.
func (c *Compiler) checkPreparedBorrowedProcessArgvBeforeInit(p *preparedBorrowedProcessArgv) bool {
	if c == nil || p == nil || !p.pinned || p.compiler != c || p.profile != heapMode || p.profile != c.heapProfileName ||
		p.input == nil || p.binding == nil || p.terminal == nil ||
		c.processInput != nil || c.terminalExit != nil {
		return false
	}
	if p.entry == nil || !p.entry.exclusiveInvocation(c) || !p.isolatedProcessConsole() ||
		p.owner == nil || p.owner.p == nil || p.binding.binding == nil ||
		p.file == nil || c.pkgs[p.owner.p.ImportPath] != p.owner.p ||
		!slices.Equal(p.files, p.owner.p.Files) ||
		!slices.Contains(p.file.Imports, p.binding.binding.spec) ||
		testImportObject(p.owner.p, p.binding.binding.spec) != p.binding.binding.binding {
		return false
	}
	return true
}

type preparedBorrowedProcessCommit struct {
	argv *preparedBorrowedProcessArgv
	io   *borrowedProcessIOPlan
}

// The compound startup transaction obtains both typed role layers before
// it installs any initializer or emits an os runtime.
func (c *Compiler) prepareBorrowedProcessCommit(p *preparedBorrowedProcessArgv,
	init *closedPackageInitPlan) *preparedBorrowedProcessCommit {
	if !c.checkPreparedBorrowedProcessArgv(p, init) {
		return nil
	}
	io := c.prepareBorrowedProcessIOForInit([]*borrowedProcessBindingPlan{p.binding}, maps.Clone(p.readyOther), init)
	if io == nil {
		return nil
	}
	return &preparedBorrowedProcessCommit{argv: p, io: io}
}

func (c *Compiler) commitBorrowedProcessCommand(ready *preparedBorrowedProcessCommit) {
	c.commitPreparedBorrowedProcessIO(ready.io)
	c.processInput, c.terminalExit = ready.argv.input, ready.argv.terminal
}
