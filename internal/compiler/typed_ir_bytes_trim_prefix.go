package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strconv"
)

// A descriptor-preserving result, not a new bytes import owner. No byte
// storage is allocated by TrimPrefix; the original first evaluated slice
// (or its suffix view) is returned. Keep input and prefix samples distinct.
type typedIRBytesTrimPrefixReceipt struct {
    site *typedIRCheckedExternalFunctionSite
    first, second, literal typedIRFormatFloatPoint
    firstSlot, secondSlot IRSymbolID
    rawPrefix string
    sourceHash string
}

func(q *typedIRBytesProvider) trimPrefixLocal(b *typedIRInstanceBindings,f *IRFunction,
    frame *typedIRFormatFloatFrame,at typedIRFormatFloatPoint,expr ast.Expr,v IRValueID)(typedIRFormatFloatPoint,IRSymbolID,bool){
    var no typedIRFormatFloatPoint
    p:=q.program
    src:=p.SourcePackage(f.Package)
    id,ok:=ast.Unparen(expr).(*ast.Ident)
    if !ok||src==nil||src.Info==nil{return no,0,false}
    obj,ok:=src.Info.Uses[id].(*types.Var)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||obj.Pkg()!=src.Type||obj.Parent()==src.Type.Scope()||
        !types.Identical(obj.Type(),byts)||!types.Identical(src.Info.TypeOf(id),byts){return no,0,false}
    if !q.valueMatches(f,v,byts){return no,0,false}
    op,point,ok:=frame.producer(f,v,at)
    if !ok||op.Op!=IRLoad||op.Span!=p.SpanNode(id)||op.Type!=f.Values[v].Type||
        len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=v{return no,0,false}
    // Other instruction fields may not hide a second executable operation.
    clean:=op; clean.Places=nil
    if !typedIRStockSampledIntegerOp(clean,v,op.Type,IRLoad,token.ILLEGAL,0){return no,0,false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return no,0,false}
    owned:=false
    for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,s:=range group{if s==slot{owned=true}}}
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,s:=range group{if s==slot{return no,0,false}}}
    sym:=p.Symbols[slot]
    placeID:=op.Places[0]
    if !owned||sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||
        sym.Global||sym.External||sym.Type!=f.Values[v].Type||placeID==0||int(placeID)>=len(f.Places){return no,0,false}
    place:=f.Places[placeID]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=slot||place.Type!=sym.Type||
        place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=p.SpanNode(id){return no,0,false}
    return point,slot,true
}

// The only nonlocal prefix accepted is the actual immediate conversion of
// a checked string literal to []byte. Its temporary descriptor has no
// other consumer; its capacity/identity cannot acquire a new observer.
func(q *typedIRBytesProvider) trimPrefixLiteral(f *IRFunction,frame *typedIRFormatFloatFrame,
    at typedIRFormatFloatPoint,expr ast.Expr,v IRValueID)(typedIRFormatFloatPoint,typedIRFormatFloatPoint,string,bool){
    var no typedIRFormatFloatPoint
    p:=q.program
    src:=p.SourcePackage(f.Package)
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||src==nil||src.Info==nil||
        !src.Info.Types[call.Fun].IsType(){return no,no,"",false}
    lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||lit.Kind!=token.STRING||!types.Identical(src.Info.TypeOf(call),byts)||
        !q.valueMatches(f,v,byts){return no,no,"",false}
    raw,err:=strconv.Unquote(lit.Value)
    tv:=src.Info.Types[lit]
    if err!=nil||tv.Value==nil||tv.Value.Kind()!=constant.String||constant.StringVal(tv.Value)!=raw{return no,no,"",false}
    op,point,ok:=frame.producer(f,v,at)
    if !ok||op.Span!=p.SpanNode(call)||!typedIRStockSampledIntegerOp(op,v,f.Values[v].Type,IRConvert,token.ILLEGAL,1){return no,no,"",false}
    inner:=op.Inputs[0]
    root,sample,ok:=frame.producer(f,inner,point)
    if !ok||root.Op!=IRConst||root.Span!=p.SpanNode(lit)||root.Constant==nil||
        root.Constant.Kind()!=constant.String||constant.StringVal(root.Constant)!=raw||
        root.Type!=f.Values[inner].Type{return no,no,"",false}
    actual,err:=irInterfaceValueType(p,f,inner)
    if err!=nil||!types.Identical(actual,tv.Type){return no,no,"",false}
    clean:=root; clean.Constant=nil
    if !typedIRStockSampledIntegerOp(clean,inner,root.Type,IRConst,token.ILLEGAL,0){return no,no,"",false}
    // Count all physical value-bearing fields, including select rows and
    // places, not just simple call inputs.
    uses:=0
    count:=func(x IRValueID){if x==v{uses++}}
    for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        for _,x:=range i.Inputs{count(x)};count(i.Callee)
        for _,c:=range i.SelectCases{count(c.Channel);count(c.Send)}
    };for _,x:=range block.Term.Inputs{count(x)}}
    for _,place:=range f.Places{count(place.Base);count(place.Index)}
    if uses!=1{return no,no,"",false}
    return point,sample,raw,true
}

