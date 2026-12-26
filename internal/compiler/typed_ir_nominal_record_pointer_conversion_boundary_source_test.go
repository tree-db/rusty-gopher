package compiler

import (
    "errors"
    "fmt"
    "go/ast"
    "go/constant"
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
        destination *types.Var
        assignment *ast.AssignStmt
    }
    calls:=map[IRSpan]sourceCall{}
    counts:=map[string]int{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        assign,ok:=n.(*ast.AssignStmt)
        if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return true}
        call,ok:=assign.Rhs[0].(*ast.CallExpr)
        if !ok||!info.Types[call.Fun].IsType()||len(call.Args)!=1{return true}
        arg,ok:=call.Args[0].(*ast.Ident)
        from,to:=info.TypeOf(call.Args[0]),info.TypeOf(call)
        if !ok||from==nil||to==nil||
            !(types.Identical(from,pa)&&types.Identical(to,pb)||types.Identical(from,pb)&&types.Identical(to,pa)){return true}
        obj,ok:=info.Uses[arg].(*types.Var)
        if !ok||obj==nil||!types.Identical(obj.Type(),from)||!types.ConvertibleTo(from,to){
            t.Fatal("actual original checked pointer conversion argument")
        }
        lhs,ok:=assign.Lhs[0].(*ast.Ident)
        if !ok{t.Fatal("actual original converted local declaration")}
        destination,ok:=info.Defs[lhs].(*types.Var)
        if !ok||destination==nil||!types.Identical(destination.Type(),to){t.Fatal("actual checked conversion destination")}
        span:=p.SpanNode(call)
        if span.File==0||calls[span].call!=nil{t.Fatal("actual unique pointer conversion source")}
        calls[span]=sourceCall{call,arg,obj,from,to,destination,assign}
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
        targetSlot:=b.locals[main.Instance][source.destination]
        if targetSlot==0||int(targetSlot)>=len(p.Symbols)||p.Symbols[targetSlot].Object!=source.destination||
            !types.Identical(p.Types[p.Symbols[targetSlot].Type].Go,source.to){t.Fatal("actual intended original destination slot")}
        stored:=0
        for _,bb:=range main.Blocks[1:]{for k,op:=range bb.Instrs{
            if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(main.Places){continue}
            pl:=main.Places[op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=targetSlot{continue}
            if bb.ID!=block.ID||k<=j||op.Span!=p.SpanNode(source.assignment)||
                len(op.Inputs)!=1||op.Inputs[0]!=i.Results[0]||pl.Parent!=0||pl.Base!=0{
                t.Fatal("actual selected conversion result must initialize its exact source local")
            }
            stored++
        }}
        if stored!=1{t.Fatal("actual unique selected converted destination initialization")}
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

    stores:=map[IRSpan]*ast.AssignStmt{}
    compares:=map[IRSpan]*ast.BinaryExpr{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.AssignStmt:
            if x.Tok!=token.ASSIGN||len(x.Lhs)!=1{return true}
            expr:=x.Lhs[0]
            for {
                switch part:=expr.(type){
                case *ast.SelectorExpr:expr=part.X;continue
                case *ast.IndexExpr:expr=part.X;continue
                }
                break
            }
            root,ok:=expr.(*ast.Ident)
            if !ok||info.Uses[root]!=converted{return true}
            stores[p.SpanNode(x)]=x
        case *ast.BinaryExpr:
            if x.Op!=token.EQL{return true}
            lhs,ok:=x.X.(*ast.Ident)
            rhs,ok2:=x.Y.(*ast.Ident)
            if !ok||!ok2{return true}
            if lhs.Name=="back"&&rhs.Name=="p"&&types.Identical(info.TypeOf(lhs),pa)&&types.Identical(info.TypeOf(rhs),pa){
                compares[p.SpanNode(x)]=x
            }
            if lhs.Name=="nilB"&&rhs.Name=="nil"&&types.Identical(info.TypeOf(lhs),pb)&&info.Uses[rhs]==types.Universe.Lookup("nil"){
                compares[p.SpanNode(x)]=x
            }
        }
        return true
    })
    if len(stores)!=3||len(compares)!=2{t.Fatal("actual source alias mutation, converted-back identity and nil observations")}
    // Check the original local identity all the way through sampled
    // SSA loads and actual projected places. A same-typed alternate
    // base or comparator slot is not evidence for this source.
    var placeSource func(ast.Expr,IRPlaceID,IRBlockID,int)bool
    var loadSource func(ast.Expr,IRValueID,IRBlockID,int)bool
    loadSource=func(expr ast.Expr,value IRValueID,block IRBlockID,before int)bool{
        if value==0||int(value)>=len(main.Values){return false}
        valueID:=main.Values[value].Type
        if valueID==0||int(valueID)>=len(p.Types)||!types.Identical(p.Types[valueID].Go,info.TypeOf(expr)){return false}
        found:=0
        for _,bb:=range main.Blocks[1:]{for j,i:=range bb.Instrs{
            for _,v:=range i.Results{if v==value{
                if bb.ID!=block||j>=before||i.Op!=IRLoad||i.Span!=p.SpanNode(expr)||
                    len(i.Results)!=1||len(i.Places)!=1||!placeSource(expr,i.Places[0],block,j){return false}
                found++
            }}
        }}
        return found==1
    }
    placeSource=func(expr ast.Expr,id IRPlaceID,block IRBlockID,before int)bool{
        if id==0||int(id)>=len(main.Places){return false}
        pl:=main.Places[id]
        if pl.Span!=p.SpanNode(expr)||pl.Type==0||int(pl.Type)>=len(p.Types)||
            !types.Identical(p.Types[pl.Type].Go,info.TypeOf(expr)){return false}
        switch x:=expr.(type){
        case *ast.Ident:
            obj,ok:=info.Uses[x].(*types.Var)
            if !ok||obj==nil{return false}
            slot:=b.locals[main.Instance][obj]
            return slot!=0&&int(slot)<len(p.Symbols)&&p.Symbols[slot].Object==obj&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0
        case *ast.SelectorExpr:
            sel:=info.Selections[x]
            if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||
                pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=sel.Index()[0]||
                pl.Parent==0||int(pl.Parent)>=len(main.Places)||pl.Base!=0{return false}
            if ptr,ok:=info.TypeOf(x.X).Underlying().(*types.Pointer);ok{
                parent:=main.Places[pl.Parent]
                if parent.Kind!=IRPlaceDeref||parent.Parent!=0||parent.Base==0||
                    parent.Type==0||int(parent.Type)>=len(p.Types)||!types.Identical(p.Types[parent.Type].Go,ptr.Elem())||
                    parent.Span!=p.SpanNode(x){return false}
                return loadSource(x.X,parent.Base,block,before)
            }
            return placeSource(x.X,pl.Parent,block,before)
        case *ast.IndexExpr:
            if _,ok:=info.TypeOf(x.X).Underlying().(*types.Slice);!ok||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Base==0||
                pl.Index==0||!loadSource(x.X,pl.Base,block,before){return false}
            checked:=info.Types[x.Index].Value
            if checked==nil||checked.Kind()!=constant.Int{return false}
            found:=0
            for _,bb:=range main.Blocks[1:]{for j,i:=range bb.Instrs{
                if len(i.Results)==1&&i.Results[0]==pl.Index{
                    if bb.ID!=block||j>=before||i.Op!=IRConst||i.Span!=p.SpanNode(x.Index)||
                        i.Constant==nil||!constant.Compare(i.Constant,token.EQL,checked){return false}
                    found++
                }
            }}
            return found==1
        }
        return false
    }
    storeCount,comparisonCount:=0,0
    storeCounts:=map[IRSpan]int{}
    comparisonCounts:=map[IRSpan]int{}
    for _,bb:=range main.Blocks[1:]{for j,i:=range bb.Instrs{
        if source:=stores[i.Span];source!=nil&&i.Op==IRStore{
            if len(i.Places)!=1||len(i.Inputs)!=1||len(source.Rhs)!=1||!placeSource(source.Lhs[0],i.Places[0],bb.ID,j){
                t.Fatal("actual original converted pointer field or indexed header store provenance")
            }
            checked:=info.Types[source.Rhs[0]].Value
            value:=i.Inputs[0]
            if checked==nil||checked.Kind()!=constant.Int||value==0||int(value)>=len(main.Values){
                t.Fatal("actual checked typed alias mutation RHS literal")
            }
            valueType:=main.Values[value].Type
            placeType:=main.Places[i.Places[0]].Type
            if valueType==0||placeType==0||int(valueType)>=len(p.Types)||int(placeType)>=len(p.Types)||
                !types.Identical(p.Types[valueType].Go,p.Types[placeType].Go){
                t.Fatal("actual typed literal stored in matching converted field/place")
            }
            producers:=0
            for _,producerBlock:=range main.Blocks[1:]{for k,producer:=range producerBlock.Instrs{
                for _,result:=range producer.Results{if result==value{
                    if producerBlock.ID!=bb.ID||k>=j||producer.Op!=IRConst||len(producer.Results)!=1||
                        producer.Span!=p.SpanNode(source.Rhs[0])||producer.Constant==nil||
                        producer.Constant.Kind()!=constant.Int||!constant.Compare(producer.Constant,token.EQL,checked){
                        t.Fatal("actual one evaluated original alias-mutation literal before store")
                    }
                    producers++
                }}
            }}
            if producers!=1{t.Fatal("actual unique checked source RHS producer")}
            storeCounts[i.Span]++
            storeCount++
        }
        if source:=compares[i.Span];source!=nil&&(i.Op==IRBinary||i.Op==IRIsNil){
            if i.Token!=token.EQL||len(i.Results)!=1{t.Fatal("actual selected identity or nil comparison")}
            if id,ok:=source.Y.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){
                if i.Op!=IRIsNil||len(i.Inputs)!=1||!loadSource(source.X,i.Inputs[0],bb.ID,j){
                    t.Fatal("actual original converted nil destination sample")
                }
            }else{
                if i.Op!=IRBinary||len(i.Inputs)!=2||!loadSource(source.X,i.Inputs[0],bb.ID,j)||
                    !loadSource(source.Y,i.Inputs[1],bb.ID,j){
                    t.Fatal("actual converted-back and original pointer slots sampled for identity")
                }
            }
            comparisonCounts[i.Span]++
            comparisonCount++
        }
    }}
    if storeCount!=3||comparisonCount!=2{t.Fatal("actual complete alias and pointer comparison IR observations")}
    for span:=range stores{if storeCounts[span]!=1{t.Fatal("actual exactly one validated IRStore for each source mutation",span,storeCounts[span])}}
    for span:=range compares{if comparisonCounts[span]!=1{t.Fatal("actual exactly one validated comparison for each original source observation",span,comparisonCounts[span])}}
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
