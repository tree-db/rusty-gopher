package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

// Only already prepared concrete operation receipts may consume a
// resource-derived borrowed byte Slice outside generated local bodies.
// The resource proof still walks every generated caller/alias and
// rejects writes, unknown consumers, escapes and post-retirement use.
func(r *preparedTypedIRDependencyCapsules) manualResourceReadonlyBoundary(f *IRFunction,block IRBlockID,index,argument int)(bool,error){
    if r==nil||r.program==nil||r.bindings==nil||r.crc==nil||r.crc.calls==nil||r.endian==nil||
        r.values==nil||f==nil||r.program.Function(f.Symbol)!=f||block==0||int(block)>=len(f.Blocks)||
        index<0||index>=len(f.Blocks[block].Instrs){
        return false,fmt.Errorf("different actual selected readonly resource boundary")
    }
    i:=f.Blocks[block].Instrs[index]
    if i.Op!=IRCall||argument<0||argument>=len(i.Inputs){return false,nil}
    same:=func(site *typedIRCheckedExternalFunctionSite)bool{
        return site!=nil&&site.program==r.program&&site.bindings==r.bindings&&site.caller==f&&
            site.block==block&&site.index==index&&reflect.DeepEqual(site.instruction,typedIRMethodSiteCloneInstruction(i))
    }
    for _,call:=range r.crc.calls.sites{
        if !same(call.site)||call.readonly==nil{continue}
        if call.site.origin==r.crc.calls.checksum&&argument==0||call.site.origin==r.crc.calls.update&&argument==2{
            return true,nil
        }
    }
    for _,call:=range r.endian.sites{
        site:=call.site
        if site==nil||site.function!=f||site.block!=block||call.invokeIndex!=index||call.put||argument!=0||
            call.input!=i.Inputs[0]||call.callable!=i.Callee{continue}
        return true,nil
    }
    for _,call:=range r.values.direct{
        if !same(call.site){continue}
        if call.site.origin==r.values.bytesEqual&&(argument==0||argument==1)||
            call.site.origin==r.values.shaSum256&&argument==0&&call.shaABI!=nil{
            return true,nil
        }
    }
    // The ordinary explicit manual byte argument is an invocation-local
    // readonly view, not arbitrary Rust access to the Go Slice backing.
    // The same final manual body verifier authenticates this invocation
    // and its separate user-owned source/wrapper before publication.
    if i.Symbol!=0&&i.Callee==0&&i.Receiver==IRReceiverNone&&i.Closure==0&&
        len(i.FieldPath)==0&&len(i.Places)==0&&!i.Spread&&!i.Ellipsis {
        target:=r.program.Function(i.Symbol)
        bound:=r.program.manualBodies[i.Symbol]
        if target!=nil&&target.ManualAdapter>0&&bound!=nil&&bound.function==target&&bound.bindings==r.bindings&&
            bound.decl!=nil&&target.Instance==i.Instance&&argument<len(bound.params)&&argument<len(bound.decl.spec.Args)&&
            bound.decl.spec.Args[argument]==typedIRManualVisibleBytesArg{
            value:=i.Inputs[argument]
            if value==0||int(value)>=len(f.Values){return false,fmt.Errorf("different actual sampled resource bytes argument")}
            actual:=f.Values[value].Type
            if actual==bound.params[argument]{return true,nil}
        }
    }
    return false,nil
}

func(r *typedIRManualResourcePlan) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||r.use==nil||add==nil{return fmt.Errorf("missing actual readonly resource operation site proof")}
    for _,site:=range r.use.sites{
        if site==nil||site.member==nil||site.function==nil||site.expression==nil{return fmt.Errorf("different actual readonly resource operation site")}
        role:="manual-resource-"+site.member.Spec.Role
        if site.open==nil{
            if err:=add(site.function,site.block,site.receiverIndex,site.expression,role+"-receiver");err!=nil{return err}
        }
        if err:=add(site.function,site.block,site.index,site.expression,role);err!=nil{return err}
    }
    root:=r.use.root
    if root==nil||root.open==nil||root.open.expression==nil{return fmt.Errorf("missing actual resource root store")}
    if err:=add(root.open.function,root.open.block,root.store,root.open.expression,"manual-resource-open-store");err!=nil{return err}
    for _,edge:=range r.use.forwards{
        if edge.location.function==nil||edge.expression==nil{return fmt.Errorf("missing actual resource positional forwarding site")}
        if err:=add(edge.location.function,edge.location.block,edge.loadIndex,edge.expression,"manual-resource-forward-receiver");err!=nil{return err}
        if err:=add(edge.location.function,edge.location.block,edge.location.index,edge.expression,"manual-resource-forward-invoke");err!=nil{return err}
    }
    return nil
}

func(r *typedIRManualResourcePlan) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if r==nil||r.program!=e.p||r.source==nil||r.use==nil||e.fn==nil{return "",false,fmt.Errorf("missing actual manual resource emitter proof")}
    if i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
    origin,_:=e.p.Symbols[i.Symbol].Object.(*types.Func)
    member:=r.source.members[origin]
    if member==nil{return "",false,nil}
    var found *typedIRManualResourceSite
    for _,site:=range r.use.sites{
        if site!=nil&&site.member==member&&site.function==e.fn&&
            reflect.DeepEqual(site.instruction,typedIRMethodSiteCloneInstruction(i)){
            if found!=nil{return "",true,fmt.Errorf("duplicate actual resource rendered operation")}
            found=site
        }
    }
    if found==nil{return "",true,fmt.Errorf("unproved actual direct manual resource invocation")}
    code,err:=renderTypedIRManualResourceCall(e,found,i)
    return code,true,err
}
