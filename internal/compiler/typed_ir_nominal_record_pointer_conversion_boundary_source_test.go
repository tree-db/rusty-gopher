package compiler

import (
    "errors"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Measure the current ordinary checked pointer-conversion boundary.
// Both pointee records have identical underlying field identities and
// types ignoring their distinct source tags. Go permits the conversion
// between unnamed pointers to the distinct named records without unsafe.
// This source is not run and this test grants no alias/rendering authority.
func TestTypedIRNominalRecordPointerConversionCurrentSourceBoundary(t *testing.T){
    root:=t.TempDir()
    source:="package main\n"+
        "type Cell struct{ n int }\n"+
        "type A struct { data []byte `rg:\"a\"`; link *Cell; count int }\n"+
        "type B struct { data []byte `rg:\"b\"`; link *Cell; count int }\n"+
        "func main(){\n"+
        " raw:=[]byte{7,9}; cell:=&Cell{n:12}; p:=&A{data:raw,link:cell,count:5};\n"+
        " converted:=(*B)(p); converted.count=19; converted.data[0]=8; converted.link.n=23;\n"+
        " back:=(*A)(converted); println(back==p,p.count==19,raw[0]==8,cell.n==23);\n"+
        " var absent *A; nilB:=(*B)(absent); println(nilB==nil);\n"+
        "}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/nominalpointerboundary\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary checked source and locally verified IR",e)}
    var main *IRFunction
    for _,f:=range p.Functions{
        if f!=nil&&f.Decl!=nil&&f.Decl.Name!=nil&&f.Decl.Name.Name=="main"{
            if main!=nil{t.Fatal("actual unique original main")}
            main=f
        }
    }
    if main==nil{t.Fatal("actual ordinary selected main")}
    inst:=b.Graph.Instance(main.Instance)
    if inst==nil||inst.Decl!=main.Decl||inst.Package==nil||inst.Package.Info==nil||
        inst.Package.Type==nil||main.Closure!=0||main.ManualAdapter!=0{
        t.Fatal("actual ordinary original checked source frame")
    }
    info:=inst.Package.Info
    records:=map[string]*types.Named{}
    for _,name:=range []string{"A","B"}{
        obj,ok:=inst.Package.Type.Scope().Lookup(name).(*types.TypeName)
        if !ok||obj==nil||obj.IsAlias(){t.Fatal("actual named record declaration",name)}
        named,ok:=obj.Type().(*types.Named)
        if !ok||named.Obj()!=obj{t.Fatal("actual nominal record type",name)}
        records[name]=named
    }
    a,bType:=records["A"],records["B"]
    sa,ok:=a.Underlying().(*types.Struct)
    sb,ok2:=bType.Underlying().(*types.Struct)
    if !ok||!ok2||sa.NumFields()!=3||sb.NumFields()!=3||
        types.Identical(a,bType)||types.Identical(sa,sb)||!types.IdenticalIgnoreTags(sa,sb)||
        sa.Tag(0)==sb.Tag(0)||sa.Tag(0)!="rg:\"a\""||sb.Tag(0)!="rg:\"b\""||len(inst.Package.Type.Imports())!=0{
        t.Fatal("actual distinct source tags and otherwise identical underlying record types")
    }
    for j:=0;j<sa.NumFields();j++{
        if sa.Field(j).Id()!=sb.Field(j).Id()||!types.Identical(sa.Field(j).Type(),sb.Field(j).Type()){
            t.Fatal("actual identical field identities, ordinals and types",j)
        }
    }
    pa,pb:=types.NewPointer(a),types.NewPointer(bType)
    if types.Identical(pa,pb)||!types.ConvertibleTo(pa,pb)||!types.ConvertibleTo(pb,pa){
        t.Fatal("actual legal Go pointer conversion with distinct nominal pointees")
    }
    type sourceCall struct {
        call *ast.CallExpr
        arg *ast.Ident
        obj *types.Var
        from,to types.Type
    }
    calls:=map[IRSpan]sourceCall{}
    counts:=map[string]int{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok||!info.Types[call.Fun].IsType()||len(call.Args)!=1{return true}
        arg,ok:=call.Args[0].(*ast.Ident)
        from,to:=info.TypeOf(call.Args[0]),info.TypeOf(call)
        if !ok||from==nil||to==nil||
            !(types.Identical(from,pa)&&types.Identical(to,pb)||types.Identical(from,pb)&&types.Identical(to,pa)){return true}
        obj,ok:=info.Uses[arg].(*types.Var)
        if !ok||obj==nil||!types.Identical(obj.Type(),from)||!types.ConvertibleTo(from,to){
            t.Fatal("actual original checked pointer conversion argument")
        }
        span:=p.SpanNode(call)
        if span.File==0||calls[span].call!=nil{t.Fatal("actual unique pointer conversion source")}
        calls[span]=sourceCall{call,arg,obj,from,to}
        counts[arg.Name]++
        return true
    })
    if len(calls)!=3||counts["p"]!=1||counts["converted"]!=1||counts["absent"]!=1{
        t.Fatal("actual distinct forward, backward and nil source conversions")
    }
    type actualConversion struct{ row sourceCall; op IRInstr }
    actual:=map[IRSpan]actualConversion{}
    var first actualConversion
    for _,block:=range main.Blocks[1:]{for j,i:=range block.Instrs{
        source:=calls[i.Span]
        if i.Op!=IRConvert||source.call==nil{continue}
        if actual[i.Span].row.call!=nil||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0{
            t.Fatal("actual one checked ordinary pointer conversion IR")
        }
        valueType:=func(v IRValueID)types.Type{
            if v==0||int(v)>=len(main.Values){return nil}
            id:=main.Values[v].Type
            if id==0||int(id)>=len(p.Types){return nil}
            return p.Types[id].Go
        }
        if !types.Identical(valueType(i.Inputs[0]),source.from)||!types.Identical(valueType(i.Results[0]),source.to)||
            i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,source.to){
            t.Fatal("actual exact distinct nominal checked pointer input/result types")
        }
        slot:=b.locals[main.Instance][source.obj]
        if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=source.obj{
            t.Fatal("actual original local pointer slot")
        }
        sample:=0
        for k,x:=range block.Instrs{
            if x.Op!=IRLoad||len(x.Results)!=1||x.Results[0]!=i.Inputs[0]{continue}
            if k>=j||x.Span!=p.SpanNode(source.arg)||len(x.Places)!=1||x.Places[0]==0||
                int(x.Places[0])>=len(main.Places){
                t.Fatal("actual original evaluated pointer sample before conversion")
            }
            place:=main.Places[x.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol!=slot||place.Parent!=0||place.Base!=0||place.Span!=x.Span{
                t.Fatal("actual exact original pointer argument place")
            }
            sample++
        }
        if sample!=1{t.Fatal("actual unique evaluated pointer input")}
        row:=actualConversion{source,i}
        if source.arg.Name=="p"{first=row}
        actual[i.Span]=row
    }}
    if len(actual)!=3||first.row.call==nil{t.Fatal("actual complete typed conversion source census")}
    // The authored legal source observes alias, not a record copy.
    // Authenticate the three original stores and the converted-back
    // identity and nil comparisons in the independently verified IR.
    var converted *types.Var
    for _,row:=range calls{if row.arg.Name=="converted"{converted=row.obj}}
    if converted==nil{t.Fatal("actual converted pointer object")}
    stores:=map[IRSpan]IRPlaceKind{}
    compares:=map[IRSpan]IROp{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.AssignStmt:
            if x.Tok!=token.ASSIGN||len(x.Lhs)!=1{return true}
            left:=x.Lhs[0]
            expr:=left
            for {
                switch part:=expr.(type){
                case *ast.SelectorExpr:expr=part.X;continue
                case *ast.IndexExpr:expr=part.X;continue
                }
                break
            }
            root,ok:=expr.(*ast.Ident)
            if !ok||info.Uses[root]!=converted{return true}
            switch left.(type){
            case *ast.SelectorExpr:stores[p.SpanNode(x)]=IRPlaceField
            case *ast.IndexExpr:stores[p.SpanNode(x)]=IRPlaceIndex
            }
        case *ast.BinaryExpr:
            if x.Op!=token.EQL{return true}
            lhs,ok:=x.X.(*ast.Ident)
            rhs,ok2:=x.Y.(*ast.Ident)
            if !ok||!ok2{return true}
            if lhs.Name=="back"&&rhs.Name=="p"&&types.Identical(info.TypeOf(lhs),pa)&&types.Identical(info.TypeOf(rhs),pa){
                compares[p.SpanNode(x)]=IRBinary
            }
            if lhs.Name=="nilB"&&rhs.Name=="nil"&&types.Identical(info.TypeOf(lhs),pb)&&info.Uses[rhs]==types.Universe.Lookup("nil"){
                compares[p.SpanNode(x)]=IRIsNil
            }
        }
        return true
    })
    if len(stores)!=3||len(compares)!=2{t.Fatal("actual source alias mutation, converted-back identity and nil observations")}
    storeCount,comparisonCount:=0,0
    for _,block:=range main.Blocks[1:]{for _,i:=range block.Instrs{
        if expected,ok:=stores[i.Span];ok&&i.Op==IRStore{
            if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(main.Places)||main.Places[i.Places[0]].Kind!=expected{
                t.Fatal("actual converted pointer field or indexed header store")
            }
            storeCount++
        }
        if expected,ok:=compares[i.Span];ok&&i.Op==expected{
            if i.Token!=token.EQL||len(i.Results)!=1{t.Fatal("actual selected identity or nil comparison")}
            comparisonCount++
        }
    }}
    if storeCount!=3||comparisonCount!=2{t.Fatal("actual complete alias and pointer comparison IR observations")}
    if e=verifyTypedIRFunction(p,main);e!=nil{t.Fatal("actual independently verified ordinary local typed IR",e)}
    // Record the real current renderer boundary, derived from both
    // selected concrete Go pointee carriers. Do not accept a different
    // source refusal or represent either record pointer by an unsafe cast.
    renderer:=irRustEmitter{p:p,interfaces:q,fn:main}
    fromID:=main.Values[first.op.Inputs[0]].Type
    toID:=main.Values[first.op.Results[0]].Type
    from,e:=renderer.rustType(fromID)
    if e!=nil{t.Fatal("actual existing ordinary source pointer carrier",e)}
    to,e:=renderer.rustType(toID)
    if e!=nil||from==to||!strings.HasPrefix(from,"crate::go_memory::Ptr<")||!strings.HasPrefix(to,"crate::go_memory::Ptr<"){
        t.Fatal("actual distinct nominal ordinary pointer carriers",from,to,e)
    }
    want:=fmt.Sprintf("typed-ir conversion %s -> %s not yet lowered",from,to)
    e=emitTypedIR(p,q)
    var located *irRustError
    if e==nil||!errors.As(e,&located)||located==nil||located.span!=first.op.Span||
        !strings.Contains(located.Error(),want)||len(p.Compiler.files["src/go/main.rs"])!=0{
        t.Fatal("expected actual located ordinary nominal pointer conversion boundary, not emission",e)
    }
}
