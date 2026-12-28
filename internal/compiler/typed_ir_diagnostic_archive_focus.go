package compiler

// This optional diagnostic census visits only explicitly focused direct
// checked source declarations. It is not a startup, dynamic reachability,
// unsafe omission, provider, IR or emitting-source proof.

import (
    "fmt"
    "go/ast"
    "go/types"
    "slices"
    "sort"
    "strings"
)

const (
    typedIRArchiveFocusMaxID = 512
    typedIRArchiveFocusMaxOwners = 32
    typedIRArchiveFocusMaxFiles = 512
    typedIRArchiveFocusMaxIndexRows = 4096
    typedIRArchiveFocusMaxIndexDecls = 8192
    typedIRArchiveFocusMaxBodies = 128
    typedIRArchiveFocusMaxNodes = 100000
    typedIRArchiveFocusMaxSites = 2048
)

type typedIRArchiveDiagnosticFocusedCall struct {
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    Boundary string `json:"boundary,omitempty"`
}

type typedIRArchiveDiagnosticFocusedCalls struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Status string `json:"status"`
    Complete bool `json:"complete_direct_static_census"`
    RootCutsOnly bool `json:"root_cuts_only,omitempty"`
    CompleteRootCutCensus bool `json:"complete_root_cut_census,omitempty"`
    SelectedLiteralOffset string `json:"selected_literal_offset,omitempty"`
    CompleteSelectedLiteralCutCensus bool `json:"complete_selected_literal_cut_census,omitempty"`
    SelectedLiteral *typedIRArchiveLiteralCaptureReport `json:"selected_literal,omitempty"`
    SelectedLiteralLocalIRRequested bool `json:"selected_literal_local_ir_requested,omitempty"`
    SelectedLiteralFragmentRequested bool `json:"selected_literal_fragment_requested,omitempty"`
    SelectedLiteralLocalIR *typedIRSelectedLiteralIRReport `json:"selected_literal_local_ir,omitempty"`
    SparseIndex *typedIRArchiveSparseFocusWork `json:"sparse_selected_index,omitempty"`
    CutDeclarations []typedIRArchiveDiagnosticSourceDeclaration `json:"cut_declarations,omitempty"`
    Failure string `json:"failure,omitempty"`
    Bodies []typedIRArchiveDiagnosticSourceDeclaration `json:"bodies"`
    Sites []typedIRArchiveDiagnosticFocusedCall `json:"sites"`
    IndexedOwners int `json:"indexed_owners"`
    IndexedDeclarations int `json:"indexed_declarations"`
    VisitedNodes int `json:"visited_nodes"`
    HashBytes int `json:"hash_bytes"`
    TypeDisplayBudgetBytes int `json:"type_display_budget_bytes"`
    ReceiptBudgetBytes int `json:"receipt_budget_bytes"`
    LocalBodyRequested bool `json:"local_body_requested,omitempty"`
    RootCutFragmentRequested bool `json:"root_cut_fragment_requested,omitempty"`
    RootCutLocalIRRequested bool `json:"root_cut_local_ir_requested,omitempty"`
    RootCutLocalIR *typedIRArchiveRootCutIRReport `json:"root_cut_local_ir,omitempty"`
    LocalFragmentRequested bool `json:"local_fragment_requested,omitempty"`
    LocalBody *typedIRArchiveDiagnosticLocalBodyReport `json:"local_body,omitempty"`
}

func typedIRArchiveDiagnosticFocusOwner(id string)(string,bool){
    if len(id)==0||len(id)>typedIRArchiveFocusMaxID||strings.IndexFunc(id,func(r rune)bool{return r<=0x20||r==0x7f})>=0{return "",false}
    p:=""
    for _,prefix:=range []string{"go.func/v1:","go.method/v1:"}{
        if strings.HasPrefix(id,prefix){p=strings.TrimPrefix(id,prefix);break}
    }
    owner,decl,ok:=strings.Cut(p,"#")
    return owner,ok&&owner!=""&&decl!=""&&!strings.Contains(decl,"#")
}
func typedIRArchiveDiagnosticFocusID(id string)bool{_,ok:=typedIRArchiveDiagnosticFocusOwner(id);return ok}

