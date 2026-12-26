package compiler

import (
    "errors"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Fresh generic ordinary source/IR proof of len/cap for one exact
// local slice header read inside the evaluated integer region.
// Neither this source test nor the adjacent stock join runs Rust.
func TestTypedIRCheckedPureIntegerRegionLocalSliceObservationSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:="package main\nfunc main(){values:=make([]int,2,5);other:=make([]int,3,6);i:=1;println(len(other));println(values[(i+1+len(values))%2]);println(values[(cap(values)-1+len(values))%2])}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/pureintegerregionlen\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual non-stock ordinary local header source/IR",e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{
        if candidate!=nil&&candidate.Decl!=nil&&candidate.Decl.Name!=nil&&candidate.Decl.Name.Name=="main"{
            if f!=nil{t.Fatal("different actual selected caller")}
            f=candidate
        }
    }
    if f==nil{t.Fatal("missing actual ordinary caller")}
    type site struct{block IRBlockID;at int;instr IRInstr}
    producer:=func(v IRValueID)site{
        var s site;count:=0
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{for _,result:=range i.Results{
            if result==v{s=site{bb.ID,j,i};count++}
        }}}
        if count!=1{t.Fatal("different actual unique evaluated producer",v)}
        return s
    }
    sourceText:=func(span IRSpan)string{
        if span.File==0||span.Start<0||span.End<=span.Start||span.End>len(source){t.Fatal("different actual source span")}
        return source[span.Start:span.End]
    }
    type region struct{
        proof *typedIRCheckedPureIntegerExpressionSource
        block IRBlockID
        first,last int
        place IRPlace
    }
    match:=func(r region)bool{
        return r.proof!=nil&&r.proof.matchesActualRegion(r.block,r.first,r.last,r.place.Index,r.place.ID)
    }
    builtin:=func(i IRInstr)types.Object{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].ID!=i.Symbol{return nil}
        return p.Symbols[i.Symbol].Object
    }
    var regions []region
    var firstLen site
    var capSymbol IRSymbolID
    lenCount,capCount:=0,0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        index,ok:=n.(*ast.IndexExpr)
        if !ok{return true}
        var selected IRPlace
        for _,pl:=range f.Places[1:]{
            if pl.Kind==IRPlaceIndex&&pl.Span==p.SpanNode(index){
                if selected.ID!=0{t.Fatal("different actual indexed place census")}
                selected=pl
            }
        }
        if selected.ID==0||selected.Base==0||selected.Index==0{t.Fatal("actual local slice index place")}
        base,result:=producer(selected.Base),producer(selected.Index)
        if base.block==0||base.block!=result.block||base.at>=result.at{t.Fatal("actual sampled header before integer index")}
        r:=region{typedIRCheckedPureIntegerExpressionFor(p,b,f,index.Index),base.block,base.at+1,result.at,selected}
        if !match(r){t.Fatal("actual checked len/cap integer evaluation region")}
        for at:=r.first;at<=r.last;at++{
            i:=f.Blocks[r.block].Instrs[at]
            switch i.Op{
            case IRLen:
                if builtin(i)!=types.Universe.Lookup("len"){t.Fatal("actual canonical len observation")}
                lenCount++
                if len(regions)==0{firstLen=site{r.block,at,i}}
            case IRCap:
                if builtin(i)!=types.Universe.Lookup("cap"){t.Fatal("actual canonical cap observation")}
                capCount++;capSymbol=i.Symbol
            }
        }
        regions=append(regions,r)
        return true
    })
    if len(regions)!=2||lenCount!=2||capCount!=1||firstLen.block==0||capSymbol==0||len(firstLen.instr.Inputs)!=1{
        t.Fatal("actual local header observation region census")
    }
    observed:=producer(firstLen.instr.Inputs[0])
    if observed.instr.Op!=IRLoad||len(observed.instr.Places)!=1||observed.at+1!=firstLen.at||observed.block!=firstLen.block{
        t.Fatal("actual one sampled local slice header before len")
    }
    var other site;count:=0
    for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
        if i.Op==IRLen&&sourceText(i.Span)=="len(other)"{other=site{bb.ID,j,i};count++}
    }}
    if count!=1||len(other.instr.Inputs)!=1{t.Fatal("actual separately evaluated same-type local header")}
    otherHeader:=producer(other.instr.Inputs[0])
    if otherHeader.instr.Op!=IRLoad||len(otherHeader.instr.Places)!=1{t.Fatal("actual alternate local header load")}
    chosenID,otherID:=observed.instr.Places[0],otherHeader.instr.Places[0]
    if chosenID==0||otherID==0||int(chosenID)>=len(f.Places)||int(otherID)>=len(f.Places){t.Fatal("actual header local place IDs")}
    chosen,alternate:=f.Places[chosenID],f.Places[otherID]
    if chosen.Kind!=IRPlaceSymbol||alternate.Kind!=IRPlaceSymbol||chosen.Type!=alternate.Type||
        chosen.Symbol==0||alternate.Symbol==0||chosen.Symbol==alternate.Symbol{t.Fatal("actual distinct same-type local slice symbols")}
    for _,row:=range []struct{name string;apply,restore func()}{
        {"substitute_same_type_local_header",func(){
            changed:=chosen;changed.Symbol=alternate.Symbol;f.Places[chosenID]=changed
        },func(){f.Places[chosenID]=chosen}},
        {"substitute_canonical_cap_for_len",func(){
            changed:=firstLen.instr;changed.Op=IRCap;changed.Symbol=capSymbol
            f.Blocks[firstLen.block].Instrs[firstLen.at]=changed
        },func(){f.Blocks[firstLen.block].Instrs[firstLen.at]=firstLen.instr}},
    }{
        t.Run(row.name,func(t *testing.T){
            row.apply();defer row.restore()
            if e:=verifyTypedIR(p);e!=nil{t.Fatal("control must remain structurally valid ordinary IR",e)}
            if match(regions[0]){t.Fatal("changed actual local header/observation falsely rejoined original source")}
        })
        if !match(regions[0]){t.Fatal("restored exact checked observation region")}
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("restored actual ordinary IR",e)}
    if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("restored actual ordinary source emission",e)}
}

