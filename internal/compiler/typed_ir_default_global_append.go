package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "regexp"
    "reflect"
    "strconv"
    "strings"
)

// The default compiler's same-name, non-SSA assignment takes the
// in-place fixed-count append path. This authority does not change
// Compiler.heapClasses or grant any other source append.
var typedIRDefaultGlobalAppendSources = map[string]string{
    "cmd/compile/internal/walk/order.go":"abf222c7c12329e5ac311fb38f1379ee6c7702bf6a424532d85e3a402f6f77cd",
    "cmd/compile/internal/walk/assign.go":"ad64ad355f2dd92f9e240e4d31990ef704bcc8077157fc1f223205f66996ab31",
    "cmd/compile/internal/walk/builtin.go":"25feb9dedc767bf2564fb4e83b49162a2da6d6ad35f8d817f53f3fd9807049f9",
    "cmd/compile/internal/walk/expr.go":"6741044782783f9ad9930d3f6111e6f6c4fe16993ad158d285e3233e8c55ef62",
    "cmd/compile/internal/ir/expr.go":"a2f3c1809dfde0fbdd5d4c814b35ca6671b71709bc0a5a7d79ef8a7ed2e8fd50",
    "cmd/compile/internal/ir/name.go":"4d382f61add33b9053c8702c8dc5dda16832ab612b87d0cc6d6e4a26578d7be5",
    "cmd/compile/internal/noder/reader.go":"93ece30388d9e6ec2eb2d7e9bb42a08fa093467c5efc0daf56d98797f2b00ba4",
}

func typedIRDefaultGlobalAppendClasses(p *IRProgram) string {
    return typedIRDefaultAppendClasses(p,false)
}

func typedIRDefaultAppendClasses(p *IRProgram,spread bool) string {
    if p==nil||p.Compiler==nil{return ""}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||!filepath.IsAbs(profile.GoRoot)||
        os.Getenv("GOCOMPILEDEBUG")!=""||!p.Compiler.literalNumericProfile(){return ""}
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil||!filepath.IsAbs(root){return ""}
    effective,err:=p.Compiler.literalNumericDriver("env","GOROOT").Output()
    if err!=nil{return ""}
    actualRoot,err:=filepath.EvalSymlinks(strings.TrimSpace(string(effective)))
    if err!=nil||actualRoot!=root{return ""}
    pins:=make(map[string]string,len(heapSources)+len(typedIRDefaultGlobalAppendSources))
    for k,v:=range heapSources{pins[k]=v}
    for k,v:=range typedIRDefaultGlobalAppendSources{pins[k]=v}
    if spread{
        for k,v:=range defaultByteSpreadSources{
            if prior,ok:=pins[k];ok&&prior!=v{return ""}
            pins[k]=v
        }
    }
    classes:=""
    for rel,digest:=range pins{
        path:=filepath.Join(root,"src",filepath.FromSlash(rel))
        canonical,err:=filepath.EvalSymlinks(path);if err!=nil||canonical!=path{return ""}
        info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return ""}
        raw,err:=os.ReadFile(path);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=digest{return ""}
        if rel=="internal/runtime/gc/sizeclasses.go"{
            m:=regexp.MustCompile(`var SizeClassToSize = [^{]+\{([0-9, ]+)\}`).FindSubmatch(raw)
            if len(m)!=2{return ""}
            classes=string(m[1])
        }
    }
    items:=strings.Split(classes,",")
    last:=-1
    for _,item:=range items{n,err:=strconv.Atoi(strings.TrimSpace(item));if err!=nil||n<=last{return ""};last=n}
    if len(items)<2||strings.TrimSpace(items[0])!="0"||last!=32768{return ""}
    return classes
}

