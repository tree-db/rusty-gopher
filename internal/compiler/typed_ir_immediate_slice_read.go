package compiler

import (
	"fmt"
	"go/types"
	"regexp"
	"strings"
)

// The prior embedded go_memory.rs is independently pinned by historical
// generated-reader proofs and other established ordinary routes. Keep it
// byte-identical. A versioned derived asset adds exactly four value-only
// accessors; a different base or any ambiguous anchor disables this fast path.
const typedIRImmediateSliceReadBaseSHA = "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
const typedIRImmediateSliceReadV1SHA = "375ad39fc1059fea7076ba17b669177f4b64c0b7c032e718cf86a11d00eb098f"

func typedIRImmediateSliceReadRuntime(base string) (string, bool) {
	if typedIRManualDigest([]byte(base)) != typedIRImmediateSliceReadBaseSHA {
		return "", false
	}
	changes := []struct{ anchor, append string }{
		{`    fn element(&self, index: usize) -> Place<T>;
`, `    // Value-only access: no projected Place or observable element identity.
    fn read_element(&self, index: usize, visit: &mut dyn FnMut(&T));
`},
		{`        self.slot.element(index, |v, i| &v[i], |v, i| &mut v[i])
    }
`, `
    fn read_element(&self, index: usize, visit: &mut dyn FnMut(&T)) {
        self.slot.location.read(&mut |v| visit(&v[index]));
    }
`},
		{`        Array::element(&self.slot, index)
    }
`, `
    fn read_element(&self, index: usize, visit: &mut dyn FnMut(&T)) {
        self.slot.location.read(&mut |v| visit(&v.0[index]));
    }
`},
		{`    pub fn get(&self, index: i64) -> T {
        self.index_place(index).load()
    }
`, `
    /// An already evaluated Go slice descriptor and index, used only at
    /// the actual value-load instruction. Never takes an address, calls
    /// generated Go code, or exposes a Rust reference. Array-backed
    /// paths keep the existing scoped Location read (including windows).
    pub fn read_value(&self, index: i64) -> T {
        let i = match usize::try_from(index) {
            Ok(i) if i < self.len => i,
            // Retain the exact ordinary invalid-place fault path, including
            // its payload and deferred access timing. Only valid reads are fast.
            _ => return self.get(index),
        };
        debug_assert!(i < self.cap);
        let mut result = None;
        self.backing
            .as_ref()
            .expect("missing slice backing")
            .read_element(self.offset + i, &mut |value| result = Some(value.clone()));
        result.expect("location read did not produce a value")
    }
`},
	}
	derived := base
	for _, change := range changes {
		if strings.Count(derived, change.anchor) != 1 {
			return "", false
		}
		derived = strings.Replace(derived, change.anchor, change.anchor+change.append, 1)
	}
	if typedIRManualDigest([]byte(derived)) != typedIRImmediateSliceReadV1SHA {
		return "", false
	}
	return derived, true
}

// One actual ordinary stock-free command emission, not a source/profile grant.
// No historical/focused/archive/shared/readable/test/stock transaction acquires
// the variant. All old nonactivating crates keep the exact prior runtime.
type typedIRImmediateSliceReadPlan struct {
	program *IRProgram
	runtime string
	used    int
	rangeRuntime string // derived only from exact landed direct-read asset
	rangeUsed int
}

func newTypedIRImmediateSliceReadPlan(e irRustEmitter) *typedIRImmediateSliceReadPlan {
	p := e.p
	if p == nil || p.Compiler == nil || p.Entry == 0 || len(p.Packages) < 2 || e.readableLocals ||
		p.readableModulePlan != nil || p.archiveSource != nil || p.pureSDKDiagnostic != nil ||
		p.TestingPackage != nil || p.TestingType != nil || len(p.TestRoots) != 0 ||
		p.manualPlan != nil || p.externalPlan != nil || p.externalManualProvider != nil ||
		p.externalValueStartup != nil || p.externalValueEmission != nil || len(p.externalManualEmissions) != 0 ||
		p.dependencyCapsuleInput != nil || p.dependencyCapsuleProgram != nil || p.capsuleProgress != nil ||
		p.ownedV7 != nil || p.archiveDisposableTerminal != nil || p.archiveStartupPreview != nil ||
		p.manualResourcePlan != nil || p.manualOrdinaryResources != nil || p.manualLocalResourcePlan != nil ||
		p.manualLocalResourceSource != nil || len(p.manualBodies) != 0 || len(p.manualInitializers) != 0 ||
		p.manualUnsafeRegions != nil || p.selectedSourceDispositions != nil || p.selectedSourceModules != nil || p.selectedSourceUse != nil ||
		p.localSourceDisposition != nil || p.selectedSubsetUse != nil || p.selectedSubsetEndian != nil ||
		p.privateInitializerPartition != nil || p.privateBoundedValueAppend != nil ||
		p.privateBoundedValueAppendPhases != nil || p.boundedSpreadAppend != nil ||
		e.sharedPointers != nil || e.frozenArrays != nil || e.sharedScalarArrays != nil ||
		e.recoverPlan != nil || e.negativeShift != nil || e.fmtRecovery != nil ||
		e.recursiveSlices != nil || e.recursiveCallables != nil || e.complexScalars ||
		e.ordinaryResource != nil {
		return nil
	}
	for _, pkg := range p.Packages[1:] {
		if pkg.Source == nil || pkg.Source.Type == nil {
			return nil
		}
		for _, dep := range pkg.Source.Type.Imports() {
			if p.packageIDs[dep] == 0 {
				return nil
			}
		}
	}
	// The first variant is serial. Also reject real channel/thread ops
	// even when they require no shared-pointer runtime transaction.
	for _, f := range p.Functions {
		if f == nil { return nil }
		for _, block := range f.Blocks {
			for _, i := range block.Instrs {
				switch i.Op {
				case IRGo, IRGoMethod, IRGoClosure, IRGoIndirect, IRChanSend, IRChanRecv,
					IRSelectReady, IRSelectChoose, IRSelectDeadlock, IRSelectCommit:
					return nil
				}
			}
		}
	}
	runtime, ok := typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok {
		return nil
	}
	rangeRuntime,_:=typedIRImmediateSliceRangeReadRuntime(runtime)
	return &typedIRImmediateSliceReadPlan{program: p, runtime: runtime, rangeRuntime:rangeRuntime}
}

