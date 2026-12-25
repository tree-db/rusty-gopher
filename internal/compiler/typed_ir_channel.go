package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
    "strings"
)

// This is the ordinary typed IR channel runtime; legacy bounded
// source-shape emitters retain their own existing runtime.
//
//go:embed runtime/go_channel_generic.rs
var genericTypedChannelRuntime string

func(e irRustEmitter) checkedChannelType(id IRTypeID)(*types.Chan,error){
    if e.p==nil||e.p.IntBits!=64||id==0||int(id)>=len(e.p.Types)||e.p.Types[id].Go==nil{
        return nil,fmt.Errorf("typed channel: missing checked 64-bit channel type")
    }
    shape,ok:=e.memoryShape(id)
    ch,actual:=e.p.Types[id].Go.Underlying().(*types.Chan)
    if !ok||!actual||shape.Kind!=IRTypeChan||shape.Elem==0||int(shape.Elem)>=len(e.p.Types)||
        e.p.Types[shape.Elem].Go==nil||!types.Identical(ch.Elem(),e.p.Types[shape.Elem].Go){
        return nil,fmt.Errorf("typed channel: different checked element type")
    }
    return ch,nil
}

func(e irRustEmitter) checkedChannelRepresentation(id IRTypeID)(*types.Chan,error){
    ch,err:=e.checkedChannelType(id);if err!=nil{return nil,err}
    actual,err:=e.rustType(id);if err!=nil{return nil,err}
    memory,handled,err:=e.memoryType(id);if err!=nil{return nil,err}
    if !handled||actual!=memory||!strings.HasPrefix(actual,"crate::go_channel::Chan<"){
        return nil,fmt.Errorf("typed channel: no actual generic channel representation")
    }
    return ch,nil
}

func(e irRustEmitter) memoryChannelMake(i IRInstr)(string,bool,error){
    if len(i.Inputs)>1||len(i.Results)!=1||len(i.Places)!=0{
        return "",true,fmt.Errorf("typed channel: make requires one result and optional capacity")
    }
    t,ok:=e.memoryValueType(i.Results[0])
    if !ok||t!=i.Type{return "",true,fmt.Errorf("typed channel: different checked make result")}
    if _,err:=e.checkedChannelRepresentation(t);err!=nil{return "",true,err}
    capacity:="0i64"
    if len(i.Inputs)==1{
        var err error
        capacity,err=e.memoryIndex(i.Inputs[0])
        if err!=nil{return "",true,err}
    }
    return "crate::go_channel::Chan::make("+capacity+")",true,nil
}

func(e irRustEmitter) memoryChannelConvert(i IRInstr,from,to IRTypeID)(string,bool,error){
    a,err:=e.checkedChannelRepresentation(from);if err!=nil{return "",true,err}
    b,err:=e.checkedChannelRepresentation(to);if err!=nil{return "",true,err}
    if !types.Identical(a.Elem(),b.Elem())||!types.ConvertibleTo(e.p.Types[from].Go,e.p.Types[to].Go){
        return "",true,fmt.Errorf("typed channel: unproved Go direction/nominal conversion")
    }
    return "("+e.value(i.Inputs[0])+").clone()",true,nil
}

func(e irRustEmitter) memoryChannelComparablePair(leftID,rightID IRTypeID,left,right string)(string,error){
    a,err:=e.checkedChannelRepresentation(leftID);if err!=nil{return "",err}
    b,err:=e.checkedChannelRepresentation(rightID);if err!=nil{return "",err}
    lt,rt:=e.p.Types[leftID].Go,e.p.Types[rightID].Go
    if !types.Identical(a.Elem(),b.Elem())||!types.AssignableTo(lt,rt)&&!types.AssignableTo(rt,lt){
        return "",fmt.Errorf("typed channel: unproved Go comparable channel identity")
    }
    return "("+left+").same("+right+")",nil
}

func(e irRustEmitter) memoryChannelClose(i IRInstr)(string,bool,error){
    if len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0||i.Callee!=0||
        i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols)||e.p.Symbols[i.Symbol].Object!=types.Universe.Lookup("close"){
        return "",true,fmt.Errorf("typed channel: malformed canonical close")
    }
    t,ok:=e.memoryValueType(i.Inputs[0])
    if !ok{return "",true,fmt.Errorf("typed channel: missing close operand")}
    ch,err:=e.checkedChannelRepresentation(t);if err!=nil{return "",true,err}
    if ch.Dir()==types.RecvOnly{return "",true,fmt.Errorf("typed channel: close requires send-capable channel")}
    return "("+e.value(i.Inputs[0])+").close();\n",true,nil
}

// Only reachable typed value/record/signature roots select the actual
// generic runtime module. An unrelated source or name cannot select it.
func typedIRUsesChannel(p *IRProgram,roots []IRTypeID)bool{
    seen:=map[IRTypeID]bool{}
    var visit func(IRTypeID)bool
    visit=func(id IRTypeID)bool{
        if id==0||int(id)>=len(p.Types)||seen[id]{return false}
        seen[id]=true
        t:=p.Types[id]
        if t.Kind==IRTypeChan{return true}
        children:=[]IRTypeID{t.Underlying,t.Elem,t.Key,t.RangeSource,t.RangeKey,t.RangeValue}
        children=append(children,t.Params...)
        children=append(children,t.Results...)
        for _,field:=range t.Fields{children=append(children,field.Type)}
        for _,child:=range children{if visit(child){return true}}
        return false
    }
    for _,root:=range roots{if visit(root){return true}}
    return false
}