// Whole-source single-thread ownership. No alternative source/manual
// provider or selected-source omissions are admitted by this proof.
func typedIRDefaultGlobalAppendOwner(p *IRProgram,f *IRFunction) *Package {
    if p==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||f==nil||p.Function(f.Symbol)!=f||
       f.Decl==nil||f.Decl.Body!=f.Body||f.InitOwner||f.Closure!=0||f.Receiver!=0||
       f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil||len(p.Packages)!=2||f.Package!=1||
       p.archiveSource!=nil||p.manualPlan!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||
       p.selectedSubsetUse!=nil||p.privateInitializerPartition!=nil||p.manualUnsafeRegions!=nil||
       len(p.manualBodies)!=0||len(p.manualInitializers)!=0||p.externalValueStartup!=nil||p.externalValueEmission!=nil||
       p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||p.dependencyCapsuleProgram!=nil||
       p.externalPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.ownedV7!=nil||
       p.manualLocalResourceSource!=nil||p.dependencyCapsuleInput!=nil||len(p.TestRoots)!=0{return nil}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Type==nil||owner.Info==nil||len(owner.Type.Imports())!=0{return nil}
    if f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=f.Package||p.Files[f.File].AST==nil||
        f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||f.Decl.Name==nil{return nil}
    actual,_:=owner.Info.Defs[f.Decl.Name].(*types.Func)
    if actual==nil||actual.Pkg()!=owner.Type||actual.Parent()!=owner.Type.Scope()||p.Symbols[f.Symbol].Object!=actual{return nil}
    declarations:=0
    for _,d:=range p.Files[f.File].AST.Decls{if d==f.Decl{declarations++}}
    if declarations!=1{return nil}
    if len(p.Files)<2{return nil}
    return owner
}

// The selected source AST and its physical directory roster belong to
// one immutable checked emission transaction. PGO files themselves are
// outside that frozen graph: absence is still checked live at each
// otherwise-qualified site, once per distinct source directory.
func typedIRDefaultGlobalAppendProgramOwner(p *IRProgram,owner *Package)([]string,bool){
    if p==nil||owner==nil||p.SourcePackage(1)!=owner||len(p.Files)<2{return nil,false}
    dirs:=[]string{}
    seen:=map[string]bool{}
    for _,file:=range p.Files[1:]{
        if file.Package!=1||file.AST==nil||!filepath.IsAbs(file.Physical)||file.Source==nil{return nil,false}
        dir:=filepath.Dir(file.Physical)
        if !seen[dir]{seen[dir]=true;dirs=append(dirs,dir)}
        clean:=true
        ast.Inspect(file.AST,func(node ast.Node)bool{
            if _,ok:=node.(*ast.GoStmt);ok{clean=false;return false}
            return clean
        })
        if !clean{return nil,false}
    }
    if typedIRHasGoSource(p){return nil,false}
    return dirs,true
}

