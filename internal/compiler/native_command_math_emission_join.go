package compiler

import (
	"bytes"
	"go/ast"
	"path/filepath"
	"strings"
)

// The same pending IO object is already shared by other prospective
// owners. Attach the actual E packet and scratch receipt once, only before
// committing any production owner. A partial graph cannot install math.
func (r *preparedNativeCommandIOCommit) finishMathPacket(c *Compiler, packet *ordinaryVMCallEmission,
	scratch *ordinaryAnyScratchPlan,
) bool {
	if r == nil || c == nil || c.closedPackageInit != nil || r.prepare == nil ||
		r.prepare.compiler != c || r.prepare.math == nil || r.mathExp == nil ||
		r.mathCopysign != nil || r.mathSupplemental != nil || r.prepare.math.copysign == nil ||
		r.init == nil || r.retained == nil {
		return false
	}
	value := r.prepare.math.copysign.beforeInit(c, r.init, r.retained, packet, scratch)
	if value == nil {
		return false
	}
	r.mathCopysign = value
	return true
}

// The complete command coordinator calls this only after installing the
// exact same early process, init, stock IEEE provider and retained graph.
// Producing this token does not install an alternative CPU mode.
func (r *preparedNativeCommandIOCommit) prepareInstalledMathEmission(c *Compiler) bool {
	if r == nil || c == nil || c.nativeCommandMathIO != r ||
		r.prepare == nil || r.prepare.math == nil || r.mathExp == nil ||
		r.retained == nil || r.retained.pkg == nil || c.nativeCommandExp != nil ||
		c.nativeRetainedCopysign != nil || r.mathSupplemental != nil || r.mathCopysign == nil ||
		r.mathCopysign.prepared != r.prepare.math.copysign ||
		c.ordinaryRetainedOptions[r.retained.pkg.Type] != r.retained ||
		!r.prepare.math.scalars.installed(c) ||
		c.nativeStockIEEE.stock != r.mathExp.stock || c.nativeStockIEEE.goRoot != c.heapGoRoot {
		return false
	}
	out, ok := r.mathStartupRust(c)
	if !ok || out == nil || out.plan != r.mathExp {
		return false
	}
	copy := r.mathCopysign.afterInit(c)
	supplemental := r.prepare.math.supplemental.afterStartup(c, r, out)
	if copy == nil || supplemental == nil {
		return false
	}
	c.nativeCommandExp, c.nativeRetainedCopysign = out, copy
	r.mathSupplemental = supplemental
	return true
}

func (r *preparedNativeCommandIOCommit) ownsInstalledMath(c *Compiler, p *Package, f *ast.File, im *ast.ImportSpec) bool {
	if r == nil || c == nil || c.nativeCommandMathIO != r || r.prepare == nil ||
		r.prepare.math == nil || r.mathExp == nil || c.nativeCommandExp == nil ||
		c.nativeCommandExp.plan != r.mathExp || r.init != c.closedPackageInit ||
		r.mathSupplemental == nil || r.mathCopysign == nil || c.nativeRetainedCopysign == nil ||
		c.nativeRetainedCopysign.preparedNativeRetainedCopysignCommit != r.mathCopysign ||
		r.prepare.math.supplemental.current(c) != r.mathSupplemental ||
		r.retained == nil || r.retained.pkg == nil ||
		c.ordinaryRetainedOptions[r.retained.pkg.Type] != r.retained ||
		r.retained.numeric != r.prepare.math.numeric || p == nil || p.Info == nil {
		return false
	}
	q := r.prepare.math
	row := q.specs[im]
	return q.compiler == c && q.scalars.installed(c) && q.eager.exp.compatible(c) &&
		row.pkg == p && row.file == f && row.binding != nil && checkedInitImport(p, im) == row.binding
}

// The original pinned CPU observation happens before every checker-owned
// package initializer, not when a later numeric callback is first used.
func (c *Compiler) emitNativeCommandMathStartup(top *strings.Builder) {
	if c.nativeCommandMathIO == nil {
		return
	}
	r, q := c.nativeCommandMathIO, c.nativeCommandExp
	if q == nil || r.prepare == nil || r.prepare.math == nil || q.plan != r.mathExp || r.init != c.closedPackageInit ||
		q.startup == "" || r.mathSupplemental == nil || r.mathCopysign == nil ||
		c.nativeRetainedCopysign == nil || c.nativeRetainedCopysign.preparedNativeRetainedCopysignCommit != r.mathCopysign ||
		!r.prepare.math.matchesStartup(c, r.init, r.mathExp, r.retained) {
		fail(closedPackageInitFeature, "native math lost its exact first initializer observation")
	}
	top.WriteString(q.startup)
}

// Existing qualified direct/retained math owners may already emit the
// common IEEE, Log and Exp bytes. Retain the exact same production module
// only once, reject a conflicting or test-only leaf, never overwrite it.
func (c *Compiler) emitNativeCommandMathRuntime(top *strings.Builder) {
	if c.nativeCommandMathIO == nil {
		return
	}
	r, q := c.nativeCommandMathIO, c.nativeCommandExp
	if q == nil || q.plan != r.mathExp || r.init != c.closedPackageInit ||
		r.mathSupplemental == nil || r.mathCopysign == nil || c.nativeRetainedCopysign == nil ||
		c.nativeRetainedCopysign.preparedNativeRetainedCopysignCommit != r.mathCopysign ||
		!c.floatProduction || len(q.leaves) == 0 {
		fail(closedPackageInitFeature, "native math runtime lacks its actual emitted production owner")
	}
	seen := map[string]bool{}
	add := func(leaf nativeCommandExpRuntimeLeaf) {
		name := strings.TrimSuffix(filepath.Base(leaf.path), ".rs")
		if name == "" || leaf.path != "src/"+name+".rs" ||
			leaf.declaration != "mod "+name+";\n" || len(leaf.source) == 0 || seen[leaf.path] {
			fail(closedPackageInitFeature, "native math runtime leaf identity changed")
		}
		seen[leaf.path] = true
		lines := strings.Split(top.String(), "\n")
		count, testOnly := 0, false
		for i, line := range lines {
			if line == "mod "+name+";" || line == "pub mod "+name+";" {
				count++
				testOnly = testOnly || i > 0 && strings.HasPrefix(lines[i-1], "#[cfg(")
			}
		}
		if previous := c.files[leaf.path]; previous != nil {
			if !bytes.Equal(previous, leaf.source) || count != 1 || testOnly {
				fail(closedPackageInitFeature, "native math runtime has a different or inactive provider")
			}
			return
		}
		if count != 0 {
			fail(closedPackageInitFeature, "native math runtime declaration lacks its exact leaf")
		}
		c.files[leaf.path] = leaf.source
		top.WriteString(leaf.declaration)
	}
	for _, leaf := range q.leaves {
		add(leaf)
	}
	more, notices, ok := r.mathSupplemental.leaves(c)
	if !ok {
		fail(closedPackageInitFeature, "native command math lost a supplemental production source")
	}
	for _, leaf := range more {
		add(leaf)
	}
	for path, notice := range notices {
		if len(notice) == 0 || c.files[path] != nil && !bytes.Equal(c.files[path], notice) {
			fail(closedPackageInitFeature, "native command math has a conflicting license notice")
		}
		c.files[path] = notice
	}
}
