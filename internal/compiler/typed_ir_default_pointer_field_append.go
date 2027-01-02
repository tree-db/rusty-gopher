package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
)

// The selected compiler's in-place append SSA branch never selects its
// non-inplace stack backing optimization for a same-safe pointer field.
// This extra source pin is independent of the existing default global
// and spread contracts; their ownership predicates are not changed.
const typedIRDefaultPointerFieldAppendSSA256 = "d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe"

func typedIRDefaultPointerFieldAppendSDK(p *IRProgram) bool {
    if p==nil||p.StockProfile==nil{return false}
    root,err:=filepath.EvalSymlinks(p.StockProfile.GoRoot)
    if err!=nil||!filepath.IsAbs(root){return false}
    path:=filepath.Join(root,"src","cmd","compile","internal","ssagen","ssa.go")
    actual,err:=filepath.EvalSymlinks(path);if err!=nil||actual!=path{return false}
    stat,err:=os.Lstat(path);if err!=nil||!stat.Mode().IsRegular()||stat.Size()!=269878{return false}
    raw,err:=os.ReadFile(path)
    return err==nil&&len(raw)==269878&&fmt.Sprintf("%x",sha256.Sum256(raw))==typedIRDefaultPointerFieldAppendSSA256
}

// The existing ordinary module/source plan owns initialization and
// dependencies separately. This operation is serial and all selected
// local source directories must have the ordinary default PGO absence.
func typedIRDefaultPointerFieldAppendSerial(p *IRProgram) bool {
    if p==nil||len(p.Files)<2||typedIRHasGoSource(p){return false}
    dirs:=map[string]bool{}
    for n,file:=range p.Files[1:]{
        if file.Package==0||int(file.Package)>=len(p.Packages)||p.SourcePackage(file.Package)==nil||
            file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=IRFileID(n+1)||!filepath.IsAbs(file.Physical){return false}
        clean:=true
        ast.Inspect(file.AST,func(n ast.Node)bool{if _,ok:=n.(*ast.GoStmt);ok{clean=false;return false};return clean})
        if !clean{return false}
        dirs[filepath.Dir(file.Physical)]=true
    }
    for dir:=range dirs{if _,err:=os.Lstat(filepath.Join(dir,"default.pgo"));!os.IsNotExist(err){return false}}
    return len(dirs)>0
}

func typedIRDefaultPointerFieldAppendSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,source *Package,id *ast.Ident)(*types.Var,IRSymbolID,bool){
    if id==nil||source==nil||source.Info==nil||source.Type==nil||b==nil{return nil,0,false}
    obj,ok:=source.Info.Uses[id].(*types.Var)
    if !ok||obj==nil||obj.Pkg()!=source.Type||obj.Parent()==obj.Pkg().Scope(){return nil,0,false}
    tv,ok:=source.Info.Types[id]
    if !ok||!tv.Addressable()||tv.Type==nil||!types.Identical(tv.Type,obj.Type()){return nil,0,false}
    _,_,lexical:=typedIRProcessLexicalBinding(source.Info,p.Files[f.File].AST,id)
    if lexical!=obj{return nil,0,false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return nil,0,false}
    owned:=f.Receiver==slot
    for _,ids:=range [][]IRSymbolID{f.Params,f.Locals}{for _,s:=range ids{if s==slot{owned=true}}}
    for _,ids:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,s:=range ids{if s==slot{return nil,0,false}}}
    sym:=p.Symbols[slot]
    if !owned||sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,obj.Type()){return nil,0,false}
    return obj,slot,true
}

func typedIRDefaultPointerFieldAppendLoad(p *IRProgram,f *IRFunction,i IRInstr,v IRValueID,id *ast.Ident,obj *types.Var,slot IRSymbolID)bool{
    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||!typedIRDefaultGlobalAppendShape(i)||
        i.Op!=IRLoad||i.Span!=p.SpanNode(id)||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]!=v||
        len(i.Places)!=1||i.Type!=f.Values[v].Type||i.Type!=p.Symbols[slot].Type||
        !typedIRDefaultGlobalAppendPlace(p,f,i.Places[0],obj,p.SpanNode(id),false){return false}
    return f.Places[i.Places[0]].Symbol==slot
}