func typedIRDefaultGlobalAppendPrimitive(t types.Type) bool {
    if t==nil{return false}
    if n,ok:=types.Unalias(t).(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    b,ok:=t.Underlying().(*types.Basic);if !ok{return false}
    switch b.Kind(){
    case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
         types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:return true
    }
    return false
}

// Return the exact checked fresh source assignment, global object and
// ordered primitive appended argument AST nodes, never a source name.
func typedIRDefaultGlobalAppendSource(p *IRProgram,f *IRFunction,i IRInstr,owner *Package,sites []*ast.AssignStmt)(*ast.AssignStmt,*ast.CallExpr,*types.Var){
    if len(sites)!=1{return nil,nil,nil}
    x:=sites[0]
    if x==nil||x.Tok!=token.ASSIGN||len(x.Lhs)!=1||len(x.Rhs)!=1{return nil,nil,nil}
    c,ok:=x.Rhs[0].(*ast.CallExpr);if !ok||p.SpanNode(c)!=i.Span{return nil,nil,nil}
    lhs,lok:=x.Lhs[0].(*ast.Ident)
    builtin,bok:=c.Fun.(*ast.Ident)
    if !lok||!bok||c.Ellipsis.IsValid()||len(c.Args)<2||
        owner.Info.Uses[builtin]!=types.Universe.Lookup("append"){return nil,nil,nil}
    base,ok:=c.Args[0].(*ast.Ident);if !ok{return nil,nil,nil}
    v,ok:=owner.Info.Uses[lhs].(*types.Var)
    if !ok||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope()||
        owner.Type.Scope().Lookup(v.Name())!=v||owner.Info.Uses[base]!=v{return nil,nil,nil}
    sl,ok:=types.Unalias(v.Type()).(*types.Slice)
    if !ok||!typedIRDefaultGlobalAppendPrimitive(sl.Elem()){return nil,nil,nil}
    for _,arg:=range c.Args[1:]{
        if owner.Info.Types[arg].Value!=nil{continue}
        id,ok:=arg.(*ast.Ident);if !ok{return nil,nil,nil}
        obj,ok:=owner.Info.Uses[id].(*types.Var)
        if !ok||!types.Identical(obj.Type(),sl.Elem()){return nil,nil,nil}
    }
    return x,c,v
}

func typedIRDefaultGlobalAppendType(p *IRProgram,f *IRFunction,id IRValueID) types.Type{
    if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
    t:=f.Values[id].Type
    if t==0||int(t)>=len(p.Types)||p.Types[t].ID!=t{return nil}
    return p.Types[t].Go
}

func typedIRDefaultGlobalAppendPlace(p *IRProgram,f *IRFunction,id IRPlaceID,obj types.Object,span IRSpan,global bool)bool{
    if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return false}
    pl:=f.Places[id]
    if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=span||
        pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||pl.Type==0||int(pl.Type)>=len(p.Types){return false}
    row:=p.Symbols[pl.Symbol]
    if row.ID!=pl.Symbol||row.Object!=obj||row.External||row.Global!=global||row.Package!=f.Package||row.Kind!=IRSymbolVar||
        row.Type!=pl.Type||p.Types[pl.Type].Go==nil||!types.Identical(p.Types[pl.Type].Go,obj.Type()){return false}
    if !global{return true}
    for _,symbol:=range p.Packages[f.Package].Globals{if symbol==row.ID{return true}}
    return false
}

