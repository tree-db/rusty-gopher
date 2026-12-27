package compiler

// Reusable checked direct-receiver field provenance. This is only a
// source/place identity credential, never a grant to write a field,
// form its address, or observe a mutable receiver through another path.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchiveReceiverFieldSource struct{
    root *typedIRArchiveFocusDecl
    selector *ast.SelectorExpr
    receiver *types.Var
    owner *types.Named
    field *types.Var
    ordinal int
}

func typedIRArchiveCheckedDirectReceiverFieldSource(root *typedIRArchiveFocusDecl,selector *ast.SelectorExpr)(*typedIRArchiveReceiverFieldSource,error){
    fail:=func()(*typedIRArchiveReceiverFieldSource,error){return nil,fmt.Errorf("different exact checked direct receiver field source")}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||owner==nil||sig==nil||sig.Recv()==nil||selector==nil||root.decl.Body==nil||
        selector.Pos()<root.decl.Body.Pos()||selector.End()>root.decl.Body.End(){return fail()}
    info:=root.owner.Info
    id,ok:=ast.Unparen(selector.X).(*ast.Ident)
    if !ok||info.Uses[id]!=sig.Recv(){return fail()}
    selection:=info.Selections[selector]
    if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||
        !types.Identical(selection.Recv(),sig.Recv().Type()){return fail()}
    field,ok:=selection.Obj().(*types.Var)
    record,recordOK:=owner.Underlying().(*types.Struct)
    ordinal:=selection.Index()[0]
    if !ok||!recordOK||!field.IsField()||ordinal<0||ordinal>=record.NumFields()||
        record.Field(ordinal)!=field||info.Uses[selector.Sel]!=field||!types.Identical(info.TypeOf(selector),field.Type()){
        return fail()
    }
    return &typedIRArchiveReceiverFieldSource{root:root,selector:selector,receiver:sig.Recv(),owner:owner,field:field,ordinal:ordinal},nil
}

type typedIRArchiveReceiverFieldPhysical struct{
    Field,Deref,ReceiverPlace IRPlaceID
    ReceiverValue IRValueID
    Source IRSpan
}

// Verifies the complete actual direct receiver ancestry and load.
// Both a readonly observer and an explicitly proved mutation may
// reuse this identity; the caller must separately prove operand use,
// guard/control flow, authority and any destination write.
func typedIRArchiveCheckedDirectReceiverFieldPhysical(p *IRProgram,f *IRFunction,source *typedIRArchiveReceiverFieldSource,
    fieldID IRPlaceID,producers map[IRValueID]IRInstr)(typedIRArchiveReceiverFieldPhysical,error){
    fail:=func() (typedIRArchiveReceiverFieldPhysical,error){return typedIRArchiveReceiverFieldPhysical{},fmt.Errorf("different exact checked direct receiver field physical ancestry")}
    if p==nil||f==nil||source==nil||source.root==nil||source.selector==nil||source.receiver==nil||source.owner==nil||source.field==nil||
        p.Entry!=0||p.Function(f.Symbol)!=f||f.Decl!=source.root.decl||p.SourcePackage(f.Package)!=source.root.owner||
        f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST!=source.root.file||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||
        p.Symbols[f.Receiver].ID!=f.Receiver||p.Symbols[f.Receiver].Object!=source.receiver||
        p.Symbols[f.Receiver].Kind!=IRSymbolVar||p.Symbols[f.Receiver].Global||p.Symbols[f.Receiver].External||
        fieldID==0||int(fieldID)>=len(f.Places){return fail()}
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    typeSame:=func(id IRTypeID,want types.Type)bool{actual:=goType(id);return actual!=nil&&want!=nil&&types.Identical(actual,want)}
    if !typeSame(p.Symbols[f.Receiver].Type,source.receiver.Type()){return fail()}
    selectorSpan:=p.SpanNode(source.selector)
    receiverSpan:=p.SpanNode(ast.Unparen(source.selector.X))
    if selectorSpan.File!=f.File||receiverSpan.File!=f.File||selectorSpan.End<=selectorSpan.Start||
        receiverSpan.End<=receiverSpan.Start{return fail()}
    field:=f.Places[fieldID]
    if field.ID!=fieldID||field.Kind!=IRPlaceField||field.Span!=selectorSpan||field.Symbol!=0||field.Base!=0||field.Index!=0||
        len(field.Field)!=1||field.Field[0]!=source.ordinal||!typeSame(field.Type,source.field.Type())||
        field.Parent==0||int(field.Parent)>=len(f.Places){return fail()}
    deref:=f.Places[field.Parent]
    if deref.ID!=field.Parent||deref.Kind!=IRPlaceDeref||deref.Span!=selectorSpan||deref.Parent!=0||deref.Symbol!=0||
        deref.Index!=0||len(deref.Field)!=0||deref.Base==0||int(deref.Base)>=len(f.Values)||
        f.Values[deref.Base].ID!=deref.Base||!typeSame(deref.Type,source.owner)||
        !typeSame(f.Values[deref.Base].Type,source.receiver.Type()){return fail()}
    load,ok:=producers[deref.Base]
    if !ok||load.Op!=IRLoad||load.Span!=receiverSpan||len(load.Inputs)!=0||len(load.Results)!=1||load.Results[0]!=deref.Base||
        len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places)||
        load.Type!=f.Values[deref.Base].Type||load.Symbol!=0||load.Callee!=0||load.Instance!=0||load.Closure!=0||
        load.Receiver!=IRReceiverNone||load.DeclaringReceiver!=0||len(load.FieldPath)!=0||load.Spread||load.Ellipsis||
        load.BoundMask!=0||len(load.CompositeKeys)!=0||load.Token!=token.ILLEGAL||load.Constant!=nil||load.Index!=0||
        len(load.SelectCases)!=0||load.SelectDefault{return fail()}
    slot:=f.Places[load.Places[0]]
    if slot.ID!=load.Places[0]||slot.Kind!=IRPlaceSymbol||slot.Span!=receiverSpan||slot.Symbol!=f.Receiver||
        slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||slot.Type!=p.Symbols[f.Receiver].Type{return fail()}
    return typedIRArchiveReceiverFieldPhysical{Field:fieldID,Deref:deref.ID,ReceiverPlace:slot.ID,ReceiverValue:deref.Base,Source:selectorSpan},nil
}