func(q *typedIRBytesProvider) proveTrimPrefix(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,row int)(*typedIRBytesTrimPrefixReceipt,error){
    if q==nil||q.program==nil||q.stock==nil||b==nil||b.Program!=q.program||f==nil||block==0||
        int(block)>=len(f.Blocks)||row<0||row>=len(f.Blocks[block].Instrs){return nil,fmt.Errorf("missing actual checked byte TrimPrefix owner")}
    p:=q.program
    i:=f.Blocks[block].Instrs[row]
    fail:=func()(*typedIRBytesTrimPrefixReceipt,error){
        return nil,irUnsupported(i.Span,"byte TrimPrefix requires an existing ordinary HasPrefix owner and exact sampled slice descriptors")
    }
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRChannelOrdinaryOwnership(p)||
        p.pureSDKDiagnostic!=nil||typedIRHasGoSource(p)||p.Compiler==nil||p.Compiler.ext==nil||
        i.Op!=IRCall||len(i.SelectCases)!=0||i.SelectDefault||len(i.Inputs)!=2||len(i.Results)!=1{return fail()}
    meta,ok:=p.StockProfile.packages["bytes"]
    if !ok||!meta.Standard||!meta.Goroot||meta.ForTest!=""||!filepath.IsAbs(meta.Export){return fail()}
    export,err:=filepath.EvalSymlinks(meta.Export)
    st,statErr:=os.Lstat(meta.Export)
    if err!=nil||export!=meta.Export||statErr!=nil||!st.Mode().IsRegular(){return fail()}
    canonical,err:=p.Compiler.ext.Import("bytes")
    if err!=nil||canonical!=q.stock||!q.stock.Complete(){return fail()}
    source:=p.SourcePackage(f.Package)
    origin,_:=q.symbol(i.Symbol).(*types.Func)
    if source==nil||source.Type==nil||!q.owners[source.Type]||origin==nil||
        origin!=q.stock.Scope().Lookup("TrimPrefix"){return fail()}
    // A separate actual directly checked HasPrefix call must already own
    // this source's bytes import. The operation being added cannot grant it.
    prefix,_:=q.stock.Scope().Lookup("HasPrefix").(*types.Func)
    owner:=false
    for _,other:=range p.Functions{
        if p.SourcePackage(other.Package)!=source{continue}
        for j,body:=range other.Blocks{if j==0{continue};for k,op:=range body.Instrs{
            if q.symbol(op.Symbol)!=prefix{continue}
            if _,err:=q.checkCall(other,op);err!=nil{continue}
            if _,err:=typedIRCheckedDirectDependencyFunctionCall(b,other,body.ID,k,prefix);err==nil{owner=true}
        }}
    }
    if !owner{return fail()}
    site,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,row,origin)
    if err!=nil{return nil,err}
    if site.source!=source||len(site.expression.Args)!=2{return fail()}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    sig:=site.signature
    if sig.Params().Len()!=2||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),byts)||
        !types.Identical(sig.Params().At(1).Type(),byts)||!types.Identical(sig.Results().At(0).Type(),byts){return fail()}
    file:=p.Files[i.Span.File]
    if !filepath.IsAbs(file.Physical)||len(file.Source)==0{return fail()}
    physical,err:=filepath.EvalSymlinks(file.Physical)
    info,statErr:=os.Lstat(file.Physical)
    if err!=nil||physical!=file.Physical||statErr!=nil||!info.Mode().IsRegular(){return fail()}
    raw,err:=os.ReadFile(file.Physical)
    if err!=nil||!bytes.Equal(raw,file.Source){return fail()}
    rawNode:=func(n ast.Node,want string)bool{
        s:=p.SpanNode(n)
        return s.File==i.Span.File&&s.Start>=0&&s.End>=s.Start&&s.End<=len(raw)&&string(raw[s.Start:s.End])==want
    }
    firstID,ok:=ast.Unparen(site.expression.Args[0]).(*ast.Ident)
    if !ok||!rawNode(firstID,firstID.Name){return fail()}
    switch x:=ast.Unparen(site.expression.Args[1]).(type){
    case *ast.Ident:
        if !rawNode(x,x.Name){return fail()}
    case *ast.CallExpr:
        if len(x.Args)!=1{return fail()}
        lit,ok:=ast.Unparen(x.Args[0]).(*ast.BasicLit)
        if !ok||!rawNode(lit,lit.Value){return fail()}
    default:return fail()
    }

    frame:=typedIRStockScalarProducerFrame(p,f,nil)
    if frame==nil{return fail()}
    at:=typedIRFormatFloatPoint{block:block,row:row}
    first,firstSlot,ok:=q.trimPrefixLocal(b,f,frame,at,site.expression.Args[0],i.Inputs[0])
    if !ok{return fail()}
    second,secondSlot,ok:=q.trimPrefixLocal(b,f,frame,at,site.expression.Args[1],i.Inputs[1])
    var literal typedIRFormatFloatPoint
    var rawPrefix string
    if !ok{second,literal,rawPrefix,ok=q.trimPrefixLiteral(f,frame,at,site.expression.Args[1],i.Inputs[1])}
    if !ok||first.block!=second.block||first.row>=second.row||
        secondSlot==0&&(literal.block!=first.block||first.row>=literal.row){return fail()}
    return &typedIRBytesTrimPrefixReceipt{site:site,first:first,second:second,literal:literal,
        firstSlot:firstSlot,secondSlot:secondSlot,rawPrefix:rawPrefix,sourceHash:externalSHA(raw)},nil
}

