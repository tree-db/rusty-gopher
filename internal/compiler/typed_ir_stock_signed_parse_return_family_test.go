package compiler

import (
    "go/types"
    "testing"
)

const typedIRSignedParseReturnedFamilySource=`package main
import ("fmt";conv "strconv")
func main(){
    good,bad:="135","wat"
    a,ae:=conv.Atoi(good);fmt.Println(a,ae)
    b,be:=conv.Atoi(bad);fmt.Println(b,be)
    p,pe:=conv.ParseInt("0x1c8",0,64);fmt.Println(p,pe)
    q,qe:=conv.ParseInt("128",10,8);fmt.Println(q,qe)
    u,ue:=conv.ParseUint("nope",10,64);fmt.Println(u,ue)
}
`

func TestTypedIRStockSignedParseReturnedFamilySource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRSignedParseReturnedFamilySource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.nativeReturned==nil||q.nativeNumError==nil||verifyTypedIR(p)!=nil{
        t.Fatal("actual ordinary signed parse returned family",err)
    }
    f:=readableStraightActualFunction(t,p,"main")
    pkg:=p.SourcePackage(f.Package)
    owner:=q.nativeNumError
    if pkg==nil||pkg.Type==nil||owner.stock==nil||!owner.owns(p,pkg.Type,owner.stock){
        t.Fatal("missing actual final checked strconv owner")
    }
    origins:=map[*types.Func]int{owner.atoi:2,owner.parseInt:2,owner.parse:1}
    seen:=map[*types.Func]int{}
    calls:=map[*types.Func][]*IRInstr{}
    families:=map[*types.Func]*typedIRNumErrorReturnFamily{}
    positions:=map[*IRInstr]int{}
    for bi:=range f.Blocks[1:]{for j:=range f.Blocks[bi+1].Instrs{positions[&f.Blocks[bi+1].Instrs[j]]=len(positions)}}
    if len(q.nativeReturned.contracts)!=3||len(q.nativeReturned.receipts)!=5||len(q.nativeReturned.sites)!=5{
        t.Fatal("different actual ordinary signed/unsigned return proof roster")
    }
    for _,r:=range q.nativeReturned.receipts{
        if r==nil||r.site.function!=f||r.ordinal!=1||r.source!=pkg.Type||
            len(r.actual.Results)!=2||r.site.result!=r.actual.Results[1]||
            q.nativeReturned.sites[r.site]!=r||r.contract==nil{
            t.Fatal("different actual signed parse return producer receipt")
        }
        family,ok:=r.contract.provider.(*typedIRNumErrorReturnFamily)
        if !ok||family==nil||family.origin==nil||origins[family.origin]==0||family.owner==owner||
            family.dynamicID()!=owner.pointerID||!family.mayReturnNil(){
            t.Fatal("different exact canonical signed/unsigned returned NumError family")
        }
        if previous:=families[family.origin];previous!=nil&&previous!=family{
            t.Fatal("duplicate actual canonical return family")
        }
        families[family.origin]=family
        var physical *IRInstr
        for bi:=range f.Blocks[1:]{for j:=range f.Blocks[bi+1].Instrs{
            i:=&f.Blocks[bi+1].Instrs[j]
            for _,id:=range i.Results{if id==r.site.result{
                if physical!=nil{t.Fatal("duplicate actual result producer")}
                physical=i
            }}
        }}
        if physical==nil||p.Symbols[physical.Symbol].Object!=family.origin||
            family.checkProducer(f,*physical,1)!=nil||family.checkedProducer(owner,f,*physical,1)!=nil||
            family.checkProducer(f,*physical,0)==nil{
            t.Fatal("different physical canonical error result slot")
        }
        seen[family.origin]++
        calls[family.origin]=append(calls[family.origin],physical)
    }
    for origin,want:=range origins{if seen[origin]!=want{t.Fatal("different selected operation sites",origin,want,seen[origin])}}
    for _,name:=range []string{"ParseBool","ParseComplex","Itoa"}{
        fn,_:=owner.stock.Scope().Lookup(name).(*types.Func)
        if fn==nil||typedIRNumErrorReturnFamilyCandidate(fn,1)||typedIRNumErrorReturnFamilyOrigin(owner,fn){
            t.Fatal("unsupported returned factory accidentally admitted",name)
        }
    }
    if err=q.nativeReturned.revalidate(stock);err!=nil{t.Fatal("actual final signed parse return family",err)}
    if families[owner.atoi].checkProducer(f,*calls[owner.parseInt][0],1)==nil||
        families[owner.parseInt].checkedProducer(owner,f,*calls[owner.parse][0],1)==nil{
        t.Fatal("different canonical parse origin acquired return proof")
    }
    reject:=func(name string,op *IRInstr,family *typedIRNumErrorReturnFamily,edit func(*IRInstr)){
        t.Helper()
        old:=*op;copied:=typedIRRecoverCopiedInstruction(old);edit(&copied);*op=copied
        ordinary:=verifyTypedIR(p)
        provisional:=family.checkProducer(f,*op,1)
        final:=family.checkedProducer(owner,f,*op,1)
        rejoin:=q.nativeReturned.revalidate(stock)
        *op=old
        if ordinary!=nil||provisional==nil||final==nil||rejoin==nil||
            verifyTypedIR(p)!=nil||q.nativeReturned.revalidate(stock)!=nil{
            t.Fatal("copied ordinary-valid signed return source/physical contradiction",name,ordinary,provisional,final,rejoin)
        }
    }
    // Same static string input from a prior actual Atoi call, but not
    // the second checked source occurrence. Keep the result slot/ABI.
    first,second:=calls[owner.atoi][0],calls[owner.atoi][1]
    if positions[first]>positions[second]{first,second=second,first}
    if first.Inputs[0]==second.Inputs[0]{t.Fatal("missing distinct actual Atoi samples")}
    reject("earlier Atoi string sample",second,families[owner.atoi],func(i *IRInstr){i.Inputs[0]=first.Inputs[0]})
    // Same int-typed sampled operands; swapping them breaks checked
    // source/evaluation order without changing the callable identity.
    signed:=calls[owner.parseInt][1]
    if signed.Inputs[1]==signed.Inputs[2]{t.Fatal("missing distinct actual ParseInt samples")}
    reject("swapped ParseInt base/width samples",signed,families[owner.parseInt],func(i *IRInstr){
        i.Inputs[1],i.Inputs[2]=i.Inputs[2],i.Inputs[1]
    })
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked signed/unsigned return family emission",err)}
}

