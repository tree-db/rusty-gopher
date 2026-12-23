package compiler

import "go/ast"

// Prepare only the exact implicit sinks that can join the same unbuffered
// inherited stdout role. The native I/O installer independently rechecks
// all claimed sites against the sealed physical stream-field plan.
func (p *preparedBorrowedProcessArgv) checkedProcessConsole() *borrowedProcessConsolePlan {
	if p == nil || p.compiler == nil || p.binding == nil || p.binding.binding == nil {
		return nil
	}
	known := map[*ast.Ident]bool{}
	hasStdout := false
	for sel, role := range p.binding.binding.sites {
		if role == processOSStdout || role == processOSStderr {
			known[sel.Sel] = true
			hasStdout = hasStdout || role == processOSStdout
		}
	}
	return p.compiler.planBorrowedProcessConsole(known, hasStdout)
}

func (p *preparedBorrowedProcessArgv) isolatedProcessConsole() bool {
	return p.checkedProcessConsole() != nil
}

// Production-only preparation. A successful pure D recheck does not
// install an import or start a runtime. Both stock os bindings remain
// closed until the explicit startup planner consumes them and every other
// selected import and initializer has independently passed that planner.
func (c *Compiler) prepareClosedProcessCommand(tests string) *preparedBorrowedProcessArgv {
	if c == nil || tests != "omit" || c.heapProfileName != heapMode ||
		!c.stockProcessOS || c.stdlibCallAudit != nil || c.byteReaderCapability ||
		c.borrowedProcessIO != nil || c.closedPackageInit != nil ||
		c.processInput != nil || c.terminalExit != nil {
		return nil
	}
	var result *preparedBorrowedProcessArgv
	for _, key := range c.keys() {
		pkg := c.pkgs[key]
		if pkg == nil || pkg.Info == nil {
			return nil
		}
		for _, file := range pkg.Files {
			for _, spec := range file.Imports {
				binding := checkedInitImport(pkg, spec)
				if binding == nil || binding.Imported().Path() != "os" {
					continue
				}
				p := c.prepareBorrowedProcessArgv(pkg, file, spec)
				if p == nil || !p.isolatedProcessConsole() ||
					c.planBorrowedProcessIO([]*borrowedProcessBindingPlan{p.binding}, p.readyOther) == nil {
					continue
				}
				if result != nil {
					return nil
				}
				result = p
			}
		}
	}
	return result
}
