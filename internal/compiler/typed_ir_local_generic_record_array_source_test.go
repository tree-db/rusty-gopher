package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

// Distinct ordinary source qualification of positive fixed array
// storage in a materialized local generic record. No application or
// native/Rust execution: prove actual checked source, local storage
// and emitted ordinary array value/place operations.
func TestTypedIRLocalGenericRecordFixedArrayStorageSource(t *testing.T){
    const source=`package main
func update[A ~int | ~uint16](seed A) int {
    type Packet[B any] struct { outer [2]A; inner [3]B }
    type Slot[B any] struct { payload B }
    live:=Packet[int]{outer:[2]A{seed,seed},inner:[3]int{11,17,23}}
    saved:=live
    slot:=Slot[[2]int]{payload:[2]int{5,7}}
    live.inner[1]=41
    slot.payload[0]=13
    return int(saved.outer[0])+saved.inner[1]+live.inner[1]+slot.payload[0]
}
func main(){println(update[int](4),update[uint16](7))}
`
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericfixedarraystorage\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil||b.Graph==nil||b.Graph.localGenericProgram!=p{t.Fatal("actual ordinary fixed-array record preparation",e)}
    if p.GoSizes==nil||(p.IntBits!=32&&p.IntBits!=64)||p.GoSizes.Sizeof(types.Typ[types.Int])*8!=int64(p.IntBits){
        t.Fatal("actual selected ordinary target int width")
    }
    intRust:=fmt.Sprintf("i%d",p.IntBits)
    pkg:=p.SourcePackage(p.Symbols[p.Entry].Package)
    outer:=typedIRNamedFunction(t,pkg,"update")
    decl:=b.Graph.decls[outer].decl
    if decl==nil||decl.Body==nil||pkg.Info==nil{t.Fatal("actual selected original generic array record source")}
    info:=pkg.Info
    type sourceLocal struct{ stmt *ast.AssignStmt; obj *types.Var; rhs ast.Expr }
    locals:=map[string]sourceLocal{}
    var mutations []*ast.AssignStmt
    var ret *ast.ReturnStmt
    origins:=map[string]*types.Named{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.TypeSpec:
            obj,ok:=info.Defs[x.Name].(*types.TypeName)
            if !ok||obj==nil||x.TypeParams==nil{t.Fatal("actual original local generic array record declaration")}
            named,ok:=obj.Type().(*types.Named)
            if !ok||named.Origin()!=named||named.Obj()!=obj||named.TypeParams().Len()!=1||
                b.Graph.templateLocalOwners[obj]!=decl||origins[obj.Name()]!=nil{t.Fatal("actual exact original local generic binder")}
            origins[obj.Name()]=named
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1{t.Fatal("actual one local source value per statement")}
            if x.Tok==token.DEFINE{
                id,ok:=x.Lhs[0].(*ast.Ident)
                if !ok{t.Fatal("actual source local declaration")}
                obj,ok:=info.Defs[id].(*types.Var)
                if !ok||obj==nil||locals[id.Name].obj!=nil{t.Fatal("actual exact local source object")}
                locals[id.Name]=sourceLocal{x,obj,x.Rhs[0]}
            }else if x.Tok==token.ASSIGN{mutations=append(mutations,x)}
        case *ast.ReturnStmt:
            if ret!=nil{t.Fatal("actual unique source return")};ret=x
        }
        return true
    })
    if len(origins)!=2||origins["Packet"]==nil||origins["Slot"]==nil||len(locals)!=3||
        locals["live"].obj==nil||locals["saved"].obj==nil||locals["slot"].obj==nil||len(mutations)!=2||ret==nil||len(ret.Results)!=1{
        t.Fatal("actual distinct source origins/locals and selected indexed field mutations")
    }
    savedSource,ok:=locals["saved"].rhs.(*ast.Ident)
    if !ok||info.Uses[savedSource]!=locals["live"].obj||locals["saved"].obj==locals["live"].obj{
        t.Fatal("actual independent source value copy, not an alias declaration")
    }
    var reads []*ast.IndexExpr
    ast.Inspect(ret.Results[0],func(n ast.Node)bool{
        if x,ok:=n.(*ast.IndexExpr);ok{reads=append(reads,x);return false}
        return true
    })
    if len(reads)!=4{t.Fatal("actual four selected source indexed reads")}
    type point struct{block IRBlockID; index int; op IRInstr}
    type expectedLine struct{block IRBlockID; index int; line string}
    type expectedRecord struct{ id IRTypeID; fields []string }
    type expectedBody struct{fn *IRFunction; lines []expectedLine; result IRValueID}
    records:=map[IRTypeID]expectedRecord{}
    var bodies []expectedBody
    seen:=map[types.BasicKind]bool{}
    for _,inst:=range b.Graph.Instances(){
        if inst==nil||inst.Origin!=outer{continue}
        if inst.Decl!=decl||len(inst.Args)!=1{t.Fatal("actual selected concrete generic array record instance")}
        scalar,ok:=inst.Args[0].(*types.Basic)
        if !ok||seen[scalar.Kind()]||(scalar.Kind()!=types.Int&&scalar.Kind()!=types.Uint16){t.Fatal("actual distinct int and uint16 source selections")}
        seen[scalar.Kind()]=true
        f:=p.Function(b.functions[inst.ID])
        if f==nil||f.Decl!=decl||f.Instance!=inst.ID||len(f.Params)!=1{t.Fatal("actual concrete selected array record frame")}
        find:=func(op IROp,node ast.Node)point{
            var found point
            count:=0
            for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
                if i.Op==op&&i.Span==p.SpanNode(node){found=point{bb.ID,j,i};count++}
            }}
            if count!=1{t.Fatalf("actual unique typed source operation %v count %d",op,count)}
            return found
        }
        typeID:=func(t0 types.Type)IRTypeID{
            var id IRTypeID
            for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,t0){
                if id!=0{t.Fatal("actual unique concrete type ID")};id=row.ID
            }}
            if id==0{t.Fatal("actual concrete type row",t0)};return id
        }
        valueType:=func(id IRValueID)IRTypeID{
            if id==0||int(id)>=len(f.Values){t.Fatal("actual selected SSA value",id)}
            return f.Values[id].Type
        }
        localSlot:=func(obj *types.Var)IRSymbolID{
            id:=b.locals[inst.ID][obj]
            if id==0||p.Symbols[id].Object!=obj{t.Fatal("actual selected local source slot",obj)}
            return id
        }
        place:=func(id IRPlaceID)IRPlace{
            if id==0||int(id)>=len(f.Places){t.Fatal("actual selected place",id)}
            pl:=f.Places[id]
            if pl.ID!=id{t.Fatal("actual place identity")};return pl
        }
        slotPlace:=func(id IRPlaceID,slot IRSymbolID)bool{
            pl:=place(id)
            return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&
                pl.Type==p.Symbols[slot].Type
        }
        localName:=func(slot IRSymbolID)string{return fmt.Sprintf("v_%d_%s",slot,name(p.Symbols[slot].Name))}
        var lines []expectedLine
        expect:=func(x point,line string){lines=append(lines,expectedLine{x.block,x.index,line})}
        before:=func(a,b point)bool{return a.block==b.block&&a.index<b.index}
        currentNamed:=map[*types.Var]*types.Named{}
        for _,item:=range []struct{local,origin string; lengths []int64; elements []types.Type; rust []string}{
            {"live","Packet",[]int64{2,3},[]types.Type{scalar,types.Typ[types.Int]},[]string{map[types.BasicKind]string{types.Int:intRust,types.Uint16:"u16"}[scalar.Kind()],intRust}},
            {"slot","Slot",[]int64{2},[]types.Type{types.Typ[types.Int]},[]string{intRust}},
        }{
            source:=locals[item.local]
            lit,ok:=source.rhs.(*ast.CompositeLit)
            if !ok{t.Fatal("actual source local record literal")}
            sourceNamed,ok2:=info.TypeOf(lit).(*types.Named)
            if !ok2||sourceNamed.Origin()!=origins[item.origin]||sourceNamed.TypeArgs().Len()!=1||!types.Identical(source.obj.Type(),sourceNamed){
                t.Fatal("actual checked local nominal composite source",item.local)
            }
            if item.local=="live"{
                if !types.Identical(sourceNamed.TypeArgs().At(0),types.Typ[types.Int]){t.Fatal("actual Packet inner scalar argument")}
            }else{
                array,ok:=sourceNamed.TypeArgs().At(0).(*types.Array)
                if !ok||array.Len()!=2||!types.Identical(array.Elem(),types.Typ[types.Int]){t.Fatal("actual Slot concrete fixed-array inner type argument")}
            }
            actual,e:=b.Graph.ActualType(inst.ID,sourceNamed)
            named,ok:=actual.(*types.Named)
            if e!=nil||!ok||named.Obj()==sourceNamed.Origin().Obj()||named.TypeParams().Len()!=0{t.Fatal("actual materialized local array record",e)}
            currentNamed[source.obj]=named
            record,ok:=named.Underlying().(*types.Struct)
            if !ok||record.NumFields()!=len(item.lengths)||len(lit.Elts)!=record.NumFields(){t.Fatal("actual concrete ordinary array record field count")}
            rid:=typeID(named)
            slot:=localSlot(source.obj)
            if p.Symbols[slot].Type!=rid{t.Fatal("actual local concrete record slot")}
            rec:=find(IRComposite,lit)
            if rec.op.Type!=rid||len(rec.op.Results)!=1||valueType(rec.op.Results[0])!=rid||
                len(rec.op.Inputs)!=record.NumFields()||len(rec.op.CompositeKeys)!=record.NumFields(){t.Fatal("actual selected concrete record initialization")}
            fields:=make([]string,record.NumFields())
            recordLine:=fmt.Sprintf("t_%d = { let mut __rg_composite: crate::go_memory_types::Record_%d = Default::default(); ",rec.op.Results[0],rid)
            for j,element:=range lit.Elts{
                keyed,ok:=element.(*ast.KeyValueExpr)
                if !ok{t.Fatal("actual keyed source record field")}
                arrayLit,ok2:=keyed.Value.(*ast.CompositeLit)
                checkedField,ok3:=keyed.Key.(*ast.Ident)
                array,ok4:=record.Field(j).Type().(*types.Array)
                if !ok2||!ok3||!ok4||checkedField.Name!=record.Field(j).Name()||
                    array.Len()!=item.lengths[j]||!types.Identical(array.Elem(),item.elements[j])||
                    len(rec.op.CompositeKeys[j])!=1||rec.op.CompositeKeys[j][0]!=j{
                    t.Fatal("actual checked ordered array field, extent and element",j)
                }
                aid:=typeID(array)
                child:=find(IRComposite,arrayLit)
                if child.op.Type!=aid||len(child.op.Results)!=1||child.op.Results[0]!=rec.op.Inputs[j]||
                    valueType(child.op.Results[0])!=aid||!before(child,rec)||len(child.op.Inputs)!=int(array.Len())||
                    len(child.op.CompositeKeys)!=len(child.op.Inputs)||len(arrayLit.Elts)!=len(child.op.Inputs){
                    t.Fatal("actual child array initialization feeds its exact record field",j)
                }
                rustType:=fmt.Sprintf("crate::go_memory::Array<%s, %d>",item.rust[j],array.Len())
                fieldName:=fmt.Sprintf("f_%d_%s",j,name(record.Field(j).Name()))
                fields[j]=fmt.Sprintf("pub %s: %s,",fieldName,rustType)
                arrayLine:=fmt.Sprintf("t_%d = { let mut __rg_composite: %s = Default::default(); ",child.op.Results[0],rustType)
                for k,expr:=range arrayLit.Elts{
                    if len(child.op.CompositeKeys[k])!=1||child.op.CompositeKeys[k][0]!=k{t.Fatal("actual array literal element ordinal")}
                    var producer point
                    switch x:=expr.(type){
                    case *ast.Ident:
                        if info.Uses[x]!=p.Symbols[f.Params[0]].Object{t.Fatal("actual sampled source seed formal")}
                        producer=find(IRLoad,x)
                        if len(producer.op.Places)!=1||!slotPlace(producer.op.Places[0],f.Params[0]){t.Fatal("actual seed slot load")}
                    case *ast.BasicLit:
                        producer=find(IRConst,x)
                        checked:=info.Types[x].Value
                        if checked==nil||producer.op.Constant==nil||!constant.Compare(checked,token.EQL,producer.op.Constant){
                            t.Fatal("actual selected array element constant")
                        }
                    default:t.Fatal("unexpected source array element")
                    }
                    if len(producer.op.Results)!=1||producer.op.Results[0]!=child.op.Inputs[k]||
                        valueType(child.op.Inputs[k])!=typeID(array.Elem())||!before(producer,child){t.Fatal("actual array element SSA input")}
                    arrayLine+=fmt.Sprintf("__rg_composite.0[%d] = (t_%d).clone(); ",k,child.op.Inputs[k])
                }
                expect(child,arrayLine+"__rg_composite };")
                recordLine+=fmt.Sprintf("__rg_composite.%s = (t_%d).clone(); ",fieldName,rec.op.Inputs[j])
            }
            expect(rec,recordLine+"__rg_composite };")
            if _,exists:=records[rid];exists{t.Fatal("actual distinct original/outer local record identity")}
            records[rid]=expectedRecord{rid,fields}
            store:=find(IRStore,source.stmt)
            if len(store.op.Places)!=1||len(store.op.Inputs)!=1||!slotPlace(store.op.Places[0],slot)||
                store.op.Inputs[0]!=rec.op.Results[0]||!before(rec,store){t.Fatal("actual initialized local record value stored")}
            expect(store,fmt.Sprintf("(%s).store((t_%d).clone());",localName(slot),store.op.Inputs[0]))
        }
        currentNamed[locals["saved"].obj]=currentNamed[locals["live"].obj]
        liveSlot,savedSlot:=localSlot(locals["live"].obj),localSlot(locals["saved"].obj)
        copyLoad:=find(IRLoad,locals["saved"].rhs)
        copyStore:=find(IRStore,locals["saved"].stmt)
        if liveSlot==savedSlot||len(copyLoad.op.Places)!=1||len(copyLoad.op.Results)!=1||!slotPlace(copyLoad.op.Places[0],liveSlot)||
            len(copyStore.op.Places)!=1||len(copyStore.op.Inputs)!=1||!slotPlace(copyStore.op.Places[0],savedSlot)||
            copyStore.op.Inputs[0]!=copyLoad.op.Results[0]||!before(copyLoad,copyStore)||
            valueType(copyLoad.op.Results[0])!=p.Symbols[liveSlot].Type||p.Symbols[liveSlot].Type!=p.Symbols[savedSlot].Type{
            t.Fatal("actual independent record value copy through original and saved slots")
        }
        expect(copyLoad,fmt.Sprintf("t_%d = (%s).load();",copyLoad.op.Results[0],localName(liveSlot)))
        expect(copyStore,fmt.Sprintf("(%s).store((t_%d).clone());",localName(savedSlot),copyStore.op.Inputs[0]))
        // Authenticate an actual indexed source expression's nested
        // addressable record field and array element Place. Build
        // its physical expression independently from those IDs.
        indexPlace:=func(index *ast.IndexExpr,op point,wantObject *types.Var,wantOrdinal int,wantIndex int64)string{
            sel,ok:=index.X.(*ast.SelectorExpr)
            if !ok{t.Fatal("actual source indexed record field")}
            id,ok:=sel.X.(*ast.Ident)
            selection:=info.Selections[sel]
            checked:=info.Types[index.Index].Value
            if !ok||info.Uses[id]!=wantObject||selection==nil||selection.Kind()!=types.FieldVal||
                len(selection.Index())!=1||selection.Index()[0]!=wantOrdinal||checked==nil{
                t.Fatal("actual source local record object and field ordinal")
            }
            actualIndex,ok:=constant.Int64Val(checked)
            if !ok||actualIndex!=wantIndex||len(op.op.Places)!=1{t.Fatal("actual checked selected index")}
            ip:=place(op.op.Places[0])
            if ip.Kind!=IRPlaceIndex||ip.Parent==0||ip.Base!=0||ip.Index==0{t.Fatal("actual index uses addressable array field, not a loaded copy")}
            fp:=place(ip.Parent)
            if fp.Kind!=IRPlaceField||fp.Parent==0||fp.Base!=0||fp.Index!=0||
                len(fp.Field)!=1||fp.Field[0]!=wantOrdinal||!slotPlace(fp.Parent,localSlot(wantObject)){
                t.Fatal("actual array field uses exact original record slot/ordinal")
            }
            record:=currentNamed[wantObject].Underlying().(*types.Struct)
            arr,ok:=record.Field(wantOrdinal).Type().(*types.Array)
            if !ok||fp.Type!=typeID(arr)||ip.Type!=typeID(arr.Elem()){t.Fatal("actual selected array/element concrete types")}
            indexConst:=find(IRConst,index.Index)
            if indexConst.op.Constant==nil{t.Fatal("actual checked index constant")}
            value,ok:=constant.Int64Val(indexConst.op.Constant)
            if !ok||value!=wantIndex||len(indexConst.op.Results)!=1||indexConst.op.Results[0]!=ip.Index||!before(indexConst,op){
                t.Fatal("actual checked sampled index SSA")
            }
            fieldName:=fmt.Sprintf("f_%d_%s",wantOrdinal,name(record.Field(wantOrdinal).Name()))
            field:=fmt.Sprintf("(%s).field(%d, |v| &v.%s, |v| &mut v.%s)",localName(localSlot(wantObject)),wantOrdinal,fieldName,fieldName)
            return fmt.Sprintf("crate::go_memory::Array::index_place(&(%s), i64::try_from(t_%d.clone()).unwrap_or(-1))",field,ip.Index)
        }
        for j,want:=range []struct{obj *types.Var; ordinal int; index,value int64}{
            {locals["live"].obj,1,1,41},{locals["slot"].obj,0,0,13},
        }{
            stmt:=mutations[j]
            index,ok:=stmt.Lhs[0].(*ast.IndexExpr)
            if !ok{t.Fatal("actual source array field mutation")}
            store:=find(IRStore,stmt)
            physical:=indexPlace(index,store,want.obj,want.ordinal,want.index)
            rhs:=find(IRConst,stmt.Rhs[0])
            if rhs.op.Constant==nil{t.Fatal("actual checked assigned element constant")}
            value,ok:=constant.Int64Val(rhs.op.Constant)
            if !ok||value!=want.value||len(rhs.op.Results)!=1||len(store.op.Inputs)!=1||
                store.op.Inputs[0]!=rhs.op.Results[0]||!before(rhs,store)||!before(copyStore,store){
                t.Fatal("actual selected source indexed write after independent copy")
            }
            expect(store,fmt.Sprintf("(%s).store((t_%d).clone());",physical,store.op.Inputs[0]))
        }
        var readIDs []IRValueID
        for j,want:=range []struct{obj *types.Var; ordinal int; index int64}{
            {locals["saved"].obj,0,0},{locals["saved"].obj,1,1},{locals["live"].obj,1,1},{locals["slot"].obj,0,0},
        }{
            load:=find(IRLoad,reads[j])
            physical:=indexPlace(reads[j],load,want.obj,want.ordinal,want.index)
            if len(load.op.Results)!=1{t.Fatal("actual selected array element read")}
            readIDs=append(readIDs,load.op.Results[0])
            expect(load,fmt.Sprintf("t_%d = (%s).load();",load.op.Results[0],physical))
        }
        // The returned scalar expression consumes all four actual
        // indexed reads in source order (with the checked conversion
        // of the selected concrete outer scalar if emitted).
        producers:=map[IRValueID]IRInstr{}
        var result IRValueID
        for _,bb:=range f.Blocks[1:]{
            for _,i:=range bb.Instrs{for _,v:=range i.Results{if _,exists:=producers[v];exists{t.Fatal("duplicate actual SSA producer")};producers[v]=i}}
            if bb.Term.Kind==IRReturn&&bb.Term.Span==p.SpanNode(ret)&&len(bb.Term.Inputs)==1{
                if result!=0{t.Fatal("actual unique return value")};result=bb.Term.Inputs[0]
            }
        }
        var ordered []IRValueID
        var follow func(IRValueID)
        active:=map[IRValueID]bool{}
        follow=func(v IRValueID){
            for _,read:=range readIDs{if v==read{ordered=append(ordered,v);return}}
            if active[v]{t.Fatal("actual cyclic returned dataflow")};active[v]=true;defer delete(active,v)
            op,ok:=producers[v]
            if !ok{t.Fatal("actual returned value producer")}
            switch{
            case op.Op==IRConvert&&len(op.Inputs)==1&&valueType(v)==typeID(types.Typ[types.Int]):follow(op.Inputs[0])
            case op.Op==IRBinary&&op.Token==token.ADD&&len(op.Inputs)==2:follow(op.Inputs[0]);follow(op.Inputs[1])
            default:t.Fatal("unexpected returned array read expression producer",op.Op)
            }
        }
        if result==0{t.Fatal("actual selected return")}
        follow(result)
        if len(ordered)!=len(readIDs){t.Fatal("actual returned indexed source values")}
        for j,v:=range ordered{if v!=readIDs[j]{t.Fatal("actual returned reads in source order")}}
        sort.Slice(lines,func(i,j int)bool{if lines[i].block!=lines[j].block{return lines[i].block<lines[j].block};return lines[i].index<lines[j].index})
        if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual selected ordinary fixed-array frame",e)}
        bodies=append(bodies,expectedBody{f,lines,result})
    }
    if len(seen)!=2||len(bodies)!=2||len(records)!=4{t.Fatal("actual distinct outer instances and local array record identities")}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary fixed-array record source emission",e)}
    typesSource:=string(p.Compiler.files["src/go_memory_types.rs"])
    for _,record:=range records{
        marker:=fmt.Sprintf("pub struct Record_%d {",record.id)
        if strings.Count(typesSource,marker)!=1{t.Fatal("actual physical concrete record declaration",marker)}
        body:=typesSource[strings.Index(typesSource,marker):]
        if end:=strings.Index(body,"\n}");end>=0{body=body[:end]}
        for _,field:=range record.fields{if strings.Count(body,field)!=1{t.Fatal("actual physical fixed array record field",field)}}
    }
    rust:=string(p.Compiler.files["src/go/main.rs"])
    for _,plan:=range bodies{
        renderer:=irRustEmitter{p:p,interfaces:q,fn:plan.fn}
        marker:="pub fn "+renderer.unqualified(plan.fn.Symbol)+"("
        if strings.Count(rust,marker)!=1{t.Fatal("actual unique emitted concrete source body",marker)}
        body:=rust[strings.Index(rust,marker):]
        if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{body=body[:len(marker)+next]}
        consumed:=0
        for _,op:=range plan.lines{
            if strings.Count(body,op.line)!=1{t.Fatal("actual independent emitted local array operation",op.line)}
            next:=strings.Index(body[consumed:],op.line)
            if next<0{t.Fatal("actual ordered emitted local array operation",op.line)}
            consumed+=next+len(op.line)
        }
        returned:=fmt.Sprintf("return t_%d.clone();",plan.result)
        if strings.Count(body,returned)!=1||strings.Index(body[consumed:],returned)<0{t.Fatal("actual selected emitted array-read return")}
    }
}

