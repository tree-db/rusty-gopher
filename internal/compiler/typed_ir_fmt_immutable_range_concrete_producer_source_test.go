package compiler

import (
    "go/constant"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

const typedIRFmtRangeConcreteProducerSource = "package main\nimport \"fmt\"\ntype Value struct{ X,Y int }\ntype Row struct{ A,B any }\nvar first=Value{3,7}\nvar second=Value{11,19}\nvar flag=9\nvar catalog=[]Row{{first,flag==9},{second,flag==10}}\nfunc main(){ for index,row:=range catalog{fmt.Printf(\"%d:%v|%v\\n\",index,row.A,row.B)} }\n"

func TestTypedIRFmtRangeConcreteInitializedProducerDomain(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    cases:=[]struct{name,source string;accept bool}{
        {"exact",typedIRFmtRangeConcreteProducerSource,true},
        {"index-overwrite",strings.Replace(typedIRFmtRangeConcreteProducerSource,"{fmt.Printf","{index=12; fmt.Printf",1),false},
        {"indirect-concrete-return",strings.Replace(strings.Replace(typedIRFmtRangeConcreteProducerSource,"var catalog","func sampled()Value{return first}\nvar catalog",1),"{{first,","{{sampled(),",1),false},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        p:=readableStraightActualSource(t,tc.source)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{
            if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different actual checked ordinary stock profile")}
            err=emitTypedIR(p,q)
        }
        if err2:=verifyTypedIR(p);err2!=nil{t.Fatal("different actual ordinary checked graph",err2)}
        if !tc.accept{
            if err==nil||!strings.Contains(err.Error(),"native fmt immutable range field"){t.Fatal("different actual adjacent refusal",err)}
            return
        }
        if err!=nil{t.Fatal("actual concrete aggregate and bool initializer source refused",err)}
        f:=readableStraightActualFunction(t,p,"main")
        sp:=p.SourcePackage(f.Package)
        var first,second IRSymbolID
        for _,s:=range p.Symbols{
            if s.Object==sp.Type.Scope().Lookup("first"){first=s.ID}
            if s.Object==sp.Type.Scope().Lookup("second"){second=s.ID}
        }
        if first==0||second==0||first==second||!types.Identical(p.Types[p.Symbols[first].Type].Go,p.Types[p.Symbols[second].Type].Go){t.Fatal("different actual same-type global sources")}
        var owner *IRFunction
        var place IRPlaceID
        for _,fn:=range p.Functions{if fn.InitOwner{
            for _,b:=range fn.Blocks[1:]{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1{
                pl:=fn.Places[op.Places[0]]
                if pl.Kind==IRPlaceSymbol&&pl.Symbol==first{
                    if owner!=nil{t.Fatal("duplicate actual first sampled initializer source")}
                    owner=fn;place=pl.ID
                }
            }}}
        }}
        if owner==nil||place==0{t.Fatal("missing actual selected concrete initializer sample")}
        var field IRValueID
        for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
            pl:=f.Places[op.Places[0]]
            if pl.Kind==IRPlaceField&&len(pl.Field)==1&&pl.Field[0]==0{field=op.Results[0]}
        }}}
        if field==0{t.Fatal("missing actual selected range record field")}
        proof,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
        proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("actual independent source/physical domain before mutation",e)}
        owner.Places[place].Symbol=second
        if e=verifyTypedIR(p);e!=nil{t.Fatal("same-type global source retarget should remain ordinary valid",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e==nil||!strings.Contains(e.Error(),"actual concrete global source identity"){t.Fatal("different actual same-type global initializer source accepted",e)}
        owner.Places[place].Symbol=first
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored ordinary typed graph",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("restored concrete initializer proof",e)}
        var comparisonConstant *IRInstr
        for _,b:=range owner.Blocks[1:]{for _,op:=range b.Instrs{
            if op.Op!=IRBinary||op.Token!=token.EQL||len(op.Inputs)!=2{continue}
            for j,producer:=range b.Instrs{
                if producer.Op==IRConst&&len(producer.Results)==1&&producer.Results[0]==op.Inputs[1]&&
                    producer.Constant!=nil&&producer.Constant.ExactString()=="9"{
                    if comparisonConstant!=nil{t.Fatal("duplicate exact checked bool comparison RHS")}
                    comparisonConstant=&owner.Blocks[b.ID].Instrs[j]
                }
            }
        }}
        if comparisonConstant==nil{t.Fatal("missing exact checked bool comparison RHS")}
        prior:=comparisonConstant.Constant
        comparisonConstant.Constant=constant.MakeInt64(12)
        if e=verifyTypedIR(p);e!=nil{t.Fatal("same-type comparison payload edit must remain ordinary valid",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e==nil||!strings.Contains(e.Error(),"exact checked comparison literal"){t.Fatal("different same-type comparison payload accepted",e)}
        comparisonConstant.Constant=prior
        if e=verifyTypedIR(p);e!=nil{t.Fatal("restored comparison typed graph",e)}
        if e=proof.immutableRangeInterfaceField(field,proof.defs[field]);e!=nil{t.Fatal("restored exact bool comparison proof",e)}
    })}
}
