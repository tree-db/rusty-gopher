package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
)

// The stock Linux runtime reads the first inherited GODEBUG before any Go
// initialization. The numerical mode may not obtain it from translation's
// process, from the delayed os.Environ closure, or on a first math invocation.
type preparedNativeEarlyCPUSnapshot struct {
	compiler *Compiler
	process  *preparedBorrowedProcessCommit
	init     *closedPackageInitPlan
	origin   *preparedNativeEarlyCPUOrigin
	entry    *preparedProcessEntry
	order    []*Package
	goRoot   string
}

func pinnedNativeEarlyCPUBootstrap(goRoot string) bool {
	const size = 240698
	const digest = "b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"
	if goRoot == "" || !filepath.IsAbs(goRoot) || filepath.Clean(goRoot) != goRoot {
		return false
	}
	p := filepath.Join(goRoot, "src", "runtime", "proc.go")
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() != size {
		return false
	}
	physical, err := filepath.EvalSymlinks(p)
	if err != nil || physical != p {
		return false
	}
	body, err := os.ReadFile(p)
	if err != nil || len(body) != size {
		return false
	}
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:]) == digest
}

// This token witnesses the raw early process origin and one selected
// package order, not any retained math call or already emitted startup.
// Only finish can construct the later checked install parameter.
type preparedNativeEarlyCPUOrigin struct {
	compiler *Compiler
	argv     *preparedBorrowedProcessArgv
	entry    *preparedProcessEntry
	order    []*Package
	goRoot   string
}