// Establish the actual sampled IR transaction. The unique append result
// is stored immediately to the same checked global and nowhere else.
// Operand formation may consist only of exact source-local/global loads
// or source constants plus a checked constant conversion. No opaque
// effect or second evaluation can intervene after sampling the header.
func(e irRustEmitter) defaultGlobalSelfAppendSite(i IRInstr)bool{
    p,f:=e.p,e.fn
    if p==nil||f==nil||e.sharedPointers!=nil||e.block==0||int(e.block)>=len(f.Blocks)||
        f.Blocks[e.block].ID!=e.block||e.instructionIndex<0{return false}
    b:=f.Blocks[e.block]
    at:=e.instructionIndex
    if at+1>=len(b.Instrs){return false}
    actual:=b.Instrs[at]
    if !reflect.DeepEqual(actual,i)||!typedIRDefaultGlobalAppendShape(actual)||actual.Op!=IRAppend||actual.Span!=i.Span||actual.Type!=i.Type||actual.Symbol!=i.Symbol||
        actual.Spread||actual.Ellipsis||actual.Callee!=0||actual.Closure!=0||actual.Instance!=0||
        len(actual.Places)!=0||len(actual.Results)!=1||len(actual.Inputs)<2||
        len(actual.Inputs)!=len(i.Inputs)||len(i.Results)!=1||actual.Results[0]!=i.Results[0]||
        actual.Symbol==0||int(actual.Symbol)>=len(p.Symbols)||p.Symbols[actual.Symbol].Object!=types.Universe.Lookup("append"){return false}
    for j,v:=range actual.Inputs{if i.Inputs[j]!=v{return false}}
    result:=actual.Results[0]
    // Reject nonassignment/non-global sites without scanning any
    // complete source file or touching its external PGO profile.
    store:=b.Instrs[at+1]
    if !typedIRDefaultGlobalAppendShape(store)||store.Op!=IRStore||len(store.Results)!=0||
        len(store.Inputs)!=1||store.Inputs[0]!=result||len(store.Places)!=1{return false}
    place:=store.Places[0]
    if place==0||int(place)>=len(f.Places)||f.Places[place].ID!=place||
        f.Places[place].Kind!=IRPlaceSymbol{return false}
    target:=f.Places[place].Symbol
    if target==0||int(target)>=len(p.Symbols)||!p.Symbols[target].Global{return false}
    owner:=typedIRDefaultGlobalAppendOwner(p,f)
    if owner==nil{return false}
    memo:=e.defaultGlobalAppend
    if memo==nil{memo=&typedIRDefaultGlobalAppendTransaction{program:p}}
    assignment,call,global:=typedIRDefaultGlobalAppendSource(p,f,actual,owner,memo.assignments(p,f,actual.Span))
    if assignment==nil||call==nil||global==nil||len(call.Args)!=len(actual.Inputs){return false}
    sl,ok:=types.Unalias(global.Type()).(*types.Slice)
    if !ok||actual.Type==0||int(actual.Type)>=len(p.Types)||!typedIRMethodSiteIdentical(p.Types[actual.Type].Go,global.Type())||
        !typedIRMethodSiteIdentical(typedIRDefaultGlobalAppendType(p,f,result),global.Type())||
        !typedIRMethodSiteIdentical(typedIRDefaultGlobalAppendType(p,f,actual.Inputs[0]),global.Type()){return false}
    if store.Span!=p.SpanNode(assignment)||
        !typedIRDefaultGlobalAppendPlace(p,f,place,global,p.SpanNode(assignment.Lhs[0]),true){return false}
    defs,uses:=0,0
    for _,pl:=range f.Places[1:]{if pl.Base==result||pl.Index==result{return false}}
    for _,block:=range f.Blocks[1:]{
        for j,row:=range block.Instrs{
            if row.Callee==result{return false}
            for _,c:=range row.SelectCases{if c.Channel==result||c.Send==result{return false}}
            for _,v:=range row.Results{if v==result{if block.ID!=b.ID||j!=at{return false};defs++}}
            for _,v:=range row.Inputs{if v==result{if block.ID!=b.ID||j!=at+1{return false};uses++}}
        }
        for _,v:=range block.Term.Inputs{if v==result{return false}}
    }
    if defs!=1||uses!=1{return false}
    // The ordinary verifier already checks unique SSA producers; still
    // rejoin every actual local producer used by this specific proof.
    producers:=map[IRValueID]int{}
    for j:=0;j<at;j++{for _,v:=range b.Instrs[j].Results{if _,exists:=producers[v];exists{return false};producers[v]=j}}
    first,ok:=producers[actual.Inputs[0]]
    if !ok{return false}
    load:=b.Instrs[first]
    if !typedIRDefaultGlobalAppendShape(load)||load.Op!=IRLoad||load.Span!=p.SpanNode(call.Args[0])||len(load.Inputs)!=0||len(load.Results)!=1||
        len(load.Places)!=1||!typedIRDefaultGlobalAppendPlace(p,f,load.Places[0],global,p.SpanNode(call.Args[0]),true){return false}
    consumed:=map[int]bool{first:true}
    lastSample:=first
    for j,v:=range actual.Inputs[1:]{
        arg:=call.Args[j+1]
        argSpan:=p.SpanNode(ast.Unparen(arg))
        if !typedIRMethodSiteIdentical(typedIRDefaultGlobalAppendType(p,f,v),sl.Elem()){return false}
        def,ok:=producers[v];if !ok||def<=first||consumed[def]{return false}
        op:=b.Instrs[def]
        if !typedIRDefaultGlobalAppendShape(op)||len(op.Results)!=1{return false}
        consumed[def]=true
        sampled:=def
        if c:=owner.Info.Types[arg].Value;c!=nil{
            if op.Op==IRConvert{
                if len(op.Inputs)!=1||len(op.Places)!=0||op.Span!=actual.Span{return false}
                raw,ok:=producers[op.Inputs[0]];if !ok||raw<=first||raw>=def||consumed[raw]{return false}
                consumed[raw]=true;op=b.Instrs[raw];sampled=raw
            }
            if !typedIRDefaultGlobalAppendShape(op)||op.Op!=IRConst||op.Span!=argSpan||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=1||
                op.Constant==nil||!constant.Compare(op.Constant,token.EQL,c){return false}
        }else{
            id,ok:=arg.(*ast.Ident);if !ok{return false}
            obj,ok:=owner.Info.Uses[id].(*types.Var);if !ok{return false}
            globalArg:=obj.Parent()==owner.Type.Scope()
            if op.Op!=IRLoad||op.Span!=argSpan||len(op.Inputs)!=0||len(op.Places)!=1||
                !typedIRDefaultGlobalAppendPlace(p,f,op.Places[0],obj,argSpan,globalArg){return false}
        }
        if sampled<=lastSample{return false};lastSample=sampled
    }
    for j:=first;j<at;j++{if !consumed[j]{return false}}
    return memo.owns(p,owner)
}