func TestTypedIRCheckedPureIntegerRegionStockHeaderObservationSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\nfunc main(){h:=&Holder{entries:make([]atomic.Pointer[Entry],3)};alias:=h.entries;i:=1;println(alias[(i+1+len(alias))%3].Load()==nil);println(alias[(cap(alias)-1+len(alias))%3].Load()==nil)}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/pureintegerregionstocklen\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,_,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual stable stock header and checked observation source/IR",e)}
    count:=0
    for _,f:=range p.Functions{
        proof,e:=stock.atomics.pointerSliceFrame(f);if e!=nil{t.Fatal(e)}
        if proof!=nil{count+=len(proof.indices)}
    }
    if count!=2{t.Fatal("actual selected computed owner indices with checked local header observation")}
    if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary stock header observation source emission",e)}
}

func TestTypedIRCheckedPureIntegerRegionUnsupportedHeaderObservationSource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\n"
    for _,row:=range []struct{name,helper,init,index string}{
        {"unknown_slice_call","func get()[]int{return make([]int,1)}\n","","len(get())"},
        {"indirect_header_load","","raw:=make([]int,2);p:=&raw;","len(*p)"},
        {"aggregate_header_load","type Meta struct{values []int}\n","m:=Meta{values:make([]int,2)};","len(m.values)"},
        {"shadowed_callable","func len(v []int)int{return 1}\n","raw:=make([]int,2);","len(raw)"},
        {"unsupported_map_observation","","m:=map[int]int{1:2};","len(m)"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+row.helper+"func main(){h:=&Holder{entries:make([]atomic.Pointer[Entry],3)};"+row.init+"println(h.entries["+row.index+"].Load()==nil)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/pureintegerregionunknownheader\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            var located *irRustError
            if p!=nil||q!=nil||e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||
                source[located.span.Start:located.span.End]!=row.index{t.Fatal("expected actual unsupported observation at original index source",e)}
        })
    }
}