// Join a checked direct field selection to its exact physical dereference
// and the already sampled pointer value. A local value struct is not a
// pointer field and cannot inherit this heap policy.
func typedIRDefaultPointerFieldAppendPlace(p *IRProgram,f *IRFunction,source *Package,x *ast.SelectorExpr,pid IRPlaceID,base IRValueID,ptr *types.Pointer,field *types.Var,ordinal int)bool{
    if x==nil||pid==0||int(pid)>=len(f.Places)||base==0||int(base)>=len(f.Values){return false}
    sel:=source.Info.Selections[x]
    if sel==nil||sel.Kind()!=types.FieldVal||!sel.Indirect()||sel.Obj()!=field||
        source.Info.Uses[x.Sel]!=field||len(sel.Index())!=1||sel.Index()[0]!=ordinal||
        !types.Identical(sel.Recv(),ptr)||!types.Identical(sel.Type(),field.Type())||
        !types.Identical(source.Info.TypeOf(x),field.Type()){return false}
    span:=p.SpanNode(x)
    pl:=f.Places[pid]
    sameType:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
    if span.File!=f.File||span.End<=span.Start||pl.ID!=pid||pl.Kind!=IRPlaceField||pl.Span!=span||
        !sameType(pl.Type,field.Type())||pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Symbol!=0||
        pl.Base!=0||pl.Index!=0||len(pl.Field)!=1||pl.Field[0]!=ordinal{return false}
    parent:=f.Places[pl.Parent]
    return parent.ID==pl.Parent&&parent.Kind==IRPlaceDeref&&parent.Span==span&&parent.Base==base&&
        f.Values[base].ID==base&&sameType(f.Values[base].Type,ptr)&&sameType(parent.Type,ptr.Elem())&&
        parent.Parent==0&&parent.Symbol==0&&parent.Index==0&&len(parent.Field)==0
}