func typedIRDefaultGlobalAppendShape(i IRInstr)bool{
    if i.Callee!=0||i.Closure!=0||i.Instance!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.SelectCases)!=0||i.SelectDefault||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||i.Index!=0{return false}
    if i.Op!=IRAppend&&i.Symbol!=0{return false}
    if i.Op!=IRConst&&i.Constant!=nil{return false}
    return true
}

// Only the normal emitter and its fresh diagnostic body probes share
// immutable checked source indices and read-only SDK authentication.
// No source or class cache persists on the compiler or IR.
type typedIRDefaultGlobalAppendTransaction struct{
    program *IRProgram
    attempted bool
    classes string
    spreadAttempted bool
    spreadClasses string
    ownershipAttempted bool
    ownershipOwner *Package
    pgoDirs []string
    frames map[*IRFunction]map[IRSpan][]*ast.AssignStmt
}

func(t *typedIRDefaultGlobalAppendTransaction) assignments(p *IRProgram,f *IRFunction,span IRSpan)[]*ast.AssignStmt{
    if t==nil||p==nil||t.program!=p||f==nil||p.Function(f.Symbol)!=f||f.Body==nil{return nil}
    if t.frames==nil{t.frames=map[*IRFunction]map[IRSpan][]*ast.AssignStmt{}}
    index,exists:=t.frames[f]
    if !exists{
        index=map[IRSpan][]*ast.AssignStmt{}
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if _,ok:=n.(*ast.FuncLit);ok{return false}
            x,ok:=n.(*ast.AssignStmt)
            if !ok||x.Tok!=token.ASSIGN||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            c,ok:=x.Rhs[0].(*ast.CallExpr);if !ok{return true}
            key:=p.SpanNode(c)
            index[key]=append(index[key],x)
            return true
        })
        t.frames[f]=index
    }
    return index[span]
}

func(t *typedIRDefaultGlobalAppendTransaction) owns(p *IRProgram,owner *Package)bool{
    if t==nil||p==nil||t.program!=p||owner==nil{return false}
    if !t.ownershipAttempted{
        t.ownershipAttempted=true
        if dirs,ok:=typedIRDefaultGlobalAppendProgramOwner(p,owner);ok{
            t.ownershipOwner=owner
            t.pgoDirs=dirs
        }
    }
    if t.ownershipOwner!=owner||len(t.pgoDirs)==0{return false}
    for _,dir:=range t.pgoDirs{
        if _,err:=os.Lstat(filepath.Join(dir,"default.pgo"));!os.IsNotExist(err){return false}
    }
    return true
}

func(t *typedIRDefaultGlobalAppendTransaction) get(p *IRProgram)string{
    if t==nil||p==nil||t.program!=p{return ""}
    if !t.attempted{
        t.attempted=true
        t.classes=typedIRDefaultGlobalAppendClasses(p)
    }
    return t.classes
}

// Spread needs the independently pinned pre-SSA slice escape rewrite too.
// Its receipt never changes the existing fixed-count global transaction.
func(t *typedIRDefaultGlobalAppendTransaction) getSpread(p *IRProgram)string{
    if t==nil||p==nil||t.program!=p{return ""}
    if !t.spreadAttempted{
        t.spreadAttempted=true
        t.spreadClasses=typedIRDefaultAppendClasses(p,true)
    }
    return t.spreadClasses
}

func(e irRustEmitter) defaultGlobalSelfAppendClasses(i IRInstr)string{
    if !e.defaultGlobalSelfAppendSite(i){return ""}
    return e.defaultGlobalAppend.get(e.p)
}
