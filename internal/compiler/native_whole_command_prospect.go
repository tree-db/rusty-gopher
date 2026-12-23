package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Prepare real numeric providers from the selected command graph. No
// package, function or filename spelling selects a producer. The actual
// checked binary dispatcher, recursive comparison, and Writer family all
// have to come from the same typed package as the BigInt origins.
func (c *Compiler) prepareWholeCommandNumericProspect(order []*Package) (
	*preparedNativeCommandNumbers, *nativeBigIntOwnershipRejection,
) {
	owners := nativeBigIntOwners{
		payloads: make(map[*Package]*ordinaryAnyPayloadInstall),
		binary:   make(map[*types.Func]*ordinaryBinaryAnyPlan),
	}
	var captured *ast.ImportSpec
	var core *Package
	for _, p := range order {
		for _, f := range p.Files {
			for _, im := range f.Imports {
				bind := checkedInitImport(p, im)
				if bind == nil || bind.Imported() == nil {
					continue
				}
				ptr := stockBigIntPointer(bind.Imported())
				if ptr == nil {
					continue
				}
				if captured == nil {
					captured = im
				}
				ready := c.prepareOrdinaryAnyPayloads(p, ptr, true)
				if ready == nil || owners.payloads[p] != nil &&
					!types.Identical(owners.payloads[p].roles.bigInt, ready.roles.bigInt) {
					return nil, &nativeBigIntOwnershipRejection{im, "native numerical carrier is not canonical for the selected import"}
				}
				owners.payloads[p] = ready
			}
		}
	}
	if captured == nil {
		return nil, nil // different whole-dependency command
	}
	for _, p := range order {
		payload := owners.payloads[p]
		if payload == nil {
			continue
		}
		var ordinary []*ast.FuncDecl
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				if f, ok := raw.(*ast.FuncDecl); ok && f.Recv == nil && f.Body != nil {
					ordinary = append(ordinary, f)
				}
			}
		}
		for _, f := range ordinary {
			binary := c.prepareOrdinaryBinaryAny(p, f, payload.roles)
			if binary == nil {
				continue
			}
			for _, consumer := range ordinary {
				ready := c.prepareOrdinaryAnySortedKeyAssertions(binary, consumer)
				if ready == nil {
					continue
				}
				if core != nil {
					return nil, &nativeBigIntOwnershipRejection{consumer, "multiple owned numerical dispatcher/consumer pairs"}
				}
				core, owners.binary[ready.fn] = p, ready
			}
		}
	}
	if core == nil {
		return nil, &nativeBigIntOwnershipRejection{captured, "native Int provider lacks its true closed binary and comparison value consumers"}
	}
	for p, ready := range owners.payloads {
		if p != core {
			ready.roles.binary32 = false
		}
	}
	for _, f := range core.Files {
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.GenDecl)
			if d == nil || d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				entry, _ := spec.(*ast.TypeSpec)
				if entry == nil {
					continue
				}
				obj, _ := core.Info.Defs[entry.Name].(*types.TypeName)
				if obj == nil || obj.IsAlias() {
					continue
				}
				named, _ := obj.Type().(*types.Named)
				if named == nil || named.Obj().Pkg() != core.Type {
					continue
				}
				writer := planClosedEncoderWriter(core, named)
				if writer == nil {
					continue
				}
				if owners.writer != nil {
					return nil, &nativeBigIntOwnershipRejection{entry, "multiple real Encoder Writer owners for the native Int provider"}
				}
				owners.writer = writer
			}
		}
	}
	if owners.writer == nil {
		return nil, &nativeBigIntOwnershipRejection{captured, "native Int provider lacks the original closed Encoder Writer shape"}
	}
	return c.prepareNativeCommandNumbers(order, owners, c.heapGoRoot)
}

// Used only by an explicit whole-dependency command, never by the default
// frontend. This executes the actual selected graph's startup validation with
// ready native numerical code. It must not pass a merely prospective Writer
// or retained data owner through emit, even when its import checks succeeded.
func (c *Compiler) checkWholeNativeCommandFirstGate(order []*Package, command *Package, tests string,
	profileOK func() bool, process *preparedBorrowedProcessArgv,
) {
	if c.externalSource == nil || c.externalSource.whole == nil || process == nil ||
		process.entry == nil || process.entry.call == nil || c.heapProfileName != heapMode || !c.wallCalendarUTCProfile || tests != "omit" {
		return
	}
	numbers, hold := c.prepareWholeCommandNumericProspect(order)
	if hold != nil {
		if hold.where != nil {
			c.bad(hold.where.Pos(), closedPackageInitFeature, hold.detail)
		}
		c.bad(process.entry.call.Pos(), closedPackageInitFeature, hold.detail)
	}
	if numbers == nil {
		return
	}
	own := &preparedNativeCommandIO{
		compiler: c, argv: process, context: c.prepareNativeCommandContext(command, order, tests),
		// The native numeric prospect already owns the real scratch sinks.
		// A direct ParseFloat still needs its separate E ticket; nil does not
		// certify that call. An unchecked peer file must remain a refusal.
		strconvProspect: c.prepareNativeStartupStrconvProspect(order, numbers.native, nil, c.prepareNativeObservedAtoi(order)),
		bytesProspect:   c.prepareNativeStartupBufferMarshal(numbers.corePkg, numbers.native.writerShape),
		encoderFmtProspect: c.prepareNativeEncoderFallbackFmtProspect(order, numbers.native.writerShape),
		encoderIOProspect:  c.prepareNativeEncoderIOProspect(numbers.corePkg, numbers.native.writerShape),
		// This first-gate diagnostic borrows only the already checked
		// Writer shape. Final emission still needs the completed D ticket.
		builderProspect: c.prepareNativeStartupBuilderProspect(order, numbers.native.writerShape),
	}
	own.encoderSortProspect = c.prepareNativeEncoderSortProspect(own.encoderFmtProspect)
	own.reflectProspect = c.prepareNativePathReflectProspect(numbers.corePkg)
	own.vmSortProspect = c.prepareNativeVMSortProspect(numbers.corePkg)
	own.coreJSONProspect = c.prepareNativeCoreJSONProspect(numbers.corePkg)
	own.coreRegexpFmtProspect = c.prepareNativeCoreRegexpFmtProspect(numbers.corePkg)
	var refused checkedStartupImportRefusal
	checked := c.planExplicitScalarInitWithNativeCommandIO(order, tests, profileOK, &refused, process, numbers.native, own)
	if refused.pos.IsValid() {
		var early *preparedNativeEarlyCPUOrigin
		if refused.path == "math" {
			early = c.prepareNativeEarlyCPUOrigin(process, order, tests)
		}
		c.bad(refused.pos, closedPackageInitFeature,
			"after the prospective native Int writer, checked startup in "+refused.pkg+" still lacks the exact binding contract for "+refused.path+
				c.describeNativeStockMathRefusal(order, refused, early))
	}
	if checked == nil {
		c.bad(process.entry.call.Pos(), closedPackageInitFeature, "after the prospective native Int writer, the unchanged whole command still lacks a complete checked initializer/effect graph")
	}
	c.bad(process.entry.call.Pos(), closedPackageInitFeature, "startup contracts matched; the whole command still needs its actual final Writer panic, live Decoder and retained data owner commits")
}
