package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
)

// Explicit whole-value replacements of a real, single checked Go
// package initializer. Original source, package graph, InitOrder and
// global storage remain authoritative. The trusted hand Rust body is
// a value producer only at that actual ordered source initialization
// site, not another package owner, observer proof, or unsafe grant.
type typedIRManualInitializerEntry struct {
    Package string `json:"package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Variable string `json:"variable"`
    RustFile string `json:"rust_file"`
    RustSHA256 string `json:"rust_sha256"`
}

type typedIRManualInitializerDecl struct {
    program *IRProgram
    spec typedIRManualInitializerEntry
    id int
    pkg *Package
    file IRFileID
    variable *types.Var
    init *types.Initializer
    ordinal int // zero-based index in the actual checked package InitOrder
    rhs *ast.CallExpr // actual unparenthesized immediately invoked source literal
    literal *ast.FuncLit
    result types.Type
    physicalRust string
    rust []byte
}

// First scope has a source IIFE with no outside runtime value or
// callable references. This is a conservative source-use fence, not
// a claim that an arbitrary accepted Go body terminates or is pure,
// that a hand Rust implementation has equivalent effects, or that
// original imports have no startup effects. Source type names and
// package qualification for types do not grant raw operations.
func typedIRManualInitializerLocalUses(pkg *Package, literal *ast.FuncLit) bool {
    if pkg==nil || pkg.Info==nil || literal==nil || literal.Body==nil {return false}
    defined:=map[types.Object]bool{}
    ast.Inspect(literal.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.Ident:
            if o:=pkg.Info.Defs[x];o!=nil{defined[o]=true}
        case *ast.CaseClause:
            // A checked type-switch declaration has one implicit
            // variable in each actual case scope, not an Ident Def.
            v,_:=pkg.Info.Implicits[x].(*types.Var)
            scope:=pkg.Info.Scopes[x]
            if v!=nil&&v.Pkg()==pkg.Type&&!v.IsField()&&scope!=nil&&
                v.Parent()==scope&&scope.Lookup(v.Name())==v{defined[v]=true}
        }
        return true
    })
    valid:=true
    ast.Inspect(literal.Body,func(n ast.Node)bool{
        if !valid{return false}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:
            valid=false
        case *ast.UnaryExpr:
            if x.Op==token.ARROW{valid=false}
        case *ast.RangeStmt:
            t:=pkg.Info.TypeOf(x.X)
            if t==nil{valid=false;break}
            switch t.Underlying().(type){
            case *types.Chan,*types.Signature:
                // Range can receive or invoke without explicit source syntax.
                valid=false
            }
        case *ast.Ident:
            obj:=pkg.Info.Uses[x]
            if obj==nil{return true}
            switch o:=obj.(type){
            case *types.Var:
                valid=defined[o]||o.IsField()
            case *types.Const:
                valid=defined[o]||types.Universe.Lookup(o.Name())==o
            case *types.TypeName:
                // The actual checked type is retained in the source;
                // only the owned result crosses the wrapper ABI.
            case *types.PkgName:
                valid=o.Pkg()==pkg.Type&&o.Imported()!=nil
            case *types.Label:
                valid=defined[o]
            case *types.Nil:
                valid=types.Universe.Lookup(o.Name())==o
            case *types.Builtin:
                if types.Universe.Lookup(o.Name())!=o{valid=false;break}
                switch o.Name(){
                case "len","cap","min","max","new","make","append","copy","clear","delete","real","imag","complex":
                default:valid=false
                }
            default:
                // Includes source/external functions and method objects,
                // even if a caller suggests that they have no effects.
                valid=false
            }
        }
        return valid
    })
    return valid
}

// Bind the manifest's location to the actual selected source Var,
// ValueSpec, *types.Initializer, RHS and checked result type. Never
// infer a new order from manifest data or source text. The original
// full source already passed the common Go checker.
func(m *typedIRManualPlan) matchInitializer(spec typedIRManualInitializerEntry)(*typedIRManualInitializerDecl,error){
    p:=m.program
    if p==nil||p.Compiler==nil||
        !typedIRManualRelative(spec.GoFile,".go")||strings.HasSuffix(spec.GoFile,"_test.go")||
        !typedIRManualRelative(spec.RustFile,".rs")||
        !typedIRManualCanonicalDigest(spec.GoSHA256)||!typedIRManualCanonicalDigest(spec.RustSHA256)||
        spec.Package==""||!token.IsIdentifier(spec.Variable)||spec.Variable=="_"{
        return nil,fmt.Errorf("invalid manual initializer source identity: %s",spec.Variable)
    }
    var file IRFileID
    for j:=1;j<len(p.Files);j++{
        f:=p.Files[j]
        if f.Path!=spec.GoFile{continue}
        if file!=0||f.ID!=IRFileID(j)||f.Source==nil||f.AST==nil||
            typedIRManualDigest(f.Source)!=spec.GoSHA256{
            return nil,fmt.Errorf("different captured manual initializer Go source: %s",spec.GoFile)
        }
        file=f.ID
    }
    if file==0{return nil,fmt.Errorf("manual initializer Go file is not selected local source: %s",spec.GoFile)}
    f:=p.Files[file]
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Info==nil||pkg.Type==nil||p.packageIDs[pkg.Type]!=f.Package||
        pkg.Type.Path()!=spec.Package||p.Packages[f.Package].Path!=spec.Package{
        return nil,fmt.Errorf("different actual manual initializer Go package")
    }
    variable,ok:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
    if !ok||variable.Pkg()!=pkg.Type||variable.Parent()!=pkg.Type.Scope()||variable.IsField(){
        return nil,fmt.Errorf("manual initializer destination is not an actual package variable")
    }
    var valueSpec *ast.ValueSpec
    for _,node:=range f.AST.Decls{
        decl,ok:=node.(*ast.GenDecl)
        if !ok||decl.Tok!=token.VAR{continue}
        for _,raw:=range decl.Specs{
            vs,ok:=raw.(*ast.ValueSpec)
            if !ok{continue}
            for _,name:=range vs.Names{
                if pkg.Info.Defs[name]!=variable{continue}
                if valueSpec!=nil||len(vs.Names)!=1||len(vs.Values)!=1||name.Name!=spec.Variable{
                    return nil,fmt.Errorf("manual initializer requires one actual nonblank source destination and one RHS")
                }
                valueSpec=vs
            }
        }
    }
    if valueSpec==nil{return nil,fmt.Errorf("manual initializer source variable not found in selected file")}
    order:=pkg.Info.InitOrder
    actual:=p.Packages[f.Package].InitOrder
    if len(order)==0||len(order)!=len(actual){return nil,fmt.Errorf("different actual package InitOrder")}
    var initializer *types.Initializer
    ordinal:=-1
    for j,item:=range order{
        if item==nil||item!=actual[j]||item.Rhs==nil{
            return nil,fmt.Errorf("different actual checked initializer row")
        }
        for _,lhs:=range item.Lhs{
            if lhs!=variable{continue}
            if initializer!=nil||len(item.Lhs)!=1||item.Rhs!=valueSpec.Values[0]{
                return nil,fmt.Errorf("manual initializer requires an exact single checked InitOrder destination")
            }
            initializer,ordinal=item,j
        }
    }
    if initializer==nil||ordinal<0||p.SpanNode(initializer.Rhs).File!=file{
        return nil,fmt.Errorf("manual initializer not found in actual checked package order")
    }
    rhs,ok:=ast.Unparen(initializer.Rhs).(*ast.CallExpr)
    if !ok||len(rhs.Args)!=0||rhs.Ellipsis.IsValid(){
        return nil,fmt.Errorf("manual initializer requires an actual no-argument immediate invocation")
    }
    literal,ok:=ast.Unparen(rhs.Fun).(*ast.FuncLit)
    if !ok||literal.Body==nil{
        return nil,fmt.Errorf("manual initializer requires an actual directly invoked source function literal")
    }
    sig,_:=pkg.Info.TypeOf(literal).(*types.Signature)
    if err:=typedIRManualSignature(sig,[]typedIRManualArgMode{});err!=nil{return nil,err}
    if sig.Results().Len()!=1||pkg.Info.TypeOf(initializer.Rhs)==nil||
        !types.Identical(sig.Results().At(0).Type(),variable.Type())||
        !types.Identical(pkg.Info.TypeOf(initializer.Rhs),variable.Type())||
        !typedIRManualInitializerLocalUses(pkg,literal){
        return nil,fmt.Errorf("manual initializer requires one exact owned result and local source value uses")
    }
    physical,rust,err:=typedIRManualRustBytes(m.root,spec.RustFile)
    if err!=nil{return nil,err}
    if len(rust)==0||typedIRManualDigest(rust)!=spec.RustSHA256{
        return nil,fmt.Errorf("different manual initializer Rust source digest: %s",spec.RustFile)
    }
    return &typedIRManualInitializerDecl{program:p,spec:spec,pkg:pkg,file:file,
        variable:variable,init:initializer,ordinal:ordinal,rhs:rhs,literal:literal,
        result:variable.Type(),physicalRust:physical,rust:rust},nil
}

func(m *typedIRManualPlan) recheckInitializer(d *typedIRManualInitializerDecl)error{
    if m==nil||d==nil||d.program!=m.program||d.id<=0||d.id>len(m.initializers)||
        m.initializers[d.id-1]!=d||m.byInitializer[d.init]!=d{
        return fmt.Errorf("missing actual manual initializer source plan")
    }
    now,err:=m.matchInitializer(d.spec)
    if err!=nil{return err}
    if now.pkg!=d.pkg||now.file!=d.file||now.variable!=d.variable||now.init!=d.init||
        now.ordinal!=d.ordinal||now.rhs!=d.rhs||now.literal!=d.literal||
        !types.Identical(now.result,d.result)||now.physicalRust!=d.physicalRust||
        !bytes.Equal(now.rust,d.rust){
        return fmt.Errorf("different actual manual initializer source or identity")
    }
    return nil
}

// Called from the actual graph's original initializer walk AND the
// actual lowerer at the same source row. A nil result does not
// authorize anything and the normal source expression remains live.
func(m *typedIRManualPlan) initializer(pkg *Package,init *types.Initializer,ordinal int)(*typedIRManualInitializerDecl,error){
    if m==nil{return nil,nil}
    if pkg==nil||pkg.Info==nil||init==nil||ordinal<0||ordinal>=len(pkg.Info.InitOrder)||
        pkg.Info.InitOrder[ordinal]!=init{
        return nil,fmt.Errorf("different manual initializer lookup owner")
    }
    d:=m.byInitializer[init]
    if d==nil{return nil,nil}
    if d.pkg!=pkg||d.init!=init||d.ordinal!=ordinal{return nil,fmt.Errorf("different manual initializer lookup source")}
    if err:=m.recheckInitializer(d);err!=nil{return nil,err}
    return d,nil
}

type typedIRManualInitializerBinding struct {
    decl *typedIRManualInitializerDecl
    bindings *typedIRInstanceBindings
    function *IRFunction
    symbol IRSymbolID
    result IRTypeID
}

// The final typed ABI resolves the actual original Var's storage
// symbol in the rebuilt registry. Do not carry pre-graph TypeIDs or
// allocate a new global slot, and do not treat the manual initializer
// as an ordinary separately rooted function or external symbol.
func(m *typedIRManualPlan) bindInitializer(b *typedIRInstanceBindings,f *IRFunction,d *typedIRManualInitializerDecl)(*typedIRManualInitializerBinding,error){
    if m==nil||d==nil||b==nil||f==nil||b.Program!=m.program||b.Graph==nil||
        b.Graph.manualPlan!=m||m.program.manualPlan!=m{
        return nil,fmt.Errorf("missing actual manual initializer graph")
    }
    p:=m.program
    if f.Symbol==0||p.Function(f.Symbol)!=f||!f.InitOwner||f.Decl!=nil||f.Body!=nil||
        f.ManualAdapter!=0||f.Closure!=0||f.Receiver!=0||len(f.Params)!=0||len(f.Results)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||
        f.Package==0||int(f.Package)>=len(p.Packages)||p.Packages[f.Package].InitFunction!=f.Symbol||
        p.SourcePackage(f.Package)!=d.pkg||b.functions[f.Instance]!=f.Symbol{
        return nil,fmt.Errorf("different actual package initializer function/storage owner")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||!inst.InitOwner||inst.Package!=d.pkg{
        return nil,fmt.Errorf("different actual checked initializer instance")
    }
    checked,err:=b.Graph.checkedManualInitializer(inst,d.init,d.ordinal)
    if err!=nil{return nil,err}
    if checked!=d{return nil,fmt.Errorf("actual initializer lost its exact source receipt")}
    symbol:=p.symbolIDs[d.variable]
    if symbol==0||int(symbol)>=len(p.Symbols){
        return nil,fmt.Errorf("manual initializer lost its original global slot")
    }
    row:=p.Symbols[symbol]
    if row.ID!=symbol||row.Object!=d.variable||row.Kind!=IRSymbolVar||!row.Global||row.External||
        row.Package!=f.Package||row.Span.File!=d.file||row.Type==0||int(row.Type)>=len(p.Types)||
        p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,d.result){
        return nil,fmt.Errorf("different actual manual initializer global slot/type")
    }
    found:=0
    for _,id:=range p.Packages[f.Package].Globals{if id==symbol{found++}}
    if found!=1{return nil,fmt.Errorf("incomplete actual manual initializer global census")}
    return &typedIRManualInitializerBinding{decl:d,bindings:b,function:f,symbol:symbol,result:row.Type},nil
}

func sameTypedIRManualInitializerBinding(a,b *typedIRManualInitializerBinding)bool{
    return a!=nil&&b!=nil&&a.decl==b.decl&&a.bindings==b.bindings&&a.function==b.function&&
        a.symbol==b.symbol&&a.result==b.result
}

// Additional local instruction check. The common verifier separately
// checks SSA/dominance, all manifest entries exactly once, original
// initializer ordering, and contiguous Store of this sole result to
// the original global Place. This helper grants no alternate owner or
// initialization path.
func verifyTypedIRManualInitInstruction(p *IRProgram,f *IRFunction,i IRInstr)(*typedIRManualInitializerBinding,error){
    if p==nil||p.manualPlan==nil||f==nil||i.Op!=IRManualInit||
        !f.InitOwner||i.Index<=0||len(i.Results)!=1{
        return nil,irUnsupported(i.Span,"manual initializer lacks actual typed operation owner")
    }
    bound:=p.manualInitializers[i.Index]
    if bound==nil||bound.function!=f||bound.decl==nil||bound.decl.id!=i.Index||bound.bindings==nil{
        return nil,irUnsupported(i.Span,"missing actual manual initializer binding")
    }
    actual,err:=p.manualPlan.bindInitializer(bound.bindings,f,bound.decl)
    if err!=nil{return nil,err}
    if !sameTypedIRManualInitializerBinding(bound,actual){
        return nil,irUnsupported(i.Span,"different final manual initializer binding")
    }
    id:=i.Results[0]
    span:=p.SpanNode(bound.decl.init.Rhs)
    if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Type!=bound.result||f.Values[id].Span!=span{
        return nil,irUnsupported(i.Span,"different actual manual initializer typed result")
    }
    expect:=IRInstr{Op:IRManualInit,Results:[]IRValueID{id},Type:bound.result,
        Symbol:bound.symbol,Instance:f.Instance,Index:bound.decl.id,Span:span}
    if !typedIRSameManualInstruction(i,expect){
        return nil,irUnsupported(i.Span,"different actual manual initializer operation")
    }
    return bound,nil
}

func renderTypedIRManualInit(e irRustEmitter,i IRInstr)(string,error){
    if e.p==nil||e.fn==nil||e.interfaces==nil||e.interfaces.program!=e.p{
        return "",irUnsupported(i.Span,"missing actual manual initializer emitter")
    }
    bound,err:=verifyTypedIRManualInitInstruction(e.p,e.fn,i)
    if err!=nil{return "",err}
    return e.callableAssign(i,fmt.Sprintf("crate::manual_initializer_%d::call()",bound.decl.id))
}

type typedIRManualInitializerArtifact struct {
    Module string `json:"module"`
    GoPackage string `json:"go_package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Variable string `json:"variable"`
    InitOrdinal int `json:"init_ordinal"`
    GoResult string `json:"go_result"` // display only, not ABI authority
    Instance IRInstanceID `json:"instance"` // actual original synthetic init owner
    Symbol IRSymbolID `json:"symbol"` // original destination global
    Span IRSpan `json:"span"`
    OriginalRust string `json:"original_rust"` // original physical Go source counterpart
    InitOwnerRust string `json:"init_owner_rust"` // actual synthetic init function's physical file
    WrapperPath string `json:"wrapper_path"`
    SourcePath string `json:"source_path"`
    InputRustFile string `json:"input_rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    Role string `json:"role"`
    Wrapper,Source []byte `json:"-"`
}

func(m *typedIRManualPlan) initializerArtifact(e irRustEmitter,b *typedIRManualInitializerBinding)(*typedIRManualInitializerArtifact,error){
    if m==nil||b==nil||b.decl==nil||e.p!=m.program||e.fn!=b.function{
        return nil,fmt.Errorf("different manual initializer ABI emitter owner")
    }
    now,err:=m.bindInitializer(b.bindings,b.function,b.decl)
    if err!=nil{return nil,err}
    if !sameTypedIRManualInitializerBinding(b,now){return nil,fmt.Errorf("different final manual initializer ABI")}
    d:=b.decl
    t,err:=e.rustType(b.result)
    if err!=nil{return nil,err}
    if b.function.File==0||int(b.function.File)>=len(e.p.Files){
        return nil,fmt.Errorf("missing actual synthetic initializer physical source owner")
    }
    module:=fmt.Sprintf("manual_initializer_%d",d.id)
    sourceName:=module+"_source.rs"
    wrapper:=[]byte(fmt.Sprintf("// Explicit manually owned initializer value; generated ABI only.\n#[forbid(unsafe_code)]\n#[path = %s]\nmod source;\npub(crate) type Result0 = %s;\nconst IMPLEMENTATION: fn() -> Result0 = source::invoke;\npub(crate) fn call() -> Result0 { IMPLEMENTATION() }\n",quote(sourceName),t))
    ownerPath:=e.p.Files[b.function.File].Path
    return &typedIRManualInitializerArtifact{Module:module,GoPackage:d.spec.Package,
        GoFile:d.spec.GoFile,GoSHA256:d.spec.GoSHA256,Variable:d.spec.Variable,InitOrdinal:d.ordinal,
        GoResult:types.TypeString(d.result,func(pkg *types.Package)string{if pkg==nil{return ""};return pkg.Path()}),
        Instance:b.function.Instance,Symbol:b.symbol,Span:e.p.SpanNode(d.init.Rhs),
        OriginalRust:"src/go/"+strings.TrimSuffix(d.spec.GoFile,".go")+".rs",
        InitOwnerRust:"src/go/"+strings.TrimSuffix(ownerPath,".go")+".rs",
        WrapperPath:"src/"+module+".rs",SourcePath:"src/"+sourceName,
        InputRustFile:d.spec.RustFile,RustSHA256:d.spec.RustSHA256,
        WrapperSHA256:typedIRManualDigest(wrapper),Role:"manual_initializer",
        Wrapper:wrapper,Source:append([]byte(nil),d.rust...)},nil
}
