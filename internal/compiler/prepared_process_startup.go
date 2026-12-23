package compiler

import (
	"go/ast"
	"go/types"
)

// Process handles use unbuffered native files. Do not mix them with the
// existing Rust console adapters, whose buffering can change byte order
// even in a single-threaded program. Count complete typed source uses;
// a dead-looking statement or a same-spelled local function is not a
// reason to admit a stock implicit console sink. Explicit formatting to a
// typed writer is separate. The startup plan still checks all imports
// and its original single-thread rule.
func (p *preparedBorrowedProcessArgv) isolatedProcessConsole() bool {
	if p == nil || p.compiler == nil || p.binding == nil || p.binding.binding == nil {
		return false
	}
	known := map[*ast.Ident]bool{}
	for sel, role := range p.binding.binding.sites {
		if role == processOSStdout || role == processOSStderr {
			known[sel.Sel] = true
		}
	}
	for _, pkg := range p.compiler.pkgs {
		if pkg == nil || pkg.Info == nil {
			return false
		}
		for id, obj := range pkg.Info.Uses {
			if obj == nil {
				continue
			}
			if builtin, ok := obj.(*types.Builtin); ok && (builtin.Name() == "print" || builtin.Name() == "println") {
				return false
			}
			origin := obj.Pkg()
			if origin == nil {
				continue
			}
			switch origin.Path() {
			case "fmt":
				if origin.Scope().Lookup(obj.Name()) == obj {
					switch obj.Name() {
					case "Print", "Printf", "Println":
						return false
					}
				}
			case "log", "log/slog":
				return false
			case "os":
				if (processOSRoleMatches(origin, obj, processOSStdout) ||
					processOSRoleMatches(origin, obj, processOSStderr)) && !known[id] {
					return false
				}
			}
		}
	}
	return true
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