type typedIRArchiveFocusDecl struct {
    owner *Package
    file *ast.File
    decl *ast.FuncDecl
    origin *types.Func
    raw typedIRArchiveDiagnosticPhysicalFile
    fileSHA string
    row typedIRArchiveDiagnosticSourceDeclaration
}

type typedIRArchiveFocusFile struct {raw typedIRArchiveDiagnosticPhysicalFile; sha string}
type typedIRArchiveFocusIndex struct {
    main string // actual selected command identity for final declaration role recheck
    files map[*ast.File]typedIRArchiveFocusFile
    byID map[string]*typedIRArchiveFocusDecl
    byOrigin map[*types.Func]*typedIRArchiveFocusDecl
}

func typedIRArchiveDiagnosticFocusCalls(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,cachedFileSHA map[*ast.File]string,main,root string,localBody,fragment bool,fragmentProfile *typedIRStockProfile,routes ...typedIRArchiveFocusRoute)(out *typedIRArchiveDiagnosticFocusedCalls){
    route:=typedIRArchiveFocusRoute{}
    if len(routes)==1{route=routes[0]}
    cutsOnly,cutIR,cutFragment:=route.RootCutsOnly||route.RootCutLocalIR,route.RootCutLocalIR,route.RootCutFragment
    makeReport:=func()*typedIRArchiveDiagnosticFocusedCalls{
        return &typedIRArchiveDiagnosticFocusedCalls{Schema:"go2rust-archive-diagnostic-focused-source-calls/v1",
            Root:root,Status:"incomplete",SelectedLiteralOffset:route.ClosureOffset,SelectedLiteralLocalIRRequested:route.ClosureLocalIR,SelectedLiteralFragmentRequested:route.ClosureFragmentProfile!="",LocalBodyRequested:localBody,LocalFragmentRequested:fragment,RootCutLocalIRRequested:cutIR,RootCutFragmentRequested:cutFragment,RootCutsOnly:cutsOnly,Bodies:[]typedIRArchiveDiagnosticSourceDeclaration{},Sites:[]typedIRArchiveDiagnosticFocusedCall{}}
    }
    out=makeReport()
    var checkedLiteral *typedIRArchiveLiteralCaptureReport
    var selectedLiteralNode *ast.FuncLit
    var sparse *typedIRArchiveSparseFocusIndex
    budget:=&typedIRArchiveFocusBudget{}
    copyBudget:=func(r *typedIRArchiveDiagnosticFocusedCalls){
        r.HashBytes=budget.hashBytes;r.TypeDisplayBudgetBytes=budget.typeBytes;r.ReceiptBudgetBytes=budget.receiptBytes
        if sparse!=nil{work:=sparse.work;r.SparseIndex=&work}
    }
    // Incomplete or structurally interrupted work has no partial graph
    // presented as a complete census; actual package/declaration census is
    // separately retained in the containing compact receipt.
    fail:=func(status,reason string)*typedIRArchiveDiagnosticFocusedCalls{
        r:=makeReport();r.Status=status;r.Failure=reason
        r.IndexedOwners=out.IndexedOwners;r.IndexedDeclarations=out.IndexedDeclarations;r.VisitedNodes=out.VisitedNodes
        // The independently verified literal source/capture receipt is not a
        // partial cut graph and survives a later bounded owner-index refusal.
        r.SelectedLiteral=checkedLiteral
        copyBudget(r)
        return r
    }
    defer func(){if recover()!=nil{out=fail("incomplete","independent focused checked-source census interrupted")}}()
    if len(routes)>1{return fail("incomplete","multiple private focus routes")}
    if route.RootCutsOnly&&route.RootCutLocalIR{return fail("incomplete","multiple root cut report modes")}
    if route.ClosureLocalIR&&route.ClosureOffset==""{return fail("incomplete","selected literal local IR requires explicit lexical source")}
    if route.ClosureFragmentProfile!=""&&(!route.ClosureLocalIR||route.ClosureFragmentProfile!=heapMode||route.closureProfile==nil){return fail("incomplete","selected literal fragment requires explicit verified heap leaf route")}
    literalOffset:=-1
    if route.ClosureOffset!=""{
        n,ok:=typedIRArchiveLiteralOffset(route.ClosureOffset)
        if !ok||!route.RootCutsOnly||cutIR||cutFragment||localBody||fragment{return fail("incomplete","selected literal requires exact cuts-only source mode")}
        literalOffset=n
    }
    if route.AppendProfile!=""&&(!localBody||!fragment){return fail("incomplete","private append profile requires local fragment")}
    if cutFragment&&!cutIR{return fail("incomplete","private root cut fragment requires actual local IR")}
    if cutsOnly&&(localBody||fragment||route.AppendProfile!=""){return fail("incomplete","root cuts-only keeps local body diagnostics disabled")}
    if l==nil||l.c==nil||l.c.fs==nil{return fail("incomplete","missing exact checked focus input")}
    rootOwner,ok:=typedIRArchiveDiagnosticFocusOwner(root);if !ok{return fail("root_unavailable","invalid exact focus declaration ID")}
    entry:=entries[rootOwner]
    if entry==nil||entry.Status!="source_typechecked"{return fail("root_unavailable","focus owner not independently source checked: "+rootOwner)}
    // Lazy index only a visited checked owner, not the complete selected graph.
    indexes:=map[string]*typedIRArchiveFocusIndex{}
    indexedDeclNodes,indexedFiles:=0,0
    indexOwner:=func(name string)(*typedIRArchiveFocusIndex,error){
        if previous:=indexes[name];previous!=nil{return previous,nil}
        item:=entries[name];p:=l.c.pkgs[name]
        if item==nil||item.Status!="source_typechecked"||p==nil||p.Type==nil||p.Type.Path()!=name||p.Info==nil||p.State!=2{
            return nil,fmt.Errorf("different actual checked focus owner: %s",name)
        }
        if len(indexes)>=typedIRArchiveFocusMaxOwners||len(p.Files)>typedIRArchiveFocusMaxFiles-indexedFiles||len(item.Declarations)>typedIRArchiveFocusMaxIndexRows-out.IndexedDeclarations{
            return nil,fmt.Errorf("focused checked source owner index budget exceeded")
        }
        out.IndexedOwners++
        indexedFiles+=len(p.Files)
        out.IndexedDeclarations+=len(item.Declarations)
        expected:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
        for _,row:=range item.Declarations{
            if row.ID==""||expected[row.ID].ID!=""{return nil,fmt.Errorf("duplicate checked focus declaration row")}
            expected[row.ID]=row
        }
        exactFiles:=map[string]typedIRArchiveDiagnosticSourceFile{}
        for _,row:=range item.Sources{
            if row.GoFile==""||exactFiles[row.GoFile].GoFile!=""{return nil,fmt.Errorf("duplicate actual checked focus file")}
            exactFiles[row.GoFile]=row
        }
        idx:=&typedIRArchiveFocusIndex{main:main,files:map[*ast.File]typedIRArchiveFocusFile{},byID:map[string]*typedIRArchiveFocusDecl{},byOrigin:map[*types.Func]*typedIRArchiveFocusDecl{}}
        for _,f:=range p.Files{
            if f==nil||len(f.Decls)>typedIRArchiveFocusMaxIndexDecls-indexedDeclNodes{return nil,fmt.Errorf("focused checked source declaration index budget exceeded")}
            indexedDeclNodes+=len(f.Decls)
            raw,found:=physical[name][f]
            tf:=l.c.fs.File(f.Pos())
            wantFile:=exactFiles[raw.logical]
            if !found||tf==nil||tf.Size()!=len(raw.raw)||wantFile.GoFile==""||wantFile.Bytes!=len(raw.raw){return nil,fmt.Errorf("different actual checked focus source file")}
            // The same opt-in base census authenticated this exact
            // parser file once before retaining its own complete row.
            fileSHA:=cachedFileSHA[f]
            if fileSHA==""||fileSHA!=wantFile.SHA256{return nil,fmt.Errorf("different actual checked focus source file digest")}
            delete(exactFiles,raw.logical)
            idx.files[f]=typedIRArchiveFocusFile{raw:raw,sha:fileSHA}
            for _,node:=range f.Decls{
                d,ok:=node.(*ast.FuncDecl);if !ok{continue}
                identity,e:=typedIRArchiveDiagnosticSourceDeclarationIdentity(l,p,f,raw,d,main,fileSHA)
                if e!=nil{return nil,e}
                row:=expected[identity.row.ID]
                observed:=identity.row
                observed.DeclarationSHA256=row.DeclarationSHA256;observed.BodySHA256=row.BodySHA256;observed.Signature=row.Signature
                fn,valid:=p.Info.Defs[d.Name].(*types.Func)
                if !valid||fn==nil||fn.Origin()!=fn||fn.Pkg()!=p.Type||
                    row.ID==""||observed!=row||idx.byID[row.ID]!=nil||idx.byOrigin[fn]!=nil{
                    return nil,fmt.Errorf("different actual checked focus declaration origin")
                }
                point:=&typedIRArchiveFocusDecl{owner:p,file:f,decl:d,origin:fn,raw:raw,fileSHA:fileSHA,row:row}
                idx.byID[row.ID]=point;idx.byOrigin[fn]=point;delete(expected,row.ID)
            }
        }
        if len(expected)!=0||len(exactFiles)!=0{return nil,fmt.Errorf("incomplete actual checked focus declaration index")}
        indexes[name]=idx
        return idx,nil
    }
    var idx *typedIRArchiveFocusIndex
    var start *typedIRArchiveFocusDecl
    var e error
    if literalOffset>=0{
        sparse=newTypedIRArchiveSparseFocusIndex(l,entries,physical,cachedFileSHA,main,out)
        start,e=sparse.root(rootOwner,root)
    }else{
        idx,e=indexOwner(rootOwner)
        if e==nil{start=idx.byID[root]}
    }
    if e!=nil{return fail("incomplete",e.Error())}
    if start==nil{return fail("root_unavailable","exact checked focus declaration not found")}
    if start.decl.Body==nil||start.row.Status!="source_checked_unprobed"||start.row.Generic{
        return fail("root_unavailable","exact checked focus declaration has no ordinary non-generic body")
    }
    queue:=[]*typedIRArchiveFocusDecl{start}
    enqueued:=map[*typedIRArchiveFocusDecl]bool{start:true}
    seenSites:=map[string]bool{}
    cutRows:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
    cutRefs:=map[string]*typedIRArchiveFocusDecl{}
    for len(queue)!=0{
        current:=queue[0];queue=queue[1:]
        if len(out.Bodies)>=typedIRArchiveFocusMaxBodies{return fail("incomplete","focused checked source body budget exceeded")}
        // Only a visited actual body pays for a complete declaration
        // signature and span recheck; unvisited sibling identities do
        // not borrow its limited focus rendering budget.
        verified,e:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,current.owner,current.file,current.raw,current.decl,main,
            current.fileSHA,budget.spendHash,budget.typeText)
        if e!=nil{return fail("incomplete",e.Error())}
        if verified!=current.row{return fail("incomplete","different complete visited checked source declaration")}
        if err:=budget.spendReceipt(0,current.row.ID,current.row.Function,current.row.Role,current.row.GoFile,current.row.GoSHA256,current.row.GoFileVersion,
            current.row.DeclarationSHA256,current.row.BodySHA256,current.row.Signature,current.row.Status);err!=nil{return fail("incomplete",err.Error())}
        out.Bodies=append(out.Bodies,current.row)
        tf:=l.c.fs.File(current.file.Pos())
        fileSHA:=current.fileSHA
        if tf==nil||tf.Size()!=len(current.raw.raw)||fileSHA!=current.row.GoSHA256{
            return fail("incomplete","different actual focused body source identity")
        }
        var stack []ast.Node
        closureDepth:=0
        var walkRoot ast.Node=current.decl.Body
        if literalOffset>=0{
            if current!=start||checkedLiteral!=nil{return fail("incomplete","multiple selected literal roots")}
            lit,receipt,e:=typedIRArchiveSelectedLiteralCapture(l,current,literalOffset,budget,&out.VisitedNodes)
            if e!=nil{return fail("incomplete",e.Error())}
            checkedLiteral=receipt;out.SelectedLiteral=receipt;selectedLiteralNode=lit
            walkRoot=lit;closureDepth=len(receipt.SelectedPath)-1
        }
        initialDepth:=closureDepth
        problem:=""
        ast.Inspect(walkRoot,func(n ast.Node)bool{
            if n==nil{
                if len(stack)==0{problem="different actual focused body ancestry";return false}
                if _,ok:=stack[len(stack)-1].(*ast.FuncLit);ok{closureDepth--}
                stack=stack[:len(stack)-1];return true
            }
            if problem!=""{return false}
            if out.VisitedNodes>=typedIRArchiveFocusMaxNodes{problem="focused checked source node budget exceeded";return false}
            out.VisitedNodes++
            var parent ast.Node
            if len(stack)!=0{parent=stack[len(stack)-1]}
            stack=append(stack,n)
            if _,ok:=n.(*ast.FuncLit);ok{closureDepth++}
            call,ok:=n.(*ast.CallExpr);if !ok{return true}
            if len(out.Sites)>=typedIRArchiveFocusMaxSites{problem="focused checked source call budget exceeded";return false}
            if call.End()<=call.Pos()||l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{
                problem="different physical focused checked source call";return false
            }
            lo,hi:=int(call.Pos())-tf.Base(),int(call.End())-tf.Base()
            if lo<0||hi<=lo||hi>len(current.raw.raw){problem="invalid focused checked source call extent";return false}
            key:=fmt.Sprintf("%s:%d:%d",current.raw.logical,lo,hi)
            if seenSites[key]{problem="duplicate physical focused source call";return false};seenSites[key]=true
            if err:=budget.spendHash(hi-lo);err!=nil{problem=err.Error();return false}
            obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(current.owner.Info,call.Fun)
            row:=typedIRArchiveDiagnosticSourceCall{Owner:current.row.ID,Kind:kind,Invocation:"call",Generic:generic,
                ClosureDepth:closureDepth,GoFile:current.raw.logical,GoSHA256:fileSHA,Start:lo,End:hi,SHA256:externalSHA(current.raw.raw[lo:hi])}
            switch x:=parent.(type){
            case *ast.GoStmt:if x.Call==call{row.Invocation="go"}
            case *ast.DeferStmt:if x.Call==call{row.Invocation="defer"}
            }
            if sel!=nil{
                if len(sel.Index())>128{problem="focused checked receiver selection exceeds bound";return false}
                receiver,err:=budget.typeText(sel.Recv());if err!=nil{problem=err.Error();return false}
                row.Receiver=receiver;row.Selection=append([]int(nil),sel.Index()...);row.Indirect=sel.Indirect()
            }
            if obj!=nil{if obj.Pkg()!=nil{row.Package=obj.Pkg().Path()};row.Name=obj.Name()}
            boundary:=""
            switch kind{
            case "direct_function","direct_method":
                fn,ok:=obj.(*types.Func)
                if !ok||fn.Origin()==nil||fn.Pkg()==nil{problem="different actual focused callable origin";return false}
                if cutsOnly&&sel!=nil{
                    // Independently relookup the exact actual checked
                    // receiver selection and callable origin before a
                    // source cut can retain its method coordinates.
                    fun:=ast.Unparen(call.Fun)
                    switch x:=fun.(type){case *ast.IndexExpr:fun=ast.Unparen(x.X);case *ast.IndexListExpr:fun=ast.Unparen(x.X)}
                    expr,ok:=fun.(*ast.SelectorExpr)
                    if !ok||current.owner.Info.Selections[expr]!=sel{problem="different actual root-cut method source";return false}
                    tv,ok:=current.owner.Info.Types[expr.X]
                    if !ok||!types.Identical(tv.Type,sel.Recv()){problem="different checked root-cut receiver type";return false}
                    actual,index,indirect:=types.LookupFieldOrMethod(sel.Recv(),tv.Addressable(),fn.Pkg(),fn.Name())
                    method,ok:=actual.(*types.Func)
                    if !ok||method.Origin()!=fn.Origin()||!slices.Equal(index,sel.Index())||indirect!=sel.Indirect(){problem="different independently looked-up root-cut receiver selection";return false}
                }
                name:=fn.Pkg().Path()
                item:=entries[name]
                if item==nil{row.Kind="opaque_callable";boundary="opaque_package"}else if item.Status!="source_typechecked"{boundary="selected_owner_unavailable"}else{
                    var target *typedIRArchiveFocusDecl
                    if sparse!=nil{
                        target,e=sparse.target(fn.Origin())
                        if e!=nil{problem=e.Error();return false}
                    }else{
                        next,e:=indexOwner(name);if e!=nil{problem=e.Error();return false}
                        target=next.byOrigin[fn.Origin()]
                    }
                    if target==nil{problem="checked focused direct call has no exact declaration origin";return false}
                    row.Target=target.row.ID
                    if cutsOnly&&cutRows[row.Target].ID==""{
                        // A typed source cut retains the exact independently
                        // checked callable declaration/signature/source. It
                        // does not lower or grant an implementation.
                        checked,e:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,target.owner,target.file,target.raw,target.decl,main,
                            target.fileSHA,budget.spendHash,budget.typeText)
                        if e!=nil{problem=e.Error();return false}
                        if checked!=target.row{problem="different actual root-cut checked declaration";return false}
                        if err:=budget.spendReceipt(0,checked.ID,checked.Function,checked.Role,checked.GoFile,checked.GoSHA256,checked.GoFileVersion,
                            checked.DeclarationSHA256,checked.BodySHA256,checked.Signature,checked.Status);err!=nil{problem=err.Error();return false}
                        cutRows[row.Target]=checked
                        cutRefs[row.Target]=target
                    }
                    switch{
                    case closureDepth!=0:boundary="nested_closure"
                    case row.Invocation!="call":boundary=row.Invocation+"_invocation"
                    case generic||target.row.Generic:boundary="generic_body"
                    case target.decl.Body==nil||target.row.Status!="source_checked_unprobed":boundary="bodyless_source"
                    case cutsOnly:boundary="explicit_root_cut"
                    default:
                        if !enqueued[target]{
                            if len(enqueued)>=typedIRArchiveFocusMaxBodies{problem="focused checked source body budget exceeded";return false}
                            enqueued[target]=true;queue=append(queue,target)
                        }
                    }
                }
            case "builtin","conversion":
                if closureDepth!=0{boundary="nested_closure"}
            default:boundary=kind
            }
            if err:=budget.spendReceipt(len(row.Selection),row.Owner,row.Kind,row.Invocation,row.Target,row.Package,row.Name,row.Receiver,
                row.GoFile,row.GoSHA256,row.SHA256,boundary);err!=nil{problem=err.Error();return false}
            out.Sites=append(out.Sites,typedIRArchiveDiagnosticFocusedCall{Site:row,Boundary:boundary})
            return true
        })
        if problem!=""{return fail("incomplete",problem)}
        if len(stack)!=0||closureDepth!=initialDepth{return fail("incomplete","incomplete actual focused body ancestry")}
    }
    if cutsOnly{
        if len(out.Bodies)!=1{return fail("incomplete","root cut census expanded another body")}
        for _,row:=range cutRows{out.CutDeclarations=append(out.CutDeclarations,row)}
        sort.Slice(out.CutDeclarations,func(i,j int)bool{return out.CutDeclarations[i].ID<out.CutDeclarations[j].ID})
        if literalOffset>=0{
            if checkedLiteral==nil{return fail("incomplete","missing selected lexical source receipt")}
            out.Status="complete_selected_literal_cut_census";out.CompleteSelectedLiteralCutCensus=true
            if route.ClosureLocalIR{
                if route.ClosureFragmentProfile!=""{
                    ctx:=&typedIRSelectedLiteralFragmentContext{mode:route.ClosureFragmentProfile,profile:*route.closureProfile,sparse:sparse,focus:out,entries:entries,physical:physical}
                    out.SelectedLiteralLocalIR=typedIRArchiveSelectedLiteralLocalIR(l,start,selectedLiteralNode,out,cutRefs,budget,ctx)
                }else{out.SelectedLiteralLocalIR=typedIRArchiveSelectedLiteralLocalIR(l,start,selectedLiteralNode,out,cutRefs,budget)}
            }
        }else{out.Status="complete_root_cut_census";out.CompleteRootCutCensus=true}
        if cutIR{out.RootCutLocalIR=typedIRArchiveDiagnosticRootCutLocalIR(l,entries,physical,start,idx,out,cutRefs,budget,cutFragment)}
        copyBudget(out)
        return out
    }
    out.Status="complete_static_census"
    out.Complete=true
    if localBody{
        if typedIRArchiveFocusCrossOwnerFunctionCandidate(start,out){
            out.LocalBody=typedIRArchiveDiagnosticLocalFunctionClosure(l,rows,entries,start,indexes,out,budget,main,fragment,fragmentProfile,route.AppendProfile)
        }else{out.LocalBody=typedIRArchiveDiagnosticLocalBody(l,rows,entries,start,idx,out,budget,fragment,fragmentProfile,route.AppendProfile)}
    }
    copyBudget(out)
    return out
}