// The ordinary memory owner must already have successfully emitted the
// exact prior place load. No source producer is re-evaluated or reordered,
// and neither Store/Address/MapLookup nor nominal/shared slices qualify.
func (e irRustEmitter) memoryImmediateSliceRead(i IRInstr, legacy string) (string, bool) {
	plan := e.immediateSliceReads
	if plan == nil || plan.program != e.p || e.fn == nil || e.sharedPointers != nil ||
		e.ordinaryRegion || e.recoverPlan != nil || e.fn.RangeDeferOwner != 0 ||
		i.Op != IRLoad || len(i.Inputs) != 0 || len(i.Results) != 1 || len(i.Places) != 1 {
		return "", false
	}
	id := i.Places[0]
	if id == 0 || int(id) >= len(e.fn.Places) {
		return "", false
	}
	p := e.fn.Places[id]
	if p.ID != id || p.Kind != IRPlaceIndex || p.Parent != 0 || p.Base == 0 ||
		p.Index == 0 || p.Symbol != 0 || len(p.Field) != 0 {
		return "", false
	}
	baseID, ok := e.memoryValueType(p.Base)
	resultID, resultOK := e.memoryValueType(i.Results[0])
	base, baseOK := e.memoryShape(baseID)
	if !ok || !resultOK || !baseOK || base.ID != baseID || base.Kind != IRTypeSlice ||
		p.Type != base.Elem || resultID != p.Type || i.Type != p.Type {
		return "", false
	}
	if _, ok := base.Go.(*types.Slice); !ok {
		return "", false
	}
	index, err := e.memoryIndex(p.Index)
	if err != nil {
		return "", false
	}
	old := "(" + e.value(p.Base) + ").index_place(" + index + ")"
	if legacy != "(" + old + ").load()" || e.functionHasDefer() {
		return "", false
	}
	plan.used++
	return "crate::go_memory::Slice::read_value(&(" + e.value(p.Base) + "), " + index + ")", true
}

// Count actual final code rows, rather than a bare substring which could
// occur in an original Go string literal. A lost or extra emitted read
// refuses before publication; no selected runtime is inferred from names.
var typedIRImmediateSliceReadRow = regexp.MustCompile(`(?m)^t_[0-9]+ = crate::go_memory::Slice::read_value\(&\(t_[0-9]+\), i64::try_from\(t_[0-9]+\.clone\(\)\).unwrap_or\(-1\)\);$`)

func (s *typedIRImmediateSliceReadPlan) finish(out map[string][]byte) error {
	if s == nil {
		return nil
	}
	actual,actualRange := 0,0
	for path, body := range out {
		if strings.HasSuffix(path, ".rs") && path != "src/go_memory.rs" {
			actual += len(typedIRImmediateSliceReadRow.FindAllIndex(body, -1))
			actualRange += len(typedIRImmediateSliceRangeReadRow.FindAllIndex(body,-1))
		}
	}
	if actual != s.used || actualRange!=s.rangeUsed || string(out["src/go_memory.rs"]) != genericMemoryRuntime {
		return fmt.Errorf("different final immediate slice read/runtime custody")
	}
	if actualRange!=0{
		if typedIRManualDigest([]byte(s.rangeRuntime))!=typedIRImmediateSliceRangeReadV1SHA{
			return fmt.Errorf("changed versioned immediate slice range runtime")
		}
		out["src/go_memory.rs"]=[]byte(s.rangeRuntime)
	}else if actual != 0 {
		if typedIRManualDigest([]byte(s.runtime)) != typedIRImmediateSliceReadV1SHA {
			return fmt.Errorf("changed versioned immediate slice read runtime")
		}
		out["src/go_memory.rs"] = []byte(s.runtime)
	}
	return nil
}
