package compiler

// A private original-Example source/IR root proof. This is not a public
// test or command mode and cannot emit a crate. In particular, the
// synthetic Go test-main cannot issue testing or startup authority.
import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/doc"
    "go/types"
    "os"
    "path/filepath"
    "strings"
)

const typedIRExampleSourceProofMode = "private-ordered-example-source-proof"

// Go1.26.3 reports no effective GOENV filename if the captured
// subprocess explicitly requested GOENV=off. An absent, duplicate or
// differently configured process setting cannot prove disabled config.
func typedIRExampleGOENVDisabled(env []string, effective string) bool {
    if effective != "" { return false }
    count := 0
    for _, assignment := range env {
        if strings.HasPrefix(assignment,"GOENV=") {
            if assignment != "GOENV=off" { return false }
            count++
        }
    }
    return count == 1
}

type typedIRExampleSourceRoot struct {
    program *IRProgram
    selection *typedIRTestSelection
    metadataID string
    owner *Package
    object *types.Func
    decl *ast.FuncDecl
    astFile *ast.File
    pkg IRPackageID
    file IRFileID
    name, physical, expected string
    source [32]byte
    bindings *typedIRInstanceBindings
    instance IRInstanceID
    symbol IRSymbolID
}

func typedIRExampleRootScope(p *IRProgram) bool {
    return p != nil && p.Compiler != nil && p.Entry == 0 && len(p.Packages) > 1 && len(p.Files) > 1 &&
        p.StockProfile != nil && p.StockProfile.GoVersion == "go1.26.3" &&
        p.StockProfile.GoOS == "linux" && p.StockProfile.GoArch == "amd64" &&
        p.StockProfile.GoAMD64 == "v1" && p.StockProfile.GoFlags == "" && p.StockProfile.GoExperiment == "" &&
        len(p.TestRoots) == 0 && p.TestingPackage == nil && p.TestingType == nil &&
        p.TestingGoVersion == "" && p.TestingGoRoot == "" && len(p.TestingProfile) == 0 &&
        p.archiveSource == nil && p.archiveDisposableTerminal == nil && p.archiveStartupPreview == nil &&
        p.ownedV7 == nil && p.pureSDKDiagnostic == nil && p.manualPlan == nil &&
        p.selectedSourceDispositions == nil && p.selectedSourceModules == nil &&
        p.localSourceDisposition == nil && p.privateInitializerPartition == nil &&
        p.manualOrdinaryResources == nil && p.manualResourcePlan == nil &&
        p.manualLocalResourceSource == nil && p.manualLocalResourcePlan == nil &&
        p.externalPlan == nil && p.externalValueStartup == nil && p.dependencyCapsuleInput == nil &&
        !p.constantEarlyReturnExplicitAppend && p.Compiler.heapProfileName == "" &&
        !p.Compiler.typedIRReadableLocals && !p.Compiler.typedIRReadableModules
}

func typedIRExampleZeroSignature(sig *types.Signature) bool {
    return sig != nil && sig.Recv() == nil && !sig.Variadic() &&
        sig.Params().Len() == 0 && sig.Results().Len() == 0 &&
        typedIRParamLen(sig.TypeParams()) == 0 && typedIRParamLen(sig.RecvTypeParams()) == 0
}