func TestTypedIRLocalGenericFixedArrayAdjacentSourceRefusals(t *testing.T){
    rows:=[]struct{name,source,want string}{
        {"interface-element",`package main
func f[A any](a A) int { type Cell[B any] struct{ values [2]any }; x:=Cell[int]{values:[2]any{3,4}}; _=x; return 1 }
func main(){println(f(2))}
`,"unproved concrete local generic record storage"},
        {"recursive-array-pointer-element",`package main
func f[A any](a A) int { type Cell[B any] struct{ next [2]*Cell[B] }; var x Cell[int]; _=x; return 1 }
func main(){println(f(2))}
`,"recursive local generic record expansion is not yet lowered"},
        {"array-callee-escape",`package main
func consume[T any](x T) int {return 1}
func f[A any](a A) int { type Cell[B any] struct{ value B }; x:=[2]Cell[int]{{value:3},{value:4}}; return consume(x) }
func main(){println(f(2))}
`,typedIRLocalGenericStorageRefusal+": type argument escapes the original outer instance before callee interning"},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        root:=t.TempDir()
        if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericarrayadjacent\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(row.source),0600);e!=nil{t.Fatal(e)}
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal checked adjacent source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if e==nil{e=lowerTypedIRInstances(p,b)}
        if e==nil||!strings.Contains(e.Error(),row.want)||len(p.Compiler.files["src/go/main.rs"])!=0{
            t.Fatal("actual explicit unchanged adjacent local storage/escape refusal",e)
        }
    })}
}
