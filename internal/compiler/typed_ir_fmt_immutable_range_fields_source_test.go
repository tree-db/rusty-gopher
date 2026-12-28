package compiler

import (
    "strings"
    "testing"
)

const typedIRFmtImmutableRangeNeutralSource = "package main\nimport \"fmt\"\ntype Entry struct{ Datum, Label any }\nvar rows=[]Entry{{54,\"oak\"},{true,\"elm\"},{\"fir\",\"pine\"}}\nfunc main(){ for _,entry:=range rows{fmt.Printf(\"%v|%q\\n\",entry.Datum,entry.Label)} }\n"

func TestTypedIRFmtImmutableRangeFieldDomain(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    cases:=[]struct{name,src string;positive bool;why string}{
        {"complete",typedIRFmtImmutableRangeNeutralSource,true,""},
        {"projected-format-domain",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"%v|%q","%d|%q",1),false,""},
        {"extra-global-use",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"for _,entry","_ = len(rows); for _,entry",1),false,"native fmt immutable range field"},
        {"record-write",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"{fmt.Printf","{entry.Datum=91; fmt.Printf",1),false,"native fmt immutable range field"},
        {"global-write",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"for _,entry","rows[0].Datum=91; for _,entry",1),false,"native fmt immutable range field"},
        {"source-alias",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"for _,entry:=range rows","alias:=rows; for _,entry:=range alias",1),false,"native fmt immutable range field"},
        {"incomplete-row",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"{true,\"elm\"}","{Datum:true}",1),false,"native fmt immutable range field"},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        p:=readableStraightActualSource(t,tc.src)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil{
            if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different ordinary checked source profile")}
            err=emitTypedIR(p,q)
        }
        if err2:=verifyTypedIR(p);err2!=nil{t.Fatal("actual ordinary typed graph invalid",err2)}
        if tc.positive{
            if err!=nil{t.Fatal("actual immutable range field formatter refused",err)}
        }else{
            if err==nil{t.Fatal("unexpected dynamic formatter admission")}
            if tc.why!=""&&!strings.Contains(err.Error(),tc.why){t.Fatal("different source refusal",err)}
            return
        }
        f:=readableStraightActualFunction(t,p,"main")
        proof,err:=q.nativeFmtDomainCensus(f)
        if err!=nil{t.Fatal(err)}
        proof.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
        var chosen IRValueID
        var place IRPlaceID
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            if i.Op==IRLoad&&len(i.Places)==1&&len(i.Results)==1{
                pl:=f.Places[i.Places[0]]
                if pl.Kind==IRPlaceField&&len(pl.Field)==1&&pl.Field[0]==0{
                    if chosen!=0{t.Fatal("unexpected duplicate actual first field read")}
                    chosen=i.Results[0];place=i.Places[0]
                }
            }
        }}
        if chosen==0||place==0{t.Fatal("missing actual selected field producer")}
        if err:=proof.immutableRangeInterfaceField(chosen,proof.defs[chosen]);err!=nil{t.Fatal("actual independent field proof",err)}
        prior:=f.Places[place].Field
        f.Places[place].Field=[]int{1}
        if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied same-type field retarget is not ordinary valid",err)}
        if err:=proof.immutableRangeInterfaceField(chosen,proof.defs[chosen]);err==nil{t.Fatal("admitted same-type retargeted field differing from original selection")}
        f.Places[place].Field=prior
        if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual ordinary graph",err)}
        if err:=proof.immutableRangeInterfaceField(chosen,proof.defs[chosen]);err!=nil{t.Fatal("restored actual field proof",err)}
    })}
}