func typedIRFindExampleSourceRoot(p *IRProgram, selection *typedIRTestSelection) (*typedIRExampleSourceRoot, error) {
    if !typedIRExampleRootScope(p) || !p.exampleSourceProofMode || selection == nil || len(selection.roots) != 2 {
        return nil, fmt.Errorf("private Example requires original external test selection")
    }
    if err := p.checkSourceSnapshot(); err != nil { return nil, err }
    // Start with one selected external _test.go and no same-package test
    // files. A normal selected dependency may contain its own *unselected*
    // test files. Neither its tests nor the synthetic test-main is retained.
    base, ext := selection.roots[0], selection.roots[1]
    row, ok := selection.source[base]
    external, ok2 := selection.source[ext]
    if !ok || !ok2 || base != selection.base || row.ForTest != "" || row.Name == "main" ||
        len(selection.testFiles[base]) != 0 || len(selection.testFiles[ext]) != 1 ||
        external.ForTest != base || external.Name != row.Name+"_test" ||
        selection.logical[base] != base || selection.logical[ext] != base+"_test" ||
        len(external.GoFiles) != 1 || external.GoFiles[0] != selection.testFiles[ext][0] ||
        !strings.HasSuffix(external.GoFiles[0], "_test.go") {
        return nil, fmt.Errorf("private Example requires one actual external original test file")
    }
    // A proof rooted in a real library's external test package must share
    // its checked source graph. Merely seeing a testing export row is not
    // admission for any actual source import.
    if len(p.Packages) != len(selection.source)+1 {
        return nil, fmt.Errorf("different actual Example source package roster")
    }
    var pkg *IRPackage
    roster := map[string]GoPackage{}
    for metadata, actual := range selection.source {
        logical := selection.logical[metadata]
        if logical == "" || logical == selection.base+".test" {
            return nil, fmt.Errorf("different actual Example source variant")
        }
        roster[logical] = actual
    }
    for i := 1; i < len(p.Packages); i++ {
        k := &p.Packages[i]
        actual, ok := roster[k.Path]
        if !ok || k.ID != IRPackageID(i) || k.Source == nil || k.Source.Type == nil ||
            k.Source.Info == nil || k.Source.Type.Path() != k.Path ||
            p.packageIDs[k.Source.Type] != k.ID || k.Source.Dir != actual.Dir ||
            k.Source.ForTest != actual.ForTest || k.Source.Name != actual.Name ||
            len(k.Files) != len(actual.GoFiles) || len(k.Source.Files) != len(actual.GoFiles) {
            return nil, fmt.Errorf("different actual Example checked source owner")
        }
        delete(roster, k.Path)
        for j, id := range k.Files {
            if id == 0 || int(id) >= len(p.Files) { return nil, fmt.Errorf("missing actual selected Example dependency file") }
            f := p.Files[id]
            if f.ID != id || f.Package != k.ID || f.AST != k.Source.Files[j] || p.fileIDs[f.AST] != id ||
                f.Physical != filepath.Join(actual.Dir, actual.GoFiles[j]) {
                return nil, fmt.Errorf("different actual selected Example dependency file")
            }
        }
        for _, dep := range k.Source.Type.Imports() {
            if dep.Path() == "testing" {
                return nil, fmt.Errorf("private Example does not own a source testing import")
            }
        }
        if k.Path == selection.logical[ext] {
            pkg = k
        }
    }
    if len(roster) != 0 || pkg == nil || len(pkg.Files) != 1 {
        return nil, fmt.Errorf("missing actual external Example owner")
    }
    fileID := pkg.Files[0]
    if fileID == 0 || int(fileID) >= len(p.Files) {
        return nil, fmt.Errorf("missing actual external Example file")
    }
    file := p.Files[fileID]
    physical := filepath.Join(external.Dir, external.GoFiles[0])
    if file.ID != fileID || file.Package != pkg.ID || file.Physical != physical ||
        !in(p.Compiler.root, physical) || file.AST == nil || len(file.Source) == 0 ||
        len(pkg.Source.Files) != 1 || pkg.Source.Files[0] != file.AST ||
        p.fileIDs[file.AST] != fileID {
        return nil, fmt.Errorf("different physical external Example source")
    }
    resolved, err := filepath.EvalSymlinks(physical)
    if err != nil || resolved != physical {
        return nil, fmt.Errorf("different canonical external Example source")
    }
    info, err := os.Lstat(physical)
    if err != nil || !info.Mode().IsRegular() {
        return nil, fmt.Errorf("missing regular external Example source")
    }
    current, err := os.ReadFile(physical)
    if err != nil || !bytes.Equal(current, file.Source) {
        return nil, fmt.Errorf("different actual external Example parser bytes")
    }
    declarations := map[string]*ast.FuncDecl{}
    for _, raw := range file.AST.Decls {
        d, ok := raw.(*ast.FuncDecl)
        if !ok || d.Recv != nil { continue }
        if typedIRTestName(d.Name.Name) {
            return nil, fmt.Errorf("private Example requires no actual Test or TestMain declaration")
        }
        for _, prefix := range []string{"Benchmark", "Fuzz"} {
            if strings.HasPrefix(d.Name.Name, prefix) && typedIRTestName("Test"+strings.TrimPrefix(d.Name.Name, prefix)) {
                return nil, fmt.Errorf("private Example requires no actual benchmark or fuzz declaration")
            }
        }
        declarations[d.Name.Name] = d
    }
    var found *typedIRExampleSourceRoot
    for _, ex := range doc.Examples(file.AST) {
        if ex.Output == "" && !ex.EmptyOutput { continue }
        name := "Example" + ex.Name
        d := declarations[name]
        if found != nil || ex.Unordered || d == nil || d.Body == nil {
            return nil, fmt.Errorf("private Example requires exactly one ordered runnable original Example")
        }
        obj, ok := pkg.Source.Info.Defs[d.Name].(*types.Func)
        if !ok || obj.Pkg() != pkg.Source.Type || obj.Origin() != obj ||
            obj.Parent() != pkg.Source.Type.Scope() || pkg.Source.Type.Scope().Lookup(name) != obj {
            return nil, fmt.Errorf("missing actual checked Example declaration")
        }
        sig, ok := obj.Type().(*types.Signature)
        if !ok || !typedIRExampleZeroSignature(sig) {
            return nil, fmt.Errorf("different actual original Example signature")
        }
        found = &typedIRExampleSourceRoot{
            program:p, selection:selection, metadataID:ext, owner:pkg.Source, object:obj,
            decl:d, astFile:file.AST, pkg:pkg.ID, file:fileID, name:name,
            physical:physical, expected:ex.Output, source:sha256.Sum256(current),
        }
    }
    if found == nil {
        return nil, fmt.Errorf("private Example requires exactly one ordered runnable original Example")
    }
    // Unlike an ordinary Go call, a documentation root needs a stdout
    // capture and verification boundary. Do not permit other call ingress.
    for _, k := range p.Packages[1:] {
        for _, obj := range k.Source.Info.Uses {
            if obj == found.object {
                return nil, fmt.Errorf("private Example root referenced as an ordinary function")
            }
        }
    }
    return found, nil
}

