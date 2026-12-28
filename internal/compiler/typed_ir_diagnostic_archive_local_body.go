package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strconv"
)

// A disposable diagnostic program is never returned or made available to
// ordinary emission. Its one actual checked source body and canonical
// opaque stock call boundaries are locally lowered and verified only.

type typedIRArchiveDiagnosticLocalBodyCall struct {
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    Signature string `json:"signature"`
    Inputs []string `json:"input_types"`
    Results []string `json:"result_types"`
    Instance IRInstanceID `json:"instance,omitempty"`
    TypeArgs []string `json:"type_args,omitempty"`
}
type typedIRArchiveLocalIRSpan struct {
    Known bool `json:"known"`
    Start int `json:"go_start,omitempty"`
    End int `json:"go_end,omitempty"`
}
type typedIRArchiveLocalIRFormal struct {
    Index int `json:"index"`
    Symbol IRSymbolID `json:"symbol"`
    Name string `json:"name"`
    Type string `json:"type"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRValue struct {
    ID IRValueID `json:"id"`
    Type string `json:"type"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRPlace struct {
    ID IRPlaceID `json:"id"`
    Kind string `json:"kind"`
    Type string `json:"type"`
    ArrayLength *int64 `json:"array_length,omitempty"`
    Symbol IRSymbolID `json:"symbol,omitempty"`
    Name string `json:"name,omitempty"`
    Parent IRPlaceID `json:"parent,omitempty"`
    Base IRValueID `json:"base,omitempty"`
    Index IRValueID `json:"index,omitempty"`
    Field []int `json:"field_path,omitempty"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRInstruction struct {
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Op string `json:"op"`
    Type string `json:"type,omitempty"`
    Symbol IRSymbolID `json:"symbol,omitempty"`
    Name string `json:"name,omitempty"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
    Places []IRPlaceID `json:"places"`
    BoundMask uint8 `json:"bound_mask"`
    Token string `json:"token,omitempty"`
    ScalarConstant string `json:"scalar_constant,omitempty"`
    Instance IRInstanceID `json:"instance,omitempty"`
    Callee IRValueID `json:"callee,omitempty"`
    Spread bool `json:"spread,omitempty"`
    FieldPath []int `json:"field_path,omitempty"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRReturn struct {
    Block IRBlockID `json:"block"`
    Inputs []IRValueID `json:"inputs"`
    UseResultSlots bool `json:"use_result_slots"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRBranch struct {
    Block IRBlockID `json:"block"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRJump struct {
    Block IRBlockID `json:"block"`
    Target IRBlockID `json:"target"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveLocalIRReturnedReceiverDescriptor struct {
    Field IRPlaceID `json:"field_place"`
    Index IRPlaceID `json:"index_place"`
    RootField IRPlaceID `json:"receiver_field_place"`
    Descriptor IRValueID `json:"descriptor_value"`
    ReturnBlock IRBlockID `json:"return_block"`
    Source typedIRArchiveLocalIRSpan `json:"source_span"`
}
type typedIRArchiveLocalFragmentObservation struct{
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Receipt *typedIRFocusedLocalFragmentReceipt `json:"receipt,omitempty"`
    MethodReceipt *typedIRFocusedLocalMethodFragmentReceipt `json:"method_receipt,omitempty"`
    SearchMethodReceipt *typedIRFocusedLocalSearchMethodFragmentReceipt `json:"search_method_receipt,omitempty"`
    PrimitiveReadReceipt *typedIRFocusedLocalPrimitiveReadReceipt `json:"primitive_read_receipt,omitempty"`
    ScalarGetterReceipt *typedIRFocusedLocalScalarGetterReceipt `json:"scalar_getter_receipt,omitempty"`
    MutationMethodReceipt *typedIRFocusedLocalMutationMethodFragmentReceipt `json:"mutation_method_receipt,omitempty"`
    FormalMutationMethodReceipt *typedIRFocusedLocalFormalMutationMethodFragmentReceipt `json:"formal_mutation_method_receipt,omitempty"`
    EndianAppendReceipt *typedIRFocusedLocalEndianAppendFragmentReceipt `json:"endian_append_receipt,omitempty"`
    EndianReadReceipt *typedIRFocusedLocalEndianReadFragmentReceipt `json:"endian_read_receipt,omitempty"`
    ScalarStockReceipt *typedIRFocusedLocalScalarStockFragmentReceipt `json:"scalar_stock_receipt,omitempty"`
    ClosureReceipt *typedIRFocusedLocalClosureFragmentReceipt `json:"closure_receipt,omitempty"`
    FunctionClosureReceipt *typedIRFocusedLocalFunctionClosureFragmentReceipt `json:"function_closure_receipt,omitempty"`
}
type typedIRArchiveDiagnosticLocalBodyReport struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Declaration *typedIRArchiveDiagnosticSourceDeclaration `json:"declaration,omitempty"`
    StartupExpanded bool `json:"startup_expanded"`
    EmissionAuthority bool `json:"emission_authority"`
    Blocks int `json:"blocks"`
    Instructions int `json:"instructions"`
    Values int `json:"values"`
    Places int `json:"places"`
    Operations map[string]int `json:"operations"`
    Calls []typedIRArchiveDiagnosticLocalBodyCall `json:"calls"`
    FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
    ValueRows []typedIRArchiveLocalIRValue `json:"value_rows"`
    PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows"`
    InstructionRows []typedIRArchiveLocalIRInstruction `json:"instruction_rows"`
    Returns []typedIRArchiveLocalIRReturn `json:"returns"`
    Receiver *typedIRArchiveLocalIRFormal `json:"receiver,omitempty"`
    Branches []typedIRArchiveLocalIRBranch `json:"branches,omitempty"`
    Jumps []typedIRArchiveLocalIRJump `json:"jumps,omitempty"`
    ReturnedReceiverDescriptors []typedIRArchiveLocalIRReturnedReceiverDescriptor `json:"returned_receiver_descriptors,omitempty"`
    Fragment *typedIRArchiveLocalFragmentObservation `json:"fragment,omitempty"`
    MethodClosure *typedIRArchiveLocalMethodClosureReport `json:"method_closure,omitempty"`
    FunctionClosure *typedIRArchiveLocalFunctionClosureReport `json:"function_closure,omitempty"`
    closureSymbolCustody *typedIRArchiveClosureSymbolCustody // private checked objects, never serialized
    EndianAppend *typedIRArchiveLocalEndianAppendReceipt `json:"endian_append,omitempty"`
    EndianRead *typedIRArchiveLocalEndianReadReceipt `json:"endian_read,omitempty"`
    ScalarStock *typedIRArchiveLocalScalarStockReceipt `json:"scalar_stock,omitempty"`
    MethodMutation *typedIRArchiveLocalMethodMutationReport `json:"method_mutation,omitempty"`
    FormalReceiverMutation *typedIRArchiveLocalFormalReceiverMutationReport `json:"formal_receiver_mutation,omitempty"`
}

// The same focused private graph can root either an original
// receiverless declaration or an exact direct nongeneric pointer-receiver
// local method. This check is source identity only, not method dispatch
// or a provider/ordinary entry grant.
func typedIRArchiveFocusLocalSignature(root *typedIRArchiveFocusDecl)(*types.Signature,*types.Named,error){
    fail:=func()(*types.Signature,*types.Named,error){return nil,nil,fmt.Errorf("different actual focused local declaration or pointer receiver")}
    if root==nil||root.owner==nil||root.owner.Type==nil||root.owner.Info==nil||root.origin==nil||root.decl==nil||
        root.decl.Body==nil||root.row.Generic||root.row.Status!="source_checked_unprobed"||root.origin.Origin()!=root.origin||
        root.origin.Pkg()!=root.owner.Type||root.owner.Info.Defs[root.decl.Name]!=root.origin{return fail()}
    sig,ok:=root.origin.Type().(*types.Signature)
    if !ok||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
    if sig.Recv()==nil{
        if root.row.Role!="function"||root.decl.Recv!=nil||root.origin.Parent()!=root.owner.Type.Scope()||
            root.owner.Type.Scope().Lookup(root.origin.Name())!=root.origin{return fail()}
        return sig,nil,nil
    }
    if root.row.Role!="method"||root.decl.Recv==nil||len(root.decl.Recv.List)!=1||len(root.decl.Recv.List[0].Names)!=1{return fail()}
    field:=root.decl.Recv.List[0]
    if root.owner.Info.Defs[field.Names[0]]!=sig.Recv()||!types.Identical(root.owner.Info.TypeOf(field.Type),sig.Recv().Type()){return fail()}
    pointer,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
    if !ok{return fail()}
    owner,ok:=types.Unalias(pointer.Elem()).(*types.Named)
    if !ok||owner.Obj()==nil||owner.Obj().Pkg()!=root.owner.Type||root.owner.Type.Scope().Lookup(owner.Obj().Name())!=owner.Obj()||
        typedIRParamLen(owner.TypeParams())!=0||(owner.TypeArgs()!=nil&&owner.TypeArgs().Len()!=0){return fail()}
    if _,ok:=owner.Underlying().(*types.Struct);!ok{return fail()}
    selected:=types.NewMethodSet(sig.Recv().Type()).Lookup(root.owner.Type,root.origin.Name())
    if selected==nil||selected.Kind()!=types.MethodVal||selected.Obj()!=root.origin||len(selected.Index())!=1||
        !types.Identical(selected.Recv(),sig.Recv().Type()){return fail()}
    return sig,owner,nil
}

type typedIRArchiveFocusLocalStockCall struct{
    origin *types.Func
    signature *types.Signature
    args []types.Type
}
type typedIRArchiveFocusLocalField struct{
    object *types.Var
    index int
    indexOnlyRange bool
    indexed *typedIRArchiveFocusLocalIndexedField
}
type typedIRArchiveFocusLocalIndexedField struct{
    rootField [2]int
    indexPlace [2]int
    indexValue [2]int
    element types.Type
    indexObject *types.Var
    returnDescriptor bool
}

// A bound receiver-slice range element may be copied into a private
// local only when its actual checked type cannot carry an alias.
// Bound traversal is independent of nominal spelling and rejects any
// recursive or unproved reference-bearing carrier.
func typedIRArchiveFocusReferenceFreeRangeElement(t types.Type)bool{
    seen:=map[types.Type]uint8{}
    work:=0
    var visit func(types.Type,int)bool
    visit=func(t types.Type,depth int)bool{
        work++
        if t==nil||work>1024||depth>64{return false}
        t=types.Unalias(t)
        if seen[t]!=0{return seen[t]==2}
        seen[t]=1
        switch x:=t.(type){
        case *types.Basic:
            if x.Info()&types.IsUntyped!=0||x.Info()&(types.IsBoolean|types.IsNumeric)==0{return false}
        case *types.Named:
            if !visit(x.Underlying(),depth+1){return false}
        case *types.Array:
            if !visit(x.Elem(),depth+1){return false}
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{if !visit(x.Field(j).Type(),depth+1){return false}}
        default:return false
        }
        seen[t]=2
        return true
    }
    return visit(t,0)
}

type typedIRArchiveFocusLocalScope struct {
    program *IRProgram
    root *typedIRArchiveFocusDecl
    methodClosure *typedIRArchiveFocusMethodClosure // exact alternate two-method source-only diagnostic
    rootCuts *typedIRArchiveFocusRootCutPlan // exact private one-body cut shell
    ownerRegistry *typedIRArchiveFocusOwnerRegistry // finite checked cross-owner function source-only diagnostic
}
func(s *typedIRArchiveFocusLocalScope)matches(order []*Package,roots []typedIRRoot)bool{
    if s!=nil&&s.ownerRegistry!=nil{return s.ownerRegistry.matches(s,order,roots)}
    if s==nil||s.program==nil||s.root==nil||s.root.owner==nil||s.root.owner.Info==nil||
        s.root.decl==nil||s.root.decl.Body==nil||s.root.origin==nil||
        len(order)!=1||order[0]!=s.root.owner||len(roots)!=1||roots[0].Func!=s.root.origin||len(roots[0].TypeArgs)!=0||
        s.root.owner.Info.Defs[s.root.decl.Name]!=s.root.origin||s.root.origin.Origin()!=s.root.origin||
        s.program.Entry!=0||len(s.program.InitPackages)!=0||len(s.program.Packages)!=2||
        s.program.SourcePackage(1)!=s.root.owner||s.program.packageIDs[s.root.owner.Type]!=1||len(s.program.Files)!=2||
        s.program.fileIDs[s.root.file]!=1||s.program.Files[1].AST!=s.root.file||
        s.program.manualPlan!=nil||s.program.archiveSource!=nil||s.program.externalPlan!=nil||
        len(s.program.Functions)!=0||len(s.program.Symbols)!=1||len(s.program.Types)!=1{
        return false
    }
    _,_,err:=typedIRArchiveFocusLocalSignature(s.root)
    return err==nil&&(s.methodClosure==nil||s.methodClosure.matches(s.root))&&
        (s.rootCuts==nil||s.methodClosure==nil&&s.rootCuts.matchesRoot(s.root))
}
func(s *typedIRArchiveFocusLocalScope) checkedDeclarations()[]*typedIRArchiveFocusDecl{
    if s.ownerRegistry!=nil{return s.ownerRegistry.declarations}
    if s.methodClosure!=nil{return []*typedIRArchiveFocusDecl{s.root,s.methodClosure.child}}
    return []*typedIRArchiveFocusDecl{s.root}
}

// The focused method probe may consume only this exact private
// nonstartup graph, never a fabricated ordinary concrete root.
func(s *typedIRArchiveFocusLocalScope)matchesBoundMethod(p *IRProgram,b *typedIRInstanceBindings,origin *types.Func)bool{
    if s==nil||s.methodClosure!=nil||s.ownerRegistry!=nil||s.program!=p||p==nil||b==nil||b.Program!=p||b.Graph==nil||s.root==nil||s.root.origin!=origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||len(p.Packages)!=2||
        p.SourcePackage(1)!=s.root.owner||len(p.Files)!=2||p.Files[1].AST!=s.root.file||
        p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        len(b.Graph.order)!=1||b.Graph.order[0]!=s.root.owner||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        len(b.Graph.decls)!=1||b.Graph.expanded!=len(b.Graph.instances){return false}
    _,owner,e:=typedIRArchiveFocusLocalSignature(s.root)
    decl,ok:=b.Graph.decls[origin]
    return e==nil&&owner!=nil&&ok&&decl.p==s.root.owner&&decl.decl==s.root.decl&&
        (s.rootCuts==nil||s.rootCuts.matchesGraph(b.Graph,s.root))
}

func typedIRArchiveDiagnosticLocalBody(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,fragment bool,fragmentProfile *typedIRStockProfile,appendProfile ...string)*typedIRArchiveDiagnosticLocalBodyReport{
    if focus!=nil&&len(focus.Bodies)==2&&(len(appendProfile)==0||len(appendProfile)==1&&appendProfile[0]==""){return typedIRArchiveDiagnosticLocalMethodClosure(l,rows,entries,root,idx,focus,budget,fragment)}
    return typedIRArchiveDiagnosticLocalBodySelected(l,rows,entries,root,idx,focus,budget,fragment,fragmentProfile,nil,appendProfile...)
}
func typedIRArchiveDiagnosticLocalBodySelected(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,fragment bool,fragmentProfile *typedIRStockProfile,
    childSelection *typedIRArchiveFocusMethodClosure,appendProfile ...string)(out *typedIRArchiveDiagnosticLocalBodyReport){
    out=&typedIRArchiveDiagnosticLocalBodyReport{Schema:"go2rust-archive-diagnostic-focused-local-ir/v1",Status:"refused",
        Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
        PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
    if root!=nil{out.Root=root.row.ID}
    if fragment{out.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"blocked_by_local_ir"}}
    fail:=func(reason string)*typedIRArchiveDiagnosticLocalBodyReport{
        r:=&typedIRArchiveDiagnosticLocalBodyReport{Schema:out.Schema,Root:out.Root,Declaration:out.Declaration,
            Status:"refused",Failure:reason,Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
            PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
        if fragment{r.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"blocked_by_local_ir"}}
        return r
    }
    defer func(){if recover()!=nil{out=fail("independent local typed IR diagnostic interrupted")}}()
    selected:=false
    if focus!=nil&&root!=nil&&focus.Complete&&focus.Status=="complete_static_census"{
        if childSelection==nil{selected=focus.Root==root.row.ID&&len(focus.Bodies)==1&&focus.Bodies[0]==root.row
        }else{selected=!fragment&&childSelection.focus==focus&&childSelection.child==root&&childSelection.matches(childSelection.root)}
    }
    if l==nil||l.c==nil||l.sizes==nil||root==nil||idx==nil||root.owner==nil||root.decl==nil||root.origin==nil||
        !selected||idx.byID[root.row.ID]!=root||idx.byOrigin[root.origin]!=root||
        root.owner.Info==nil||root.owner.Type==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||
        root.row.Generic||root.row.Status!="source_checked_unprobed"||root.decl.Body==nil{
        return fail("local body requires one exact non-generic checked focus")
    }
    if err:=budget.spendReceipt(0,root.row.ID,root.row.Function,root.row.Role,root.row.GoFile,root.row.GoSHA256,root.row.GoFileVersion,
        root.row.DeclarationSHA256,root.row.BodySHA256,root.row.Signature,root.row.Status);err!=nil{return fail(err.Error())}
    decl:=root.row;out.Declaration=&decl
    if focus.VisitedNodes<=0||focus.VisitedNodes>4096||root.row.End-root.row.Start>64<<10{return fail("focused local source body exceeds bound")}
    sig,methodOwner,signatureErr:=typedIRArchiveFocusLocalSignature(root)
    if signatureErr!=nil{return fail(signatureErr.Error())}
    var mutation *typedIRArchiveFocusMethodMutation
    var formalMutation *typedIRArchiveFocusFormalReceiverMutation
    if methodOwner!=nil&&childSelection==nil{
        mutation=typedIRArchiveFocusMethodResetSource(root,focus)
        if mutation==nil{formalMutation=typedIRArchiveFocusFormalReceiverMutationSource(root,focus)}
    }
    info:=root.owner.Info
    std:=map[string]*types.Package{}
    checkStock:=func(pkg *types.Package)bool{
        if pkg==nil{return false}
        name:=pkg.Path()
        if name=="unsafe"||name=="C"||entries[name]!=nil||!rows[name].Standard||!rows[name].Goroot{return false}
        if old:=std[name];old!=nil{return old==pkg}
        actual,err:=l.check(name)
        if err!=nil||actual!=pkg||!pkg.Complete(){return false}
        std[name]=pkg;return true
    }
    localVars:=map[*types.Var]bool{}
    localConsts:=map[*types.Const]bool{}
    if sig.Recv()!=nil{localVars[sig.Recv()]=true}
    for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
        if tuple!=nil{for j:=0;j<tuple.Len();j++{localVars[tuple.At(j)]=true}}
    }
    var endianAppend *typedIRArchiveFocusEndianAppendSource
    var endianRead *typedIRArchiveFocusEndianReadSource
    var scalarStock *typedIRArchiveFocusScalarStockSource
    var scalarPhysical *typedIRArchiveScalarStockPhysical
    if methodOwner==nil&&typedIRArchiveScalarStockCandidate(sig,focus){
        var e error
        scalarStock,e=typedIRArchiveFocusScalarStockSourceFor(l,root,focus,sig,checkStock,budget)
        if e!=nil{return fail(e.Error())}
    }else if methodOwner==nil{
        for _,edge:=range focus.Sites{
            if edge.Site.Kind=="opaque_callable"&&(edge.Site.Receiver!=""||len(edge.Site.Selection)!=0){
                var e error
                if edge.Site.Package=="encoding/binary"&&(edge.Site.Name=="Uint16"||edge.Site.Name=="Uint32"||edge.Site.Name=="Uint64"){
                    endianRead,e=typedIRArchiveFocusEndianReadSourceFor(l,root,idx,focus,sig,checkStock,budget)
                }else{endianAppend,e=typedIRArchiveFocusEndianAppendSourceFor(l,root,focus,sig,checkStock,budget)}
                if e!=nil{return fail(e.Error())}
                break
            }
        }
    }
    var primitiveRead *typedIRFocusedPrimitiveReadPlan
    if fragment&&methodOwner==nil&&endianAppend==nil&&endianRead==nil&&scalarStock==nil&&childSelection==nil{primitiveRead=typedIRFocusedPrimitiveReadSource(root,focus)}
    focusSites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,edge:=range focus.Sites{
        site:=edge.Site
        if childSelection!=nil&&site.Owner==childSelection.root.row.ID{continue} // exact other already verified method
        if site.Owner!=root.row.ID||site.GoFile!=root.row.GoFile||site.GoSHA256!=root.fileSHA||
            site.ClosureDepth!=0||site.Invocation!="call"||(site.Generic&&methodOwner==nil)||
            site.Start<root.row.Start||site.End<=site.Start||site.End>root.row.End{
            return fail("different actual focused local body call site")
        }
        switch site.Kind{
        case "opaque_callable":
            if edge.Boundary!="opaque_package"||site.Target!=""||
                ((site.Receiver!=""||len(site.Selection)!=0)&&(endianAppend==nil||endianAppend.site!=[2]int{site.Start,site.End})&&
                    (endianRead==nil||endianRead.site!=[2]int{site.Start,site.End})&&
                    (scalarStock==nil||scalarStock.sites[[2]int{site.Start,site.End}].methodSelector==nil)){
                return fail("local body requires direct canonical opaque stock call only")
            }
        case "builtin","conversion":
            if site.Generic||edge.Boundary!=""{return fail("local body requires ordinary builtin or conversion")}
        default:return fail("local body has a non-ordinary focused call boundary")
        }
        key:=[2]int{site.Start,site.End};if _,ok:=focusSites[key];ok{return fail("duplicate actual focused local call")}
        focusSites[key]=edge
    }
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual focused local physical file")}
    callNames:=map[*ast.Ident]types.Object{}
    stockCalls:=map[[2]int]typedIRArchiveFocusLocalStockCall{}
    fieldCalls:=map[*ast.Ident]*types.Var{}
    fieldSites:=map[[2]int]typedIRArchiveFocusLocalField{}
    matched:=map[[2]int]bool{}
    problem:=""
    parents:=parentNodes(root.decl.Body)
    outer:=func(node ast.Node)ast.Node{
        for {par,ok:=parents[node].(*ast.ParenExpr);if !ok{return node};node=par}
    }
    usesObject:=func(expr ast.Expr,obj types.Object)bool{
        id,ok:=ast.Unparen(expr).(*ast.Ident)
        return ok&&obj!=nil&&info.Uses[id]==obj
    }
    receiverRead:=func(id *ast.Ident)bool{
        node:=outer(id)
        switch parent:=parents[node].(type){
        case *ast.SelectorExpr:
            return parent.X==node&&fieldCalls[parent.Sel]!=nil
        case *ast.BinaryExpr:
            if parent.Op!=token.EQL&&parent.Op!=token.NEQ{return false}
            if parent.X==node{return usesObject(parent.Y,types.Universe.Lookup("nil"))}
            if parent.Y==node{return usesObject(parent.X,types.Universe.Lookup("nil"))}
        }
        return false
    }
    fieldKey:=func(node ast.Node)([2]int,bool){
        if node==nil||l.c.fs.File(node.Pos())!=tf||l.c.fs.File(node.End())!=tf{return [2]int{},false}
        key:=[2]int{tf.Offset(node.Pos()),tf.Offset(node.End())}
        return key,key[0]>=root.row.Start&&key[1]>key[0]&&key[1]<=root.row.End
    }
    // Exact direct receiver field identity shared by the direct and
    // bounded indexed-field observation paths.
    directReceiverField:=func(x *ast.SelectorExpr)(*types.Var,int,bool){
        if methodOwner==nil||x==nil{return nil,0,false}
        sel:=info.Selections[x]
        if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||
            !types.Identical(sel.Recv(),sig.Recv().Type())||!usesObject(x.X,sig.Recv()){return nil,0,false}
        f,ok:=sel.Obj().(*types.Var)
        if !ok||!f.IsField(){return nil,0,false}
        record:=methodOwner.Underlying().(*types.Struct)
        i:=sel.Index()[0]
        if i<0||i>=record.NumFields()||record.Field(i)!=f||!types.Identical(info.TypeOf(x),f.Type())||info.Uses[x.Sel]!=f{return nil,0,false}
        _,ok=fieldKey(x);return f,i,ok
    }
    // The only new indexed form is a direct receiver slice of checked
    // value records indexed by a private checked int slot, followed by
    // one exact nonpromoted field selection. Scalar fields are observed
    // only in a value comparison; slice fields may leave through the
    // method's exact direct return descriptor (explicit alias receipt).
    indexedReceiverField:=func(x *ast.SelectorExpr)(*types.Var,int,*typedIRArchiveFocusLocalIndexedField,bool){
        no:=func()(*types.Var,int,*typedIRArchiveFocusLocalIndexedField,bool){return nil,0,nil,false}
        if methodOwner==nil||x==nil||sig.Results().Len()!=1{return no()}
        ix,ok:=ast.Unparen(x.X).(*ast.IndexExpr);if !ok{return no()}
        direct,ok:=ast.Unparen(ix.X).(*ast.SelectorExpr);if !ok{return no()}
        rootField,_,ok:=directReceiverField(direct);if !ok{return no()}
        slice,ok:=rootField.Type().Underlying().(*types.Slice);if !ok{return no()}
        element:=slice.Elem()
        record,ok:=element.Underlying().(*types.Struct);if !ok||!types.Identical(info.TypeOf(ix),element)||!info.Types[ix].Addressable(){return no()}
        id,ok:=ast.Unparen(ix.Index).(*ast.Ident);if !ok{return no()}
        indexObject,ok:=info.Uses[id].(*types.Var)
        if !ok||indexObject==sig.Recv()||indexObject.IsField()||indexObject.Pkg()!=root.owner.Type||indexObject.Parent()==root.owner.Type.Scope()||
            !types.Identical(indexObject.Type(),types.Typ[types.Int])||!types.Identical(info.TypeOf(ix.Index),types.Typ[types.Int]){return no()}
        selection:=info.Selections[x]
        if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||
            !types.Identical(selection.Recv(),element){return no()}
        f,ok:=selection.Obj().(*types.Var);if !ok||!f.IsField(){return no()}
        i:=selection.Index()[0]
        if i<0||i>=record.NumFields()||record.Field(i)!=f||info.Uses[x.Sel]!=f||!types.Identical(info.TypeOf(x),f.Type()){return no()}
        node:=outer(x)
        returned:=false
        switch parent:=parents[node].(type){
        case *ast.BinaryExpr:
            basic,ok:=f.Type().Underlying().(*types.Basic)
            if !ok||basic.Info()&(types.IsBoolean|types.IsNumeric|types.IsString)==0{return no()}
            switch parent.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return no()}
        case *ast.ReturnStmt:
            if _,ok:=f.Type().Underlying().(*types.Slice);!ok||len(parent.Results)!=1||parent.Results[0]!=node||
                !types.Identical(sig.Results().At(0).Type(),f.Type()){return no()}
            returned=true
        default:return no()
        }
        rootKey,ok:=fieldKey(direct);if !ok{return no()}
        indexKey,ok:=fieldKey(ix);if !ok{return no()}
        valueKey,ok:=fieldKey(id);if !ok{return no()}
        if _,ok=fieldKey(x);!ok{return no()}
        return f,i,&typedIRArchiveFocusLocalIndexedField{rootField:rootKey,indexPlace:indexKey,indexValue:valueKey,
            element:element,indexObject:indexObject,returnDescriptor:returned},true
    }
    fieldRead:=func(expr *ast.SelectorExpr,field *types.Var)bool{
        node:=outer(expr)
        // Direct receiver slices remain observed only through length,
        // range, canonical ordered-search, or the bounded indexed
        // element-field grammar. The latter can explicitly record a
        // nested returned descriptor alias; no mutation or address
        // authorization follows from this source-only diagnostic.
        if _,ok:=field.Type().Underlying().(*types.Slice);ok{
            switch parent:=parents[node].(type){
            case *ast.IndexExpr:
                if parent.X!=node{return false}
                outerIndex:=outer(parent)
                nested,ok:=parents[outerIndex].(*ast.SelectorExpr)
                if !ok||nested.X!=outerIndex{return false}
                _,_,receipt,ok:=indexedReceiverField(nested)
                key,known:=fieldKey(expr)
                return ok&&known&&receipt.rootField==key
            case *ast.RangeStmt:
                if parent.X!=node{return false}
                if !irRangeVar(parent.Value){return true}
                // Assignment destinations must also be exact private
                // checked value slots, not projected/boxed/reference
                // carriers for a receiver-derived element.
                value,ok:=ast.Unparen(parent.Value).(*ast.Ident)
                if !ok{return false}
                slot,ok:=info.ObjectOf(value).(*types.Var)
                slice:=field.Type().Underlying().(*types.Slice)
                return ok&&slot!=sig.Recv()&&!slot.IsField()&&slot.Pkg()==root.owner.Type&&slot.Parent()!=root.owner.Type.Scope()&&
                    types.AssignableTo(slice.Elem(),slot.Type())&&typedIRArchiveFocusReferenceFreeRangeElement(slice.Elem())&&
                    typedIRArchiveFocusReferenceFreeRangeElement(slot.Type())
            case *ast.CallExpr:
                if len(parent.Args)==0||parent.Args[0]!=node{return false}
                obj,sel,_,kind:=typedIRArchiveDiagnosticCallObject(info,parent.Fun)
                if sel!=nil{return false}
                if kind=="builtin"{return obj==types.Universe.Lookup("len")||obj==types.Universe.Lookup("cap")}
                fn,ok:=obj.(*types.Func)
                return kind=="direct_function"&&ok&&fn.Pkg()!=nil&&fn.Pkg().Path()=="slices"&&fn.Name()=="BinarySearch"&&
                    fn.Origin()==fn&&fn.Pkg().Scope().Lookup(fn.Name())==fn&&checkStock(fn.Pkg())
            }
            return false
        }
        basic,ok:=field.Type().Underlying().(*types.Basic)
        if !ok||basic.Kind()==types.UnsafePointer{return false}
        switch parent:=parents[node].(type){
        case *ast.BinaryExpr:return true
        case *ast.UnaryExpr:return parent.Op!=token.AND
        case *ast.IfStmt:return parent.Cond==node
        case *ast.ReturnStmt:return true
        case *ast.AssignStmt:
            for _,rhs:=range parent.Rhs{if rhs==node{return true}}
        case *ast.CallExpr:
            for _,arg:=range parent.Args{if arg==node{return true}}
        }
        return false
    }
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if node==nil||problem!=""{return problem==""}
        switch x:=node.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:
            problem="local body has closure or concurrent/deferred source";return false
        case *ast.Ident:
            if v,ok:=info.Defs[x].(*types.Var);ok&&v!=nil{
                if v.IsField()||v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope(){problem="local body declaration is not an ordinary private slot";return false}
                localVars[v]=true
            }
            if v,ok:=info.Defs[x].(*types.Const);ok&&v!=nil{
                if v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope()||v.Pos()!=x.Pos()||v.Name()!=x.Name||v.Val()==nil{
                    problem="local body constant is not an exact private checked declaration";return false
                }
                localConsts[v]=true
            }
        case *ast.SelectorExpr:
            if (endianAppend!=nil&&x==endianAppend.methodSelector)||(endianRead!=nil&&x==endianRead.methodSelector)||(scalarStock!=nil&&scalarStock.methodSelectors[x]){return true}
            if selection:=info.Selections[x];selection!=nil{
                field,i,ok:=directReceiverField(x)
                var indexed *typedIRArchiveFocusLocalIndexedField
                if ok{
                    if !fieldRead(x,field)&&!mutation.admitsField(x,field,i)&&!formalMutation.admitsField(x,field,i){
                        problem="local body has an unproved direct receiver field selection";return false
                    }
                }else{
                    field,i,indexed,ok=indexedReceiverField(x)
                    if !ok{problem="local body has an unproved direct receiver field selection";return false}
                }
                key,ok:=fieldKey(x);if !ok{problem="different actual receiver field source site";return false}
                if _,exists:=fieldSites[key];exists{problem="duplicate actual receiver field source site";return false}
                indexOnlyRange:=false
                if r,ok:=parents[outer(x)].(*ast.RangeStmt);ok&&r.X==outer(x){indexOnlyRange=!irRangeVar(r.Value)}
                fieldCalls[x.Sel]=field;fieldSites[key]=typedIRArchiveFocusLocalField{object:field,index:i,indexOnlyRange:indexOnlyRange,indexed:indexed}
            }
        case *ast.CallExpr:
            if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf{problem="different actual local call extent";return false}
            key:=[2]int{tf.Offset(x.Pos()),tf.Offset(x.End())}
            edge,ok:=focusSites[key]
            if !ok||matched[key]{problem="different local focus call roster";return false};matched[key]=true
            obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
            if endianAppend!=nil&&x==endianAppend.call{
                id:=endianAppend.methodSelector.Sel
                if obj!=endianAppend.method||sel!=endianAppend.selection||generic||kind!="direct_method"||
                    callNames[id]!=nil||info.Uses[id]!=obj{problem="different exact focused canonical endian source call";return false}
                callNames[id]=obj
                return true
            }
            if scalarStock!=nil{if row,exists:=scalarStock.calls[x];exists&&row.methodSelector!=nil{
                id:=row.methodSelector.Sel
                if obj!=row.fn||sel!=row.selection||generic||kind!="direct_method"||callNames[id]!=nil||info.Uses[id]!=obj{problem="different actual checked scalar stock method";return false}
                callNames[id]=obj;return true
            }}
            if endianRead!=nil&&x==endianRead.call{
                id:=endianRead.methodSelector.Sel
                if obj!=endianRead.method||sel!=endianRead.selection||generic||kind!="direct_method"||
                    callNames[id]!=nil||info.Uses[id]!=obj{problem="different exact focused canonical endian source call";return false}
                callNames[id]=obj
                return true
            }
            if sel!=nil||generic!=edge.Site.Generic{problem="local body has method or different generic call site";return false}
            if kind=="conversion"{
                if edge.Site.Kind!="conversion"{problem="different checked local conversion";return false}
                return true
            }
            var ident *ast.Ident
            funExpr:=ast.Unparen(x.Fun)
            switch g:=funExpr.(type){case *ast.IndexExpr:funExpr=ast.Unparen(g.X);case *ast.IndexListExpr:funExpr=ast.Unparen(g.X)}
            switch fun:=funExpr.(type){
            case *ast.Ident:ident=fun
            case *ast.SelectorExpr:ident=fun.Sel
            }
            if ident==nil||info.Uses[ident]!=obj||obj==nil{problem="different actual checked local callable object";return false}
            if _,exists:=callNames[ident];exists{problem="duplicate local callable source identity";return false}
            callNames[ident]=obj
            switch kind{
            case "builtin":
                if edge.Site.Kind!="builtin"||obj.Parent()!=types.Universe{problem="different checked local builtin object";return false}
            case "direct_function":
                fn,ok:=obj.(*types.Func)
                if !ok||fn.Origin()!=fn||!checkStock(fn.Pkg())||fn.Pkg().Scope().Lookup(fn.Name())!=fn||
                    edge.Site.Kind!="opaque_callable"||edge.Site.Package!=fn.Pkg().Path()||edge.Site.Name!=fn.Name(){
                    problem="local body lacks canonical checked opaque stock function";return false
                }
                signature,ok:=info.TypeOf(x.Fun).(*types.Signature)
                if !ok||signature.Recv()!=nil||typedIRParamLen(signature.TypeParams())!=0||typedIRParamLen(signature.RecvTypeParams())!=0{
                    problem="local body lacks concrete checked opaque signature";return false
                }
                var args []types.Type
                if generic{
                    instance,ok:=info.Instances[ident]
                    if !ok||instance.TypeArgs==nil||instance.TypeArgs.Len()==0||instance.TypeArgs.Len()>8||
                        !types.Identical(instance.Type,signature){problem="different actual generic opaque instance";return false}
                    for j:=0;j<instance.TypeArgs.Len();j++{args=append(args,instance.TypeArgs.At(j))}
                    actual,err:=types.Instantiate(types.NewContext(),fn.Type(),args,true)
                    if err!=nil||!types.Identical(actual,signature){problem="different actual checked generic opaque instantiation";return false}
                }else if !types.Identical(fn.Type(),signature){
                    problem="different actual checked opaque signature";return false
                }
                stockCalls[key]=typedIRArchiveFocusLocalStockCall{origin:fn,signature:signature,args:args}
            default:problem="local body has a non-direct checked callable";return false
            }
        }
        return true
    })
    if problem!=""||len(matched)!=len(focusSites){if problem==""{problem="incomplete actual local focus call roster"};return fail(problem)}
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if node==nil||problem!=""{return problem==""}
        id,ok:=node.(*ast.Ident);if !ok{return true}
        if info.Defs[id]!=nil||id.Name=="_"{return true}
        obj:=info.Uses[id]
        switch v:=obj.(type){
        case *types.Var:
            if v==sig.Recv(){if !receiverRead(id){problem="local body receiver escapes direct read profile"}}else if !localVars[v]&&fieldCalls[id]!=v&&
                (endianAppend==nil||id!=endianAppend.endianValue.Sel||v!=endianAppend.endian)&&
                (endianRead==nil||!((id==endianRead.endianValue.Sel&&v==endianRead.endian)||(endianRead.cutUses[id]&&v==endianRead.cut)))&&
                (scalarStock==nil||scalarStock.receivers[id]!=v){problem="local body references non-private variable"}
        case *types.Func,*types.Builtin:
            if callNames[id]!=obj{problem="local body references non-call function object"}
        case *types.Const:
            if v.Pkg()==nil{
                if v.Parent()!=types.Universe||types.Universe.Lookup(v.Name())!=v{problem="local body references noncanonical predeclared constant"}
            }else if !localConsts[v]&&(endianAppend==nil||id!=endianAppend.lengthUse||v!=endianAppend.lengthConst)&&
                (endianRead==nil||endianRead.constUses[id]!=v)&&
                !checkStock(v.Pkg()){problem="local body references non-stock package constant"}
        case *types.Nil:
            if v!=types.Universe.Lookup("nil"){problem="local body references noncanonical nil object"}
        case *types.TypeName:
            basic,ok:=types.Unalias(v.Type()).(*types.Basic)
            if !ok||basic.Kind()==types.UnsafePointer||v.Pkg()!=nil||v.Parent()!=types.Universe{problem="local body has unproved local or opaque type name"}
        case *types.PkgName:
            if !checkStock(v.Imported()){problem="local body imports non-stock source owner"}
        default:problem="local body has unproved lexical object"
        }
        return problem==""
    })
    if problem!=""{return fail(problem)}
    // Retain original checker identities and exact captured source bytes
    // only. This is a new disposable table, with no ordinary entry,
    // generated globals, source dispositions, provider or Startup roots.
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different local checker target width")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    if len(info.InitOrder)>4096{return fail("focused local checked initializer metadata exceeds bound")}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
        InitOrder:append([]*types.Initializer(nil),info.InitOrder...)}
    for name:=range std{p.StockPaths[name]=true}
    file,ok:=idx.files[root.file]
    if !ok||root.file==nil||file.raw.logical!=root.raw.logical||file.sha!=root.fileSHA||
        len(file.raw.raw)>8<<20||!bytes.Equal(file.raw.raw,root.raw.raw){
        return fail("different actual focused local checked source file")
    }
    p.fileIDs[root.file]=1
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:file.raw.logical,
        Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:root.file})
    p.Packages[1].Files=[]IRFileID{1}
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
    graph,err:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
    if err!=nil{return fail("focused local checked instance graph: "+err.Error())}
    if graph==nil||graph.expanded!=len(graph.instances)||len(graph.initOwners)!=0||len(graph.closures)!=0{
        return fail("different actual non-startup focused local instance graph")
    }
    for _,inst:=range graph.Instances(){
        if inst==nil||inst.InitOwner||inst.Manual!=nil{return fail("focused local graph acquired another source authority")}
        if !inst.External{if inst.Origin!=root.origin||inst.Decl!=root.decl{return fail("focused local graph acquired another body")}
        }else if (endianAppend!=nil&&inst.Origin==endianAppend.method)||(endianRead!=nil&&inst.Origin==endianRead.method)||(scalarStock!=nil&&scalarStock.methods[inst.Origin]){
            if !checkStock(inst.Origin.Pkg())||len(inst.Args)!=0||!types.Identical(inst.Signature,inst.Origin.Type()){
                return fail("different exact focused canonical endian graph instance")
            }
        }else if inst.Origin==nil||!checkStock(inst.Origin.Pkg())||inst.Origin.Pkg().Scope().Lookup(inst.Origin.Name())!=inst.Origin{
            return fail("focused local graph acquired an unproved opaque call")
        }
    }
    bindings,err:=newTypedIRInstanceBindings(p,graph);if err!=nil{return fail(err.Error())}
    if err=bindings.AddConcreteBodies();err!=nil{return fail(err.Error())}
    if len(p.Functions)!=1||p.Functions[0].Decl!=root.decl||p.Functions[0].Body!=root.decl.Body||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0{
        return fail("different actual one-body non-startup diagnostic shell")
    }
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:bindings,focusedExtent:scope}
    var result typedIRBodyDiagnosticResult
    if methodOwner!=nil{result,err=scratch.probeFocusedMethod(scope)}else{result,err=scratch.probe(root.origin)}
    if err!=nil{return fail(err.Error())}
    if result.failure!=nil{return fail(result.stage+": "+result.failure.Error())}
    frame:=result.function
    if result.stage!="local_ir_checked"||result.bindings!=bindings||len(result.frames)!=1||frame!=p.Functions[0]||
        result.frames[0]!=frame||frame.Decl!=root.decl||frame.Body!=root.decl.Body||(frame.Receiver!=0)!=(methodOwner!=nil)||frame.InitOwner||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0{return fail("different actual locally verified root body")}
    if e:=typedIRFocusedLocalExtent(frame);e!=nil{return fail(e.Error())}
    if endianAppend!=nil{
        proof,e:=endianAppend.checkedIR(p,bindings,frame,budget)
        if e!=nil{return fail(e.Error())}
        out.EndianAppend=proof
    }
    if scalarStock!=nil{
        scalarPhysical,err=scalarStock.checkedIR(p,bindings,frame,budget)
        if err!=nil{return fail(err.Error())}
        out.ScalarStock=scalarPhysical.receipt
    }
    if endianRead!=nil{
        proof,e:=endianRead.checkedIR(p,bindings,frame,budget)
        if e!=nil{return fail(e.Error())}
        out.EndianRead=proof
    }
    spanRow:=func(span IRSpan)(typedIRArchiveLocalIRSpan,error){
        if span.File==0{return typedIRArchiveLocalIRSpan{},nil}
        if span.File!=p.fileIDs[root.file]||span.Start<root.row.Start||span.End<span.Start||span.End>root.row.End{
            return typedIRArchiveLocalIRSpan{},fmt.Errorf("different verified local IR source span")
        }
        return typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},nil
    }
    typeName:=func(id IRTypeID)(string,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return "",fmt.Errorf("different actual local IR type")}
        t:=p.Types[id]
        if t.Go!=nil{return budget.typeText(t.Go)}
        // The verified slice range has a real synthetic IR state, not
        // a Go value type. Its three checked component identities may
        // be rendered as diagnostic metadata only in this method scope.
        if methodOwner==nil||t.Kind!=IRTypeRangeState{return "",fmt.Errorf("different actual local synthetic IR type")}
        components:=[]IRTypeID{t.RangeSource,t.RangeKey,t.RangeValue}
        for _,component:=range components{
            if component==0||int(component)>=len(p.Types)||p.Types[component].ID!=component||p.Types[component].Go==nil{
                return "",fmt.Errorf("different actual method range state component")
            }
        }
        slice,ok:=p.Types[t.RangeSource].Go.Underlying().(*types.Slice)
        if !ok||!types.Identical(p.Types[t.RangeKey].Go,types.Typ[types.Int])||
            !types.Identical(p.Types[t.RangeValue].Go,slice.Elem()){return "",fmt.Errorf("different actual verified method slice range state")}
        names:=[]string{}
        for _,component:=range components{
            name,err:=budget.typeText(p.Types[component].Go);if err!=nil{return "",err}
            names=append(names,name)
        }
        return "range_state<"+names[0]+","+names[1]+","+names[2]+">",nil
    }
    if methodOwner!=nil{
        inst:=graph.Instance(frame.Instance)
        if !typedIRDiagnosticConcreteReceiver(p,frame,inst){return fail("different verified focused method receiver slot")}
        display,e:=budget.typeText(sig.Recv().Type());if e!=nil{return fail(e.Error())}
        named:=root.decl.Recv.List[0].Names[0]
        if info.Defs[named]!=sig.Recv()||named.Name!=sig.Recv().Name()||named.Pos()!=sig.Recv().Pos(){return fail("different verified focused receiver source identity")}
        span,e:=spanRow(p.SpanNode(named));if e!=nil||!span.Known{return fail("different verified focused receiver source span")}
        if e=budget.spendReceipt(0,display,named.Name);e!=nil{return fail(e.Error())}
        out.Receiver=&typedIRArchiveLocalIRFormal{Index:-1,Symbol:frame.Receiver,Name:named.Name,Type:display,Span:span}
    }
    producers:=map[IRValueID]IRInstr{}
    if methodOwner!=nil{
        count:=0
        for _,block:=range frame.Blocks[1:]{for _,op:=range block.Instrs{
            count++;if count>8192{return fail("focused local method instruction extent exceeds bound")}
            for _,id:=range op.Results{
                if _,exists:=producers[id];exists{return fail("different actual local method value producer")}
                producers[id]=op
            }
        }}
    }
    mutationStores:=map[typedIRArchiveMutationSite]IRPlaceID{}
    if mutation!=nil{
        proof,e:=typedIRArchiveVerifyMethodResetMutation(p,frame,mutation,budget)
        if e!=nil{return fail(e.Error())}
        if proof==nil||len(proof.Writes)!=len(mutation.writes){return fail("missing exact verified receiver mutation receipt")}
        for _,write:=range proof.Writes{
            site:=typedIRArchiveMutationSite{write.StoreBlock,write.StoreIndex}
            if mutationStores[site]!=0||write.DestinationPlace==0{return fail("different exact receiver mutation destination inventory")}
            mutationStores[site]=write.DestinationPlace
        }
        out.MethodMutation=proof
    }
    if formalMutation!=nil{
        proof,e:=typedIRArchiveVerifyFormalReceiverMutation(p,frame,formalMutation,budget)
        if e!=nil{return fail(e.Error())}
        if proof==nil||len(proof.Writes)!=len(formalMutation.writes){return fail("missing exact verified formal receiver mutation receipt")}
        for _,write:=range proof.Writes{
            site:=typedIRArchiveMutationSite{write.StoreBlock,write.StoreIndex}
            if mutationStores[site]!=0||write.DestinationPlace==0{return fail("different exact formal receiver mutation destination inventory")}
            mutationStores[site]=write.DestinationPlace
        }
        out.FormalReceiverMutation=proof
    }
    fieldSeen:=map[[2]int]bool{}
    indexOnlyRangePlaces:=map[IRPlaceID]bool{}
    receiverIndexPlaces:=map[IRPlaceID]bool{}
    returnedDescriptorPlaces:=map[IRPlaceID]bool{}
    // The original checked formal and the actual fresh symbol/slot
    // are one identity. A later independent consumer can join loads
    // to this row rather than inferring a formal from an SSA type.
    if len(frame.Params)!=sig.Params().Len(){return fail("different actual local IR formal roster")}
    for j,id:=range frame.Params{
        param:=sig.Params().At(j)
        if id==0||int(id)>=len(p.Symbols)||param==nil||p.Symbols[id].Object!=param||
            p.Symbols[id].Kind!=IRSymbolVar||p.Symbols[id].Global||p.Symbols[id].Name!=param.Name(){
            return fail("different actual checked local IR formal symbol")
        }
        actualType:=p.Symbols[id].Type
        if actualType==0||int(actualType)>=len(p.Types)||p.Types[actualType].Go==nil||!types.Identical(p.Types[actualType].Go,param.Type()){
            return fail("different actual checked local IR formal type")
        }
        display,e:=typeName(actualType);if e!=nil{return fail(e.Error())}
        var span typedIRArchiveLocalIRSpan
        if param.Name()!=""{
            var named *ast.Ident
            if root.decl.Type==nil||root.decl.Type.Params==nil{return fail("missing actual checked formal source list")}
            for _,field:=range root.decl.Type.Params.List{
                for _,name:=range field.Names{
                    if info.Defs[name]==param{
                        if named!=nil||name.Name!=param.Name()||name.Pos()!=param.Pos(){return fail("different actual checked formal source identity")}
                        named=name
                    }
                }
            }
            if named==nil{return fail("missing actual checked named formal source")}
            span,e=spanRow(p.SpanNode(named));if e!=nil||!span.Known{return fail("different actual checked formal source span")}
        }
        if e=budget.spendReceipt(0,param.Name(),display);e!=nil{return fail(e.Error())}
        out.FormalRows=append(out.FormalRows,typedIRArchiveLocalIRFormal{Index:j,Symbol:id,Name:param.Name(),Type:display,Span:span})
    }
    for _,value:=range frame.Values[1:]{
        display,e:=typeName(value.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(value.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,display);e!=nil{return fail(e.Error())}
        out.ValueRows=append(out.ValueRows,typedIRArchiveLocalIRValue{ID:value.ID,Type:display,Span:span})
    }
    for _,place:=range frame.Places[1:]{
        name:=""
        if place.Kind==IRPlaceSymbol{
            if place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return fail("focused local IR acquired global storage")}
            symbol:=p.Symbols[place.Symbol]
            if symbol.Global{
                // The only exception is the actual already authenticated
                // canonical stateless stock value load's exact physical
                // place. It remains external and is never a local slot,
                // source initializer or ordinary provider authorization.
                allowed:=endianAppend!=nil&&out.EndianAppend!=nil&&place.ID==out.EndianAppend.StockReceiverPlace&&
                    symbol.External&&symbol.Object==endianAppend.endian&&place.Type==symbol.Type&&place.Span==p.SpanNode(endianAppend.endianValue)
                if endianRead!=nil&&out.EndianRead!=nil{
                    if place.ID==out.EndianRead.StockReceiver.Place&&symbol.External&&symbol.Object==endianRead.endian&&
                        place.Type==symbol.Type&&place.Span==p.SpanNode(endianRead.endianValue){allowed=true}
                    for _,cut:=range out.EndianRead.CallerErrorLoads{
                        if place.ID==cut.Place&&!symbol.External&&symbol.Object==endianRead.cut&&
                            symbol.ID==out.EndianRead.CallerErrorSymbol&&place.Type==symbol.Type{allowed=true}
                    }
                }
                if scalarPhysical!=nil&&scalarPhysical.globals[place.ID]{allowed=true}
                if !allowed{return fail("focused local IR acquired global storage")}
            }
            name=symbol.Name
        }
        display,e:=typeName(place.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(place.Span);if e!=nil{return fail(e.Error())}
        var arrayLength *int64
        if p.Types[place.Type].Go==nil{return fail("different actual synthetic local place type")}
        if a,ok:=types.Unalias(p.Types[place.Type].Go).Underlying().(*types.Array);ok{length:=a.Len();arrayLength=&length}
        kind:=typedIRArchiveLocalPlaceName(place.Kind)
        if methodOwner!=nil&&place.Kind==IRPlaceField{
            key:=[2]int{place.Span.Start,place.Span.End}
            expected,ok:=fieldSites[key]
            if !ok||fieldSeen[key]||place.Span.File!=p.fileIDs[root.file]||len(place.Field)!=1||place.Field[0]!=expected.index||
                place.Parent==0||int(place.Parent)>=len(frame.Places)||place.Base!=0||!types.Identical(p.Types[place.Type].Go,expected.object.Type()){
                return fail("different verified direct receiver field place")
            }
            parent:=frame.Places[place.Parent]
            load,ok:=producers[parent.Base]
            if parent.Parent!=0||parent.Type==0||int(parent.Type)>=len(p.Types)||!ok||load.Op!=IRLoad||len(load.Places)!=1||
                load.Places[0]==0||int(load.Places[0])>=len(frame.Places){
                return fail("different verified receiver field base")
            }
            base:=frame.Places[load.Places[0]]
            if expected.indexed==nil{
                if parent.Kind!=IRPlaceDeref||!types.Identical(p.Types[parent.Type].Go,methodOwner)||
                    base.Kind!=IRPlaceSymbol||base.Symbol!=frame.Receiver{return fail("receiver field load lacks actual receiver symbol")}
            }else{
                x:=expected.indexed
                sourceField,known:=fieldSites[x.rootField]
                if !known||sourceField.indexed!=nil||parent.Kind!=IRPlaceIndex||parent.Index==0||receiverIndexPlaces[parent.ID]||
                    !types.Identical(p.Types[parent.Type].Go,x.element)||parent.Span.File!=p.fileIDs[root.file]||
                    ([2]int{parent.Span.Start,parent.Span.End})!=x.indexPlace||
                    base.Kind!=IRPlaceField||base.Span.File!=p.fileIDs[root.file]||([2]int{base.Span.Start,base.Span.End})!=x.rootField{
                    return fail("different verified indexed receiver field root")
                }
                indexLoad,known:=producers[parent.Index]
                if !known||indexLoad.Op!=IRLoad||len(indexLoad.Places)!=1||indexLoad.Places[0]==0||int(indexLoad.Places[0])>=len(frame.Places)||
                    indexLoad.Span.File!=p.fileIDs[root.file]||([2]int{indexLoad.Span.Start,indexLoad.Span.End})!=x.indexValue{
                    return fail("different verified receiver field index source")
                }
                slot:=frame.Places[indexLoad.Places[0]]
                if slot.Kind!=IRPlaceSymbol||slot.Symbol==0||int(slot.Symbol)>=len(p.Symbols)||p.Symbols[slot.Symbol].Object!=x.indexObject||
                    p.Symbols[slot.Symbol].Global||p.Symbols[slot.Symbol].External{
                    return fail("different verified receiver field index slot")
                }
                receiverIndexPlaces[parent.ID]=true
                if x.returnDescriptor{returnedDescriptorPlaces[place.ID]=true}
            }
            fieldSeen[key]=true
            if expected.indexOnlyRange{indexOnlyRangePlaces[place.ID]=true}
        }
        if e=budget.spendReceipt(len(place.Field),display,name,kind);e!=nil{return fail(e.Error())}
        out.PlaceRows=append(out.PlaceRows,typedIRArchiveLocalIRPlace{ID:place.ID,Kind:kind,Type:display,ArrayLength:arrayLength,
            Symbol:place.Symbol,Name:name,Parent:place.Parent,Base:place.Base,Index:place.Index,Field:append([]int(nil),place.Field...),Span:span})
    }
    if methodOwner!=nil&&len(fieldSeen)!=len(fieldSites){return fail("incomplete verified receiver field place census")}
    // Slice index-only and blank-value ranges lower to a counted
    // length loop, not a value-producing slice iteration. The actual
    // sampled receiver descriptor must feed that one IRLen only.
    if len(indexOnlyRangePlaces)!=0{
        descriptorValues:=map[IRValueID]bool{}
        readPlaces:=map[IRPlaceID]bool{}
        for id,op:=range producers{
            if len(op.Places)==1&&indexOnlyRangePlaces[op.Places[0]]{
                place:=op.Places[0]
                if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=id||readPlaces[place]{return fail("different verified index-only receiver range descriptor load")}
                readPlaces[place]=true;descriptorValues[id]=true
            }
        }
        if len(readPlaces)!=len(indexOnlyRangePlaces){return fail("incomplete verified index-only receiver range descriptor census")}
        lengthUses:=map[IRValueID]bool{}
        for _,place:=range frame.Places[1:]{
            if descriptorValues[place.Base]||descriptorValues[place.Index]{return fail("index-only receiver range acquired descriptor place alias")}
        }
        for _,block:=range frame.Blocks[1:]{
            for _,op:=range block.Instrs{
                if descriptorValues[op.Callee]||len(op.SelectCases)!=0{return fail("index-only receiver range acquired descriptor callable use")}
                for _,id:=range op.Inputs{
                    if !descriptorValues[id]{continue}
                    if op.Op!=IRLen||len(op.Inputs)!=1||len(op.Results)!=1||lengthUses[id]{return fail("index-only receiver range acquired non-length descriptor use")}
                    lengthUses[id]=true
                }
            }
            for _,id:=range block.Term.Inputs{if descriptorValues[id]{return fail("index-only receiver range exposed descriptor result")}}
        }
        if len(lengthUses)!=len(descriptorValues){return fail("incomplete verified index-only receiver range length use")}
    }
    // Explicitly admitted nested slice returns preserve one actual
    // loaded descriptor. They are neither deep copies nor permission
    // to place, store, call or otherwise transfer that descriptor.
    if len(returnedDescriptorPlaces)!=0{
        descriptorValues:=map[IRValueID]bool{}
        descriptorFields:=map[IRValueID]IRPlaceID{}
        readPlaces:=map[IRPlaceID]bool{}
        for id,op:=range producers{
            if len(op.Places)==1&&returnedDescriptorPlaces[op.Places[0]]{
                place:=op.Places[0]
                if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=id||readPlaces[place]{return fail("different verified returned receiver descriptor load")}
                descriptorValues[id]=true;readPlaces[place]=true;descriptorFields[id]=place
            }
        }
        if len(readPlaces)!=len(returnedDescriptorPlaces){return fail("incomplete verified returned receiver descriptor loads")}
        for _,place:=range frame.Places[1:]{if descriptorValues[place.Base]||descriptorValues[place.Index]{return fail("returned receiver descriptor acquired projected use")}}
        returns:=map[IRValueID]bool{}
        for _,block:=range frame.Blocks[1:]{
            for _,op:=range block.Instrs{
                if descriptorValues[op.Callee]||len(op.SelectCases)!=0{return fail("returned receiver descriptor acquired callable use")}
                for _,id:=range op.Inputs{if descriptorValues[id]{return fail("returned receiver descriptor acquired non-return use")}}
            }
            for _,id:=range block.Term.Inputs{
                if !descriptorValues[id]{continue}
                if block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1||returns[id]{return fail("different exact returned receiver descriptor")}
                returns[id]=true
                field:=frame.Places[descriptorFields[id]]
                index:=frame.Places[field.Parent]
                baseLoad:=producers[index.Base]
                if len(baseLoad.Places)!=1{return fail("different verified returned receiver descriptor source")}
                span,e:=spanRow(field.Span);if e!=nil||!span.Known{return fail("different verified returned receiver descriptor source span")}
                if e=budget.spendReceipt(4);e!=nil{return fail(e.Error())}
                out.ReturnedReceiverDescriptors=append(out.ReturnedReceiverDescriptors,typedIRArchiveLocalIRReturnedReceiverDescriptor{
                    Field:field.ID,Index:index.ID,RootField:baseLoad.Places[0],Descriptor:id,ReturnBlock:block.ID,Source:span})
            }
        }
        if len(returns)!=len(descriptorValues){return fail("incomplete verified returned receiver descriptor dataflow")}
    }
    typeNames:=func(ids []IRValueID)([]string,error){
        names:=[]string{}
        for _,id:=range ids{
            if id==0||int(id)>=len(frame.Values){return nil,fmt.Errorf("different actual local IR call operand")}
            t:=frame.Values[id].Type
            if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil{return nil,fmt.Errorf("different actual local IR operand type")}
            name,e:=budget.typeText(p.Types[t].Go);if e!=nil{return nil,e};names=append(names,name)
        }
        return names,nil
    }
    seenCalls:=map[[2]int]bool{}
    for _,block:=range frame.Blocks[1:]{
        for index,op:=range block.Instrs{
            out.Instructions++
            if out.Instructions>8192{return fail("focused local typed IR instruction extent exceeds bound")}
            kind:=typedIRArchiveLocalOpName(op.Op)
            if endianAppend!=nil||endianRead!=nil||scalarStock!=nil{
                switch op.Op{case IRAppend:kind="append";case IRMethodRef:kind="method_ref"}
            }
            out.Operations[kind]++
            display,name:="",""
            var e error
            if op.Type!=0{display,e=typeName(op.Type);if e!=nil{return fail(e.Error())}}
            if op.Symbol!=0{
                if int(op.Symbol)>=len(p.Symbols){return fail("different local IR operation symbol")}
                name=p.Symbols[op.Symbol].Name
            }
            span,e:=spanRow(op.Span);if e!=nil{return fail(e.Error())}
            tokenText:=""
            scalarConstant:=""
            var reportInstance IRInstanceID
            var reportField []int
            var reportCallee IRValueID
            reportSpread:=false
            if endianAppend!=nil||endianRead!=nil||scalarStock!=nil{reportCallee=op.Callee;reportSpread=op.Spread}
            if methodOwner!=nil||endianAppend!=nil||endianRead!=nil||scalarStock!=nil||primitiveRead!=nil{
                if op.Token!=token.ILLEGAL{tokenText=op.Token.String()}
                if op.Op==IRConst&&op.Constant!=nil{
                    switch op.Constant.Kind(){
                    case constant.Int:
                        if v,ok:=constant.Int64Val(op.Constant);ok{scalarConstant=strconv.FormatInt(v,10)
                        }else if v,ok:=constant.Uint64Val(op.Constant);ok{scalarConstant=strconv.FormatUint(v,10)}
                    case constant.Bool: scalarConstant=strconv.FormatBool(constant.BoolVal(op.Constant))
                    }
                }
                reportInstance=op.Instance;reportField=append([]int(nil),op.FieldPath...)
            }
            if methodOwner!=nil&&(op.Op==IRStore||op.Op==IRAddress){
                for _,id:=range op.Places{
                    if id==0||int(id)>=len(frame.Places){return fail("different verified method store/address place")}
                    place:=frame.Places[id]
                    if place.Kind==IRPlaceField||place.Kind==IRPlaceDeref||receiverIndexPlaces[place.ID]||place.Symbol==frame.Receiver{
                        if op.Op==IRStore&&len(op.Places)==1&&place.Kind==IRPlaceField&&mutationStores[typedIRArchiveMutationSite{block.ID,index}]==id{
                            continue // actual source and complete physical mutation proof above
                        }
                        return fail("focused method acquired receiver mutation or address")
                    }
                }
            }
            if scalarConstant!=""{if e=budget.spendReceipt(0,scalarConstant);e!=nil{return fail(e.Error())}}
            if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places)+len(reportField),kind,display,name,tokenText);e!=nil{return fail(e.Error())}
            out.InstructionRows=append(out.InstructionRows,typedIRArchiveLocalIRInstruction{Block:block.ID,Index:index,Op:kind,Type:display,
                Symbol:op.Symbol,Name:name,Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),
                Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,Token:tokenText,ScalarConstant:scalarConstant,Instance:reportInstance,
                Callee:reportCallee,Spread:reportSpread,FieldPath:reportField,Span:span})
            if op.Op!=IRCall{continue}
            if endianAppend!=nil{
                key:=[2]int{op.Span.Start,op.Span.End}
                if key!=endianAppend.site||out.EndianAppend==nil||op.Callee!=out.EndianAppend.StockCallableValue||
                    op.Span.File!=p.fileIDs[root.file]||len(out.Calls)!=0{return fail("different exact verified canonical endian call receipt")}
                signature,e:=budget.typeText(endianAppend.bound);if e!=nil{return fail(e.Error())}
                inputs,e:=typeNames(op.Inputs);if e!=nil{return fail(e.Error())}
                results,e:=typeNames(op.Results);if e!=nil{return fail(e.Error())}
                fs:=focusSites[key].Site
                fields:=[]string{signature,fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256,fs.Receiver}
                fields=append(fields,inputs...);fields=append(fields,results...)
                if e=budget.spendReceipt(len(fs.Selection),fields...);e!=nil{return fail(e.Error())}
                out.Calls=append(out.Calls,typedIRArchiveDiagnosticLocalBodyCall{Site:fs,Signature:signature,Inputs:inputs,Results:results,
                    Instance:out.EndianAppend.StockInstance,TypeArgs:[]string{}})
                continue
            }
            if scalarPhysical!=nil{
                key:=[2]int{op.Span.Start,op.Span.End}
                row,ok:=scalarPhysical.calls[key]
                source:=scalarStock.sites[key]
                if !ok||source.call==nil||row.Block!=block.ID||row.Instruction!=index||seenCalls[key]{return fail("different verified scalar stock call receipt")}
                signature,e:=budget.typeText(source.signature);if e!=nil{return fail(e.Error())}
                inputs,e:=typeNames(op.Inputs);if e!=nil{return fail(e.Error())}
                results,e:=typeNames(op.Results);if e!=nil{return fail(e.Error())}
                fs:=focusSites[key].Site
                fields:=[]string{signature,fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256,fs.Receiver}
                fields=append(fields,inputs...);fields=append(fields,results...)
                if e=budget.spendReceipt(len(fs.Selection),fields...);e!=nil{return fail(e.Error())}
                out.Calls=append(out.Calls,typedIRArchiveDiagnosticLocalBodyCall{Site:fs,Signature:signature,Inputs:inputs,Results:results,Instance:row.Instance,TypeArgs:[]string{}})
                if source.methodSelector==nil{seenCalls[key]=true}
                continue
            }
            if endianRead!=nil{
                key:=[2]int{op.Span.Start,op.Span.End}
                if key!=endianRead.site||out.EndianRead==nil||op.Callee!=out.EndianRead.StockCallable.Value||
                    op.Span.File!=p.fileIDs[root.file]||len(out.Calls)!=0{return fail("different exact verified canonical endian call receipt")}
                signature,e:=budget.typeText(endianRead.bound);if e!=nil{return fail(e.Error())}
                inputs,e:=typeNames(op.Inputs);if e!=nil{return fail(e.Error())}
                results,e:=typeNames(op.Results);if e!=nil{return fail(e.Error())}
                fs:=focusSites[key].Site
                fields:=[]string{signature,fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256,fs.Receiver}
                fields=append(fields,inputs...);fields=append(fields,results...)
                if e=budget.spendReceipt(len(fs.Selection),fields...);e!=nil{return fail(e.Error())}
                out.Calls=append(out.Calls,typedIRArchiveDiagnosticLocalBodyCall{Site:fs,Signature:signature,Inputs:inputs,Results:results,
                    Instance:out.EndianRead.StockInstance,TypeArgs:[]string{}})
                continue
            }
            if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone{return fail("focused local IR acquired indirect call")}
            if _,ok:=p.Symbols[op.Symbol].Object.(*types.Builtin);ok{continue}
            fn,ok:=p.Symbols[op.Symbol].Object.(*types.Func)
            key:=[2]int{op.Span.Start,op.Span.End}
            source,exists:=stockCalls[key]
            if !ok||!exists||fn!=source.origin||seenCalls[key]||op.Span.File!=p.fileIDs[root.file]||
                op.Type==0||int(op.Type)>=len(p.Types)||p.Types[op.Type].Go==nil{return fail("different exact checked stock call in verified local IR")}
            decl,callable:=typedIRStockFunctionSignatures(fn,p.Types[op.Type].Go)
            if decl==nil||callable==nil||!types.Identical(callable,source.signature){return fail("different verified local stock callable signature")}
            var actualInstance IRInstanceID
            if methodOwner!=nil{
                if e=checkTypedIRStockExternalInstance(p,bindings,op);e!=nil{return fail(e.Error())}
                instance:=graph.Instance(op.Instance)
                if instance==nil||!typedIRSameArgs(instance.Args,source.args)||!types.Identical(instance.Signature,source.signature){return fail("different verified local opaque instance")}
                actualInstance=op.Instance
            }else if !types.Identical(decl,callable){return fail("different verified local stock callable signature")}
            argNames:=[]string{}
            for _,arg:=range source.args{display,e:=budget.typeText(arg);if e!=nil{return fail(e.Error())};argNames=append(argNames,display)}
            seenCalls[key]=true
            signature,e:=budget.typeText(callable);if e!=nil{return fail(e.Error())}
            inputs,e:=typeNames(op.Inputs);if e!=nil{return fail(e.Error())}
            results,e:=typeNames(op.Results);if e!=nil{return fail(e.Error())}
            fs:=focusSites[key].Site
            fields:=[]string{signature,fs.Owner,fs.Kind,fs.Invocation,fs.Target,fs.Package,fs.Name,fs.GoFile,fs.GoSHA256,fs.SHA256}
            fields=append(fields,inputs...);fields=append(fields,results...);fields=append(fields,argNames...)
            if e=budget.spendReceipt(0,fields...);e!=nil{return fail(e.Error())}
            out.Calls=append(out.Calls,typedIRArchiveDiagnosticLocalBodyCall{Site:fs,Signature:signature,Inputs:inputs,Results:results,Instance:actualInstance,TypeArgs:argNames})
        }
        if (methodOwner!=nil||endianAppend!=nil||endianRead!=nil||scalarStock!=nil)&&block.Term.Kind==IRJump{
            span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
            if len(block.Term.Inputs)!=0||len(block.Term.Targets)!=1{return fail("different verified local method jump")}
            if e=budget.spendReceipt(1);e!=nil{return fail(e.Error())}
            out.Jumps=append(out.Jumps,typedIRArchiveLocalIRJump{Block:block.ID,Target:block.Term.Targets[0],Span:span})
        }
        if (methodOwner!=nil||endianAppend!=nil||endianRead!=nil||scalarStock!=nil)&&block.Term.Kind==IRBranch{
            span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(len(block.Term.Inputs)+len(block.Term.Targets));e!=nil{return fail(e.Error())}
            out.Branches=append(out.Branches,typedIRArchiveLocalIRBranch{Block:block.ID,Inputs:append([]IRValueID(nil),block.Term.Inputs...),Targets:append([]IRBlockID(nil),block.Term.Targets...),Span:span})
        }
        if block.Term.Kind==IRReturn{
            span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(len(block.Term.Inputs));e!=nil{return fail(e.Error())}
            out.Returns=append(out.Returns,typedIRArchiveLocalIRReturn{Block:block.ID,Inputs:append([]IRValueID{},block.Term.Inputs...),
                UseResultSlots:block.Term.UseResultSlots,Span:span})
        }
    }
    if len(seenCalls)!=len(stockCalls)||((endianAppend!=nil||endianRead!=nil)&&len(out.Calls)!=1){return fail("incomplete verified local IR stock call inventory")}
    out.Blocks=len(frame.Blocks)-1;out.Values=len(frame.Values)-1;out.Places=len(frame.Places)-1
    if childSelection!=nil{
        custody,e:=typedIRArchiveClosureCaptureSymbols(p,frame);if e!=nil{return fail(e.Error())}
        out.closureSymbolCustody=custody
    }
    out.Status="local_ir_checked"
    if fragment{
        if len(appendProfile)>1||len(appendProfile)==1&&appendProfile[0]!=""&&(appendProfile[0]!=heapMode||endianAppend==nil){
            out.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:"explicit fragment append profile requires exact private endian append proof"}
        }else if mutation!=nil{
            out.Fragment=typedIRObserveFocusedLocalMutationMethodFragment(l,entries,p,bindings,frame,root,scope,focus,out,budget)
        }else if formalMutation!=nil{
            out.Fragment=typedIRObserveFocusedLocalFormalMutationMethodFragment(l,entries,p,bindings,frame,root,scope,focus,out,budget)
        }else if scalarStock!=nil{
            out.Fragment=typedIRObserveFocusedLocalScalarStockFragment(l,p,bindings,frame,scalarStock,scalarPhysical,fragmentProfile,focus,checkStock,budget)
        }else if endianRead!=nil{
            out.Fragment=typedIRObserveFocusedLocalEndianReadFragment(l,p,bindings,frame,endianRead,out.EndianRead,fragmentProfile,idx,focus,checkStock,budget)
        }else if endianAppend!=nil{
            if len(appendProfile)!=1||appendProfile[0]!=heapMode{out.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:"focused endian append is verified local IR only"}}else{
                out.Fragment=typedIRObserveFocusedLocalEndianAppendFragment(p,bindings,frame,endianAppend,out.EndianAppend,fragmentProfile,appendProfile[0],idx.main,budget)
            }
        }else if methodOwner!=nil{
            if len(out.Calls)==0{
                if getter:=typedIRFocusedScalarGetterSource(root,focus);getter!=nil{
                    out.Fragment=typedIRObserveFocusedScalarGetterFragment(l,entries,p,bindings,frame,root,scope,out,focus,budget,getter)
                }else{
                    out.Fragment=typedIRObserveFocusedLocalMethodFragment(l,entries,p,bindings,frame,root,scope,out,budget)
                }
            }else{
                out.Fragment=typedIRObserveFocusedLocalSearchMethodFragment(l,entries,p,bindings,frame,root,scope,out,fragmentProfile,budget)
            }
        }else if primitiveRead!=nil{
            out.Fragment=typedIRObserveFocusedLocalPrimitiveReadFragment(p,bindings,frame,root,focus,out,budget)
        }else{
            out.Fragment=typedIRObserveFocusedLocalFragment(p,bindings,frame,root,fragmentProfile,budget)
        }
    }
    return out
}

func typedIRArchiveLocalPlaceName(kind IRPlaceKind)string{
    switch kind{
    case IRPlaceSymbol:return "symbol"
    case IRPlaceBlank:return "blank"
    case IRPlaceIndex:return "index"
    case IRPlaceField:return "field"
    case IRPlaceDeref:return "deref"
    default:return "place_"+strconv.Itoa(int(kind))
    }
}
func typedIRArchiveLocalOpName(op IROp)string{
    switch op{
    case IRConst:return "const"
    case IRDeclare:return "declare"
    case IRZero:return "zero"
    case IRLoad:return "load"
    case IRStore:return "store"
    case IRConvert:return "convert"
    case IRCall:return "call"
    case IRSliceView:return "slice_view"
    case IRLen:return "len"
    case IRCap:return "cap"
    case IRUnary:return "unary"
    case IRBinary:return "binary"
    case IRIsNil:return "is_nil"
    case IRMapLookup:return "map_lookup"
    case IRRangeInit:return "range_init"
    case IRRangeNext:return "range_next"
    default:return "op_"+strconv.Itoa(int(op))
    }
}
