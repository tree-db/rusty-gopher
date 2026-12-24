package compiler

import "fmt"

// Join the two independent physical emission receipts only when the
// same actual local initializer function has both ordinary external
// calls and explicitly manually owned initializer rows. This does
// not select a combined profile, prepare a provider, grant an
// import/startup, or stand in for either complete existing proof.
// Call after the one actual function render has captured both
// receipts and before final asset publication.
func verifyTypedIRManualExternalInitializerEmissions(p *IRProgram) error {
    if p == nil {
        return fmt.Errorf("missing actual combined initializer emission program")
    }
    if p.manualPlan == nil || p.externalPlan == nil {
        return nil
    }
    provider := p.externalManualProvider
    if provider == nil || provider.program != p || provider.plan != p.externalPlan ||
        provider.bindings == nil || provider.bindings.Program != p ||
        provider.bindings.Graph == nil || provider.bindings.Graph.manualPlan != p.manualPlan ||
        p.manualPlan.program != p {
        return fmt.Errorf("different actual combined manual binding graph")
    }

    // The independent local initializer proof checks the entire
    // original ordered row partition and each manual/ordinary role.
    // Reuse it at most once, only if the physical receipts intersect.
    var proof *typedIRManualInitProof
    for _, f := range p.Functions {
        if f == nil {
            return fmt.Errorf("missing actual combined emitted function")
        }
        owner := p.manualInitializerOwners[f.Symbol]
        sites := provider.byCaller[f]
        if owner == nil || len(sites) == 0 {
            continue
        }
        if proof == nil {
            checked, err := verifyTypedIRManualInitializers(p)
            if err != nil {
                return err
            }
            if checked == nil || checked.bindings != provider.bindings {
                return fmt.Errorf("different actual combined initializer graph")
            }
            proof = checked
        }
        if owner.function != f || owner.bindings != provider.bindings ||
            p.Function(f.Symbol) != f || !f.InitOwner ||
            f.Package == 0 || int(f.Package) >= len(p.Packages) ||
            f.Entry != 1 || len(f.Blocks) != 2 || f.Blocks[1].ID != f.Entry {
            return fmt.Errorf("different actual combined emitted initializer owner")
        }
        pkg := p.Packages[f.Package]
        source := p.SourcePackage(f.Package)
        if pkg.InitFunction != f.Symbol || source == nil || source != pkg.Source ||
            source.Info == nil || len(pkg.InitOrder) != len(owner.rows) ||
            len(source.Info.InitOrder) != len(owner.rows) {
            return fmt.Errorf("different actual combined initializer source")
        }
        capture := owner.emission
        instructions := f.Blocks[1].Instrs
        if capture == nil || capture.owner != owner || capture.file != f.File ||
            capture.functionStart < 0 || capture.functionEnd <= capture.functionStart ||
            len(capture.boundaries) != len(instructions)+1 {
            return fmt.Errorf("missing actual combined initializer physical capture")
        }

        seen := make(map[int]bool)
        for _, site := range sites {
            if site == nil || site.program != p || site.bindings != provider.bindings ||
                site.caller != f || site.source != source || site.expression == nil ||
                site.block != f.Entry || site.index < 0 || site.index >= len(instructions) ||
                seen[site.index] {
                return fmt.Errorf("different actual combined initializer call site")
            }
            seen[site.index] = true
            // Recheck the actual external invocation, including its
            // source object, original call expression and sampled SSA
            // ABI. The instruction's mere numerical position cannot
            // serve as source custody.
            actual, err := typedIRCheckedExternalFunctionCall(provider.bindings, f,
                site.block, site.index, site.origin)
            if err != nil {
                return err
            }
            if !site.same(actual) {
                return fmt.Errorf("different actual combined initializer call binding")
            }

            // A call in the synthetic owner belongs to the ORDINARY
            // checker RHS that actually contains its exact AST node.
            // A selected manual RHS owns only its distinct invocation
            // and original destination store, never this call.
            matched := 0
            for ordinal, row := range owner.rows {
                if site.index < row.begin || site.index >= row.end {
                    continue
                }
                matched++
                if row.ordinal != ordinal || row.manualID != 0 ||
                    row.init == nil || row.init.Rhs == nil ||
                    row.init != pkg.InitOrder[ordinal] ||
                    row.init != source.Info.InitOrder[ordinal] ||
                    !typedIRMethodSiteInFrame(provider.bindings, f.Instance, row.init.Rhs, site.expression) {
                    return fmt.Errorf("external call is not in its actual ordinary initializer row")
                }
            }
            if matched != 1 {
                return fmt.Errorf("missing unique actual ordinary initializer call row")
            }

            // Both captures came from the same actual builder. Check
            // exact absolute instruction boundaries, not containment
            // in a whole function/row or a generated-text search.
            key := typedIRExternalEmissionKey{f.Symbol, site.block, site.index}
            emitted, ok := p.externalManualEmissions[key]
            start, end := capture.boundaries[site.index], capture.boundaries[site.index+1]
            if !ok || emitted.site == nil || !site.same(emitted.site) ||
                emitted.file != capture.file || emitted.start != start || emitted.end != end ||
                start < capture.functionStart || end <= start || end >= capture.functionEnd {
                return fmt.Errorf("different actual combined initializer instruction byte range")
            }
        }
    }
    return nil
}