func(e irRustEmitter) defaultPointerFieldAppendSite(i IRInstr)bool{
    p,f:=e.p,e.fn
    if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||
        !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||e.sharedPointers!=nil||e.interfaces==nil||
        e.interfaces.program!=p||e.interfaces.familyBindings==nil||e.defaultGlobalAppend==nil||
        e.archiveLibrary!=nil||e.archiveRunnable!=nil||p.selectedSubsetUse!=nil||p.privateInitializerPartition!=nil||
        len(p.manualBodies)!=0||len(p.manualInitializers)!=0||p.externalValueStartup!=nil||p.externalValueEmission!=nil||
        p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||p.dependencyCapsuleProgram!=nil||
        p.manualResourcePlan!=nil||p.manualLocalResourceSource!=nil||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||
        f.Decl==nil||f.Body!=f.Decl.Body||f.File==0||int(f.File)>=len(p.Files)||
        e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<4{return false}
    b:=e.interfaces.familyBindings
    if b.Program!=p||b.Graph==nil||p.Function(f.Symbol)!=f{return false}
    block:=f.Blocks[e.block];at:=e.instructionIndex
    if block.ID!=e.block||at+1>=len(block.Instrs)||!reflect.DeepEqual(block.Instrs[at],i)||
        i.Op!=IRAppend||!typedIRDefaultGlobalAppendShape(i)||len(i.Inputs)!=2||len(i.Results)!=1||
        len(i.Places)!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("append"){return false}
    assignments:=e.defaultGlobalAppend.assignments(p,f,i.Span)
    if len(assignments)!=1{return false}
    a:=assignments[0]
    if a==nil||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return false}
    c,ok:=a.Rhs[0].(*ast.CallExpr)
    if !ok||p.SpanNode(c)!=i.Span||c.Ellipsis.IsValid()||len(c.Args)!=2{return false}
    source,inst:=typedIRMethodSiteSourceOwner(b,f,c)
    if source==nil||inst==nil||source!=p.SourcePackage(f.Package)||source.Info==nil||inst.Decl!=f.Decl||
        f.Decl.Name==nil||source.Info.Defs[f.Decl.Name]!=inst.Origin||p.Symbols[f.Symbol].Object!=inst.Origin{return false}
    builtin,bok:=c.Fun.(*ast.Ident);lhs,lok:=a.Lhs[0].(*ast.SelectorExpr);rhs,rok:=c.Args[0].(*ast.SelectorExpr);arg,aok:=c.Args[1].(*ast.Ident)
    if !bok||!lok||!rok||!aok||source.Info.Uses[builtin]!=types.Universe.Lookup("append"){return false}
    _,_,lexical:=typedIRProcessLexicalBinding(source.Info,p.Files[f.File].AST,builtin)
    if lexical!=types.Universe.Lookup("append"){return false}
    lx,lxok:=lhs.X.(*ast.Ident);rx,rxok:=rhs.X.(*ast.Ident)
    if !lxok||!rxok{return false}
    base,baseSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,source,lx);if !ok{return false}
    same,sameSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,source,rx);if !ok||same!=base||sameSlot!=baseSlot{return false}
    element,elementSlot,ok:=typedIRDefaultPointerFieldAppendSlot(p,b,f,source,arg);if !ok{return false}
    ptr,ok:=types.Unalias(base.Type()).(*types.Pointer);if !ok{return false}
    record,ok:=types.Unalias(ptr.Elem()).Underlying().(*types.Struct);if !ok{return false}
    sel:=source.Info.Selections[lhs]
    if sel==nil||len(sel.Index())!=1{return false}
    ordinal:=sel.Index()[0]
    if ordinal<0||ordinal>=record.NumFields(){return false}
    field:=record.Field(ordinal)
    if field==nil||field.Embedded()||field.Name()=="_"||field!=sel.Obj(){return false}
    sl,ok:=types.Unalias(field.Type()).Underlying().(*types.Slice);if !ok||!types.Identical(sl.Elem(),element.Type()){return false}
    if _,ok:=types.Unalias(sl.Elem()).Underlying().(*types.Struct);!ok{return false}
    facts,ok:=concreteGoMemoryLayout(sl.Elem(),types.SizesFor("gc","amd64"))
    if !ok||facts.Width<=0||p.GoSizes.Sizeof(sl.Elem())!=facts.Width||p.GoSizes.Alignof(sl.Elem())!=facts.Alignment{return false}
    sameType:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
    result:=i.Results[0]
    if !sameType(i.Type,field.Type())||!typedIRProcessIdentical(typedIRDefaultGlobalAppendType(p,f,result),field.Type())||
        !typedIRProcessIdentical(typedIRDefaultGlobalAppendType(p,f,i.Inputs[0]),field.Type())||
        !typedIRProcessIdentical(typedIRDefaultGlobalAppendType(p,f,i.Inputs[1]),sl.Elem()){return false}
    // Actual ordered LHS pointer sample, RHS pointer sample, slice
    // descriptor load, aggregate local sample, append, then assignment.
    // No intervening operation may change either sampled pointer or
    // invoke an observer before the assignment. Existing memory lowering
    // retains both physical places and their ordinary pointer semantics.
    left,right,header,operand,store:=block.Instrs[at-4],block.Instrs[at-3],block.Instrs[at-2],block.Instrs[at-1],block.Instrs[at+1]
    if len(left.Results)!=1||len(right.Results)!=1||left.Results[0]==right.Results[0]||
        !typedIRDefaultPointerFieldAppendLoad(p,f,left,left.Results[0],lx,base,baseSlot)||
        !typedIRDefaultPointerFieldAppendLoad(p,f,right,right.Results[0],rx,base,baseSlot)||
        !typedIRDefaultPointerFieldAppendLoad(p,f,operand,i.Inputs[1],arg,element,elementSlot){return false}
    if !typedIRDefaultGlobalAppendShape(header)||header.Op!=IRLoad||header.Span!=p.SpanNode(rhs)||
        len(header.Inputs)!=0||len(header.Results)!=1||header.Results[0]!=i.Inputs[0]||len(header.Places)!=1||header.Type!=i.Type||
        !typedIRDefaultPointerFieldAppendPlace(p,f,source,rhs,header.Places[0],right.Results[0],ptr,field,ordinal){return false}
    if !typedIRDefaultGlobalAppendShape(store)||store.Op!=IRStore||store.Span!=p.SpanNode(a)||len(store.Results)!=0||
        len(store.Inputs)!=1||store.Inputs[0]!=result||len(store.Places)!=1||
        !typedIRDefaultPointerFieldAppendPlace(p,f,source,lhs,store.Places[0],left.Results[0],ptr,field,ordinal){return false}
    defs,uses:=0,0
    for _,pl:=range f.Places[1:]{if pl.Base==result||pl.Index==result{return false}}
    for _,bb:=range f.Blocks[1:]{
        for j,r:=range bb.Instrs{
            if r.Callee==result{return false};for _,s:=range r.SelectCases{if s.Channel==result||s.Send==result{return false}}
            for _,v:=range r.Results{if v==result{if bb.ID!=block.ID||j!=at{return false};defs++}}
            for _,v:=range r.Inputs{if v==result{if bb.ID!=block.ID||j!=at+1{return false};uses++}}
        }
        for _,v:=range bb.Term.Inputs{if v==result{return false}}
    }
    return defs==1&&uses==1&&typedIRDefaultPointerFieldAppendSerial(p)
}

func(e irRustEmitter) defaultPointerFieldAppendClasses(i IRInstr)string{
    if !e.defaultPointerFieldAppendSite(i)||!typedIRDefaultPointerFieldAppendSDK(e.p){return ""}
    return e.defaultGlobalAppend.get(e.p)
}
