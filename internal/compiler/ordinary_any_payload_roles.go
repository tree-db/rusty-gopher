package compiler

import (
	"go/ast"
	"go/types"
)

type ordinaryAnyPayloadRoles struct {
	binary32  bool
	bigInt    types.Type
	vmCallArm *ast.CaseClause
	pull      *ordinaryOwnedPullProtocol
}

func (c *Compiler) eligibleOrdinaryAnyDataPackage(p *Package) bool {
	return p != nil && p.Type != nil && p.ForTest == "" && c.pkgs[p.ImportPath] == p &&
		!c.testOnly[p.ImportPath] && !c.recursiveScalarAny && c.sealedNominal == nil
}

func (c *Compiler) hasOrdinaryAnyDataRole(p *Package) bool {
	return c.eligibleOrdinaryAnyDataPackage(p) &&
		c.ordinaryAnyPackages[p.Type] && c.ordinaryAnyCollectionPackages[p.Type]
}

// A prepared representation alone is not a data producer authorization.
// Production callers need the separate whole-graph check for this same
// package and must install its ordinary collection ABI together with this
// ticket only after the last other fallible check.
type ordinaryAnyPayloadInstall struct {
	pkg   *Package
	roles ordinaryAnyPayloadRoles
}

func (c *Compiler) prepareOrdinaryAnyPayloads(p *Package, ptr types.Type, binary32 bool) *ordinaryAnyPayloadInstall {
	if !c.eligibleOrdinaryAnyDataPackage(p) {
		return nil
	}
	prepared := &ordinaryAnyPayloadInstall{pkg: p, roles: ordinaryAnyPayloadRoles{binary32: binary32}}
	if ptr != nil {
		prepared.roles.bigInt = exactOrdinaryAnyBigIntPointer(p, ptr)
		if prepared.roles.bigInt == nil {
			return nil
		}
	}
	return prepared
}

// The graph coordinator owns the single commit boundary. This method only
// installs already checked carrier metadata; it does not authorize D's
// ordinary Any role or start a supplier runtime on its own.
func (c *Compiler) commitOrdinaryAnyPayloads(p *ordinaryAnyPayloadInstall) {
	if p.roles.binary32 {
		if c.ordinaryAnyBinary32Payloads == nil {
			c.ordinaryAnyBinary32Payloads = make(map[*types.Package]bool)
		}
		c.ordinaryAnyBinary32Payloads[p.pkg.Type] = true
	}
	if p.roles.bigInt != nil {
		if c.ordinaryAnyBigIntPayloads == nil {
			c.ordinaryAnyBigIntPayloads = make(map[*types.Package]types.Type)
		}
		c.ordinaryAnyBigIntPayloads[p.pkg.Type] = p.roles.bigInt
	}
}

// Called by the accepted, closed production data plan, not a switch-name
// heuristic. The payload holds one exact Go binary32 value, never a promoted
// binary64 value. Arithmetic still goes through the existing float emitter.
func (c *Compiler) bindOrdinaryAnyBinary32(p *Package) bool {
	if !c.hasOrdinaryAnyDataRole(p) {
		return false
	}
	c.commitOrdinaryAnyPayloads(c.prepareOrdinaryAnyPayloads(p, nil, true))
	return true
}

func (c *Compiler) ordinaryAnyPayloadRoles(p *types.Package) ordinaryAnyPayloadRoles {
	return ordinaryAnyPayloadRoles{
		binary32: c.ordinaryAnyBinary32Payloads[p],
		bigInt:   c.ordinaryAnyBigIntPayloads[p],
	}
}

func (r ordinaryAnyPayloadRoles) tag(t types.Type) string {
	if t == nil {
		return ""
	}
	if r.binary32 && types.Identical(t, types.Typ[types.Float32]) {
		return "Float32"
	}
	if r.bigInt != nil && types.Identical(t, r.bigInt) {
		return "BigInt"
	}
	return ""
}

func (e Emitter) ordinaryAnyDataPayloadTag(t types.Type) string {
	if tag := ordinaryAnyDataTag(t); tag != "" {
		return tag
	}
	return e.c.ordinaryAnyPayloadRoles(e.p.Type).tag(t)
}