func(q *typedIRBytesProvider) checkTrimPrefix(f *IRFunction,i IRInstr)error{
    var old *typedIRBytesTrimPrefixReceipt
    for _,r:=range q.trimPrefixSites{
        if r!=nil&&r.site!=nil&&r.site.caller==f&&reflect.DeepEqual(r.site.instruction,i){
            if old!=nil{return irUnsupported(i.Span,"repeated exact byte TrimPrefix site")}
            old=r
        }
    }
    if old==nil{return irUnsupported(i.Span,"missing prepared exact byte TrimPrefix site")}
    now,err:=q.proveTrimPrefix(old.site.bindings,f,old.site.block,old.site.index)
    if err!=nil{return err}
    if !old.site.same(now.site)||old.first!=now.first||old.second!=now.second||old.literal!=now.literal||
        old.firstSlot!=now.firstSlot||old.secondSlot!=now.secondSlot||old.rawPrefix!=now.rawPrefix||old.sourceHash!=now.sourceHash{
        return irUnsupported(i.Span,"changed checked byte TrimPrefix site")
    }
    return nil
}

func(q *typedIRBytesProvider) revalidateTrimPrefix()error{
    if q==nil||q.stock==nil{return nil}
    origin:=q.stock.Scope().Lookup("TrimPrefix")
    seen:=0
    if origin!=nil{for _,f:=range q.program.Functions{for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if q.symbol(op.Symbol)==origin{
            if err:=q.checkTrimPrefix(f,op);err!=nil{return err}
            seen++
        }
    }}}}
    if seen!=len(q.trimPrefixSites){return fmt.Errorf("changed exact byte TrimPrefix site roster")}
    return nil
}

func typedIRBytesTrimPrefixExpression(a,b string)string{
    return fmt.Sprintf("{ let __rg_a = (%s).clone(); let __rg_b = (%s).clone(); let __rg_n = __rg_b.len(); let mut __rg_match = __rg_a.len() >= __rg_n; if __rg_match { for __rg_i in 0..__rg_n { if __rg_a.get(__rg_i) != __rg_b.get(__rg_i) { __rg_match = false; break; } } } if __rg_match { __rg_a.view(Some(__rg_n), None, None) } else { __rg_a } }",a,b)
}