// Rejoin the actual checked object, same physical source/expectation, and
// actual selected external variant before and after graph reconstruction.
func (r *typedIRExampleSourceRoot) rejoinSource(p *IRProgram) error {
    if r == nil || r.program != p || p.exampleSourceRoot != r {
        return fmt.Errorf("missing exact private Example source root")
    }
    current, err := typedIRFindExampleSourceRoot(p, r.selection)
    if err != nil { return err }
    if current.metadataID != r.metadataID || current.owner != r.owner || current.object != r.object ||
        current.decl != r.decl || current.astFile != r.astFile || current.pkg != r.pkg ||
        current.file != r.file || current.name != r.name || current.physical != r.physical ||
        current.expected != r.expected || current.source != r.source {
        return fmt.Errorf("different current original Example source/expectation")
    }
    return nil
}

func (r *typedIRExampleSourceRoot) bind(b *typedIRInstanceBindings) error {
    if b == nil || b.Program != r.program || b.Graph == nil ||
        b.Graph.archiveCutObservation != nil || b.Graph.manualPlan != nil ||
        b.Graph.selectedSourceProgram != nil || b.Graph.constantEarlyReturnProgram != nil ||
        r.bindings != nil {
        return fmt.Errorf("different actual private Example graph")
    }
    if err := r.rejoinSource(b.Program); err != nil { return err }
    id, ok := b.Graph.concreteOrigin(r.object, nil)
    if !ok { return fmt.Errorf("original Example lost in actual concrete graph") }
    symbol, err := b.FunctionSymbol(id)
    if err != nil { return err }
    r.bindings, r.instance, r.symbol = b, id, symbol
    return r.rejoinConcrete(b.Program)
}

func (r *typedIRExampleSourceRoot) rejoinConcrete(p *IRProgram) error {
    if err := r.rejoinSource(p); err != nil { return err }
    if r.bindings == nil || r.bindings.Program != p || r.bindings.Graph == nil ||
        r.bindings.Graph.archiveCutObservation != nil || r.bindings.Graph.manualPlan != nil ||
        r.bindings.Graph.selectedSourceProgram != nil || r.bindings.Graph.constantEarlyReturnProgram != nil ||
        r.instance == 0 || r.symbol == 0 || int(r.symbol) >= len(p.Symbols) ||
        r.bindings.functions[r.instance] != r.symbol {
        return fmt.Errorf("different actual private Example concrete symbol binding")
    }
    instance := r.bindings.Graph.Instance(r.instance)
    sym := p.Symbols[r.symbol]
    f := p.Function(r.symbol)
    if instance == nil || instance.Origin != r.object || instance.Package != r.owner ||
        instance.Decl != r.decl || instance.External || instance.InitOwner || len(instance.Args) != 0 ||
        instance.Manual != nil || instance.LocalResource != nil || !typedIRExampleZeroSignature(instance.Signature) ||
        sym.ID != r.symbol || sym.Object != r.object || sym.Package != r.pkg ||
        sym.Kind != IRSymbolFunc || sym.External ||
        f == nil || f.Symbol != r.symbol || f.Instance != r.instance || f.Package != r.pkg ||
        f.File != r.file || f.Decl != r.decl || f.Body != r.decl.Body || f.Closure != 0 ||
        f.Receiver != 0 || len(f.Params) != 0 || len(f.Results) != 0 || len(f.Captures) != 0 ||
        f.InitOwner || f.ManualAdapter != 0 || f.localResource != nil ||
        f.Signature == 0 || int(f.Signature) >= len(p.Types) ||
        !types.Identical(p.Types[f.Signature].Go, instance.Signature) ||
        p.Function(f.Symbol) != f {
        return fmt.Errorf("different actual original Example concrete source body")
    }
    return nil
}