func TestTypedIRStockSignedParseReturnedFamilyAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string}{
        {"concrete exposure",`package main
import("fmt";"strconv")
func main(){_,e:=strconv.Atoi("bad");fmt.Println(e);_ = e.(*strconv.NumError)}
`},
        {"opaque interface formatter",`package main
import("fmt";"strconv")
func main(){_,e:=strconv.ParseInt("bad",10,64);fmt.Println(e);println(fmt.Sprintln(e))}
`},
        {"retained signed callable",`package main
import("fmt";"strconv")
func main(){parse:=strconv.Atoi;_,e:=parse("bad");fmt.Println(e)}
`},
        {"unknown native returned error",`package main
import("fmt";"strconv")
func main(){_,e:=strconv.ParseBool("bad");fmt.Println(e)}
`},
    }{
        t.Run(tc.name,func(t *testing.T){
            p:=readableStraightActualSource(t,tc.source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{t.Fatal("adjacent unsupported returned error acquired signed family authority")}
        })
    }
}

func TestTypedIRStockSignedParseReturnedFamilyProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-signed-parse-returned-family",func(*testing.T)string{return typedIRSignedParseReturnedFamilySource},
        "135 <nil>\n0 strconv.Atoi: parsing \"wat\": invalid syntax\n456 <nil>\n127 strconv.ParseInt: parsing \"128\": value out of range\n0 strconv.ParseUint: parsing \"nope\": invalid syntax\n","")
}