func (c *Compiler) prepareNativeEarlyCPUOrigin(argv *preparedBorrowedProcessArgv,
	order []*Package, tests string) *preparedNativeEarlyCPUOrigin {
	if c == nil || tests != "omit" || c.closedPackageInit != nil ||
		!c.checkPreparedBorrowedProcessArgvBeforeInit(argv) ||
		!nativeEarlyCPUSelectedOrder(c, argv.entry, order) ||
		!pinnedNativeEarlyCPUBootstrap(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeEarlyCPUOrigin{
		compiler: c, argv: argv, entry: argv.entry, order: slices.Clone(order), goRoot: c.heapGoRoot,
	}
}

func (q *preparedNativeEarlyCPUOrigin) matches(c *Compiler) bool {
	return q != nil && c != nil && q.compiler == c && q.goRoot != "" && q.goRoot == c.heapGoRoot &&
		c.closedPackageInit == nil && q.argv != nil && q.entry == q.argv.entry &&
		c.checkPreparedBorrowedProcessArgvBeforeInit(q.argv) &&
		nativeEarlyCPUSelectedOrder(c, q.entry, q.order)
}

func (q *preparedNativeEarlyCPUOrigin) finish(c *Compiler, process *preparedBorrowedProcessCommit,
	init *closedPackageInitPlan) *preparedNativeEarlyCPUSnapshot {
	if !q.matches(c) || process == nil || process.argv != q.argv || process.io == nil ||
		!c.checkPreparedBorrowedProcessArgv(q.argv, init) ||
		!nativeEarlyCPUStartupOrder(c, init, q.entry, q.order) ||
		!pinnedNativeEarlyCPUBootstrap(q.goRoot) {
		return nil
	}
	return &preparedNativeEarlyCPUSnapshot{
		compiler: c, process: process, init: init, entry: q.entry, origin: q,
		order: slices.Clone(q.order), goRoot: q.goRoot,
	}
}

func (c *Compiler) prepareNativeEarlyCPUSnapshot(process *preparedBorrowedProcessCommit,
	init *closedPackageInitPlan, order []*Package, tests string) *preparedNativeEarlyCPUSnapshot {
	if process == nil {
		return nil
	}
	return c.prepareNativeEarlyCPUOrigin(process.argv, order, tests).finish(c, process, init)
}

func nativeEarlyCPUSelectedOrder(c *Compiler, entry *preparedProcessEntry, order []*Package) bool {
	if c == nil || entry == nil || entry.root == nil || len(order) == 0 ||
		len(order) != len(c.pkgs) || order[len(order)-1] != entry.root ||
		!entry.exclusiveInvocation(c) {
		return false
	}
	members := make(map[*Package]bool, len(order))
	for _, p := range order {
		if p == nil || p.Info == nil || p.Type == nil || members[p] ||
			c.pkgs[p.ImportPath] != p || c.testOnly[p.ImportPath] || p.ForTest != "" {
			return false
		}
		members[p] = true
	}
	reachable := make(map[*Package]bool, len(order))
	var visit func(*Package)
	visit = func(p *Package) {
		if reachable[p] {
			return
		}
		reachable[p] = true
		for _, imported := range p.Type.Imports() {
			if dep := c.selectedInitPackage(imported); dep != nil && members[dep] {
				visit(dep)
			}
		}
	}
	visit(entry.root)
	if len(reachable) != len(order) {
		return false
	}
	seen := make(map[*Package]bool, len(order))
	for _, p := range order {
		for _, imported := range p.Type.Imports() {
			if dep := c.selectedInitPackage(imported); dep != nil && !seen[dep] {
				return false
			}
		}
		seen[p] = true
	}
	return slices.Equal(order, c.closedInitPackageOrder(entry.root))
}

func nativeEarlyCPUStartupOrder(c *Compiler, init *closedPackageInitPlan,
	entry *preparedProcessEntry, order []*Package) bool {
	if init == nil || init.stockTestOnly || len(order) != len(init.units) ||
		!nativeEarlyCPUSelectedOrder(c, entry, order) {
		return false
	}
	for i, p := range order {
		if p != init.units[i].pkg {
			return false
		}
	}
	return true
}

// Keep this at the first slot of __rg_init_closed_package, before the
// ordinary units and all substituted eager providers. Only the one complete
// installed command graph may request this fragment. The numerical consumer
// must pass the bytes to its checked mode constructor once at this slot; this
// source does not approve that constructor, any process option, or any import.
type earlyCPUSnapshotRust struct {
	module, declaration, capture, rawBytes string
	source                                []byte
}

func (q *preparedNativeEarlyCPUSnapshot) startupRust(c *Compiler) (earlyCPUSnapshotRust, bool) {
	if q == nil || c == nil || q.compiler != c || q.init != c.closedPackageInit ||
		q.goRoot == "" || q.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		q.process == nil || q.process.argv == nil || q.process.io == nil || q.process.io != c.borrowedProcessIO ||
		q.origin == nil || q.origin.compiler != c || q.origin.argv != q.process.argv ||
		q.origin.goRoot != q.goRoot || q.origin.entry != q.entry || !slices.Equal(q.origin.order, q.order) ||
		q.process.argv.entry != q.entry || c.processInput != q.process.argv.input ||
		c.terminalExit != q.process.argv.terminal ||
		!nativeEarlyCPUStartupOrder(c, q.init, q.entry, q.order) {
		return earlyCPUSnapshotRust{}, false
	}
	return earlyCPUSnapshotRust{
		module: "src/go_early_cpu_env.rs", declaration: "mod go_early_cpu_env;\n",
		capture: "let _rg_native_cpu_environment = crate::go_early_cpu_env::Snapshot::capture();\n",
		rawBytes: "_rg_native_cpu_environment.raw()",
		source: []byte(nativeEarlyCPUSnapshotRuntime),
	}, true
}

// The supported generated process uses GNU libc's initial getenv value,
// first matching the ASCII key in the inherited environment. OS strings are
// retained as raw Unix bytes, and missing and empty are identical to Go here.
const nativeEarlyCPUSnapshotRuntime = `#[cfg(not(all(target_os = "linux", target_arch = "x86_64", target_env = "gnu")))]
compile_error!("Go early CPU environment snapshot requires x86_64 GNU/Linux");

use std::ffi::OsString;
use std::os::unix::ffi::OsStrExt;

pub(crate) struct Snapshot(Option<OsString>);

impl Snapshot {
    pub(crate) fn capture() -> Self {
        Self(std::env::var_os("GODEBUG"))
    }

    pub(crate) fn raw(&self) -> &[u8] {
        match &self.0 {
            Some(value) => value.as_os_str().as_bytes(),
            None => &[],
        }
    }
}
`
