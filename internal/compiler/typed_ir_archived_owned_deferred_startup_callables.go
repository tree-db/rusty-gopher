package compiler

// Source-only classification of actual callable VALUE operands stored by
// private package startup initializers. A checked registration is not a
// call, absence of observation, omitted initializer or native/provider
// authority. Existing eager graph and normal emission remain unchanged.
// A separate nonemitting demand observation may retain these exact
// registered operands as unentered until a separately proved invocation.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchivedOwnedDeferredStoredOperand struct{
    expression ast.Expr
    ident *ast.Ident
    origin *types.Func
    literal *ast.FuncLit
    signature *types.Signature
    fields []string
    fieldTypes []string
}

func typedIRArchivedOwnedStoredCallableExpressions(info *types.Info,expr ast.Expr,expected types.Type)([]typedIRArchivedOwnedDeferredStoredOperand,bool){
    if info==nil||expr==nil||expected==nil{return nil,false}
    out:=[]typedIRArchivedOwnedDeferredStoredOperand{}
    var walk func(ast.Expr,types.Type,[]string,[]string)bool
    walk=func(e ast.Expr,want types.Type,fields,fieldTypes []string)bool{
        if e==nil||want==nil||len(fields)>16{return false}
        actual:=info.TypeOf(e)
        // This initial registration proof does not model assignment
        // conversions (including otherwise legal interface-valued
        // siblings). Refuse the whole projected shape; the original
        // initializer and its eager source call inventory remain intact.
        if actual==nil||!types.Identical(actual,want){return false}
        x:=ast.Unparen(e)
        switch v:=x.(type){
        case *ast.Ident:
            fn,ok:=info.Uses[v].(*types.Func)
            if !ok{return true} // another source value, no callable candidate
            sig,ok:=fn.Type().(*types.Signature)
            if !ok||sig==nil||fn.Origin()!=fn||fn.Pkg()==nil||fn.Parent()!=fn.Pkg().Scope()||
                fn.Pkg().Scope().Lookup(fn.Name())!=fn||sig.Recv()!=nil||
                typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
                !types.Identical(sig,actual){return true}
            out=append(out,typedIRArchivedOwnedDeferredStoredOperand{v,v,fn,nil,sig,append([]string{},fields...),append([]string{},fieldTypes...)})
        case *ast.FuncLit:
            sig,ok:=info.TypeOf(v).(*types.Signature)
            if !ok||sig==nil||sig.Recv()!=nil||v.Body==nil||
                typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
                !types.Identical(sig,actual){return false}
            out=append(out,typedIRArchivedOwnedDeferredStoredOperand{v,nil,nil,v,sig,append([]string{},fields...),append([]string{},fieldTypes...)})
        case *ast.UnaryExpr:
            if v.Op!=token.AND{return true}
            _,composite:=ast.Unparen(v.X).(*ast.CompositeLit)
            ptr,ok:=types.Unalias(actual).(*types.Pointer)
            if !composite||!ok{return true}
            return walk(v.X,ptr.Elem(),fields,fieldTypes)
        case *ast.CompositeLit:
            st,ok:=types.Unalias(actual).Underlying().(*types.Struct)
            if !ok{return true} // maps/slices/arrays are outside this field proof
            seen:=map[*types.Var]bool{}
            for _,element:=range v.Elts{
                kv,ok:=element.(*ast.KeyValueExpr);if !ok{return false}
                name,ok:=kv.Key.(*ast.Ident);if !ok{return false}
                field,ok:=info.Uses[name].(*types.Var)
                if !ok||field==nil||!field.IsField()||field.Name()!=name.Name||seen[field]{return false}
                found:=0
                for n:=0;n<st.NumFields();n++{if st.Field(n)==field{found++}}
                if found!=1{return false}
                seen[field]=true
                value,ok:=kv.Value.(ast.Expr);if !ok{return false}
                next:=append(append([]string{},fields...),field.Name())
                nextTypes:=append(append([]string{},fieldTypes...),typedIRDiagnosticTypeDisplay(field.Type()))
                // Siblings remain actual startup expressions with all
                // source calls. Do not infer their effects from the
                // successfully classified callable-valued field.
                if !walk(value,field.Type(),next,nextTypes){return false}
            }
        default:
            // A factory call, method value, conversion, selector, or
            // indirect callable is NOT a direct stored callable proof.
            // The original root and source effects remain unprobed.
        }
        return true
    }
    if !walk(expr,expected,nil,nil){return nil,false}
    return out,true
}

type typedIRArchivedOwnedDeferredCallableReceipt struct{
    Kind string `json:"kind"`
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    Root typedIRArchiveDiagnosticInitRoot `json:"original_root"`
    Global typedIRArchiveDiagnosticGlobalDeclaration `json:"original_global"`
    FieldPath []string `json:"checked_field_path"`
    FieldTypes []string `json:"checked_field_types"`
    OperandStart int `json:"operand_start"`
    OperandEnd int `json:"operand_end"`
    OperandSHA256 string `json:"operand_sha256"`
    Signature string `json:"checked_signature"`
    Target *typedIRArchiveDiagnosticSourceDeclaration `json:"target_source_declaration,omitempty"`
    RootCalls []typedIRArchiveDiagnosticSourceCall `json:"all_root_syntactic_calls"`
    RootGlobalReferences []typedIRArchiveDiagnosticSourceReference `json:"all_global_syntactic_references"`
    TargetCalls []typedIRArchiveDiagnosticSourceCall `json:"all_target_direct_syntactic_calls"`
    TargetReferences []typedIRArchiveDiagnosticSourceReference `json:"all_target_callable_syntactic_references"`
    ClosureCalls []typedIRArchiveDiagnosticSourceCall `json:"nested_closure_syntactic_calls"`
    ClosureReferences []typedIRArchiveDiagnosticSourceReference `json:"nested_closure_syntactic_references"`
    Disposition string `json:"disposition"`
}
type typedIRArchivedOwnedDeferredCallableBinding struct{
    operand typedIRArchivedOwnedDeferredStoredOperand
    rootExpression ast.Expr
    receipt typedIRArchivedOwnedDeferredCallableReceipt
}
type typedIRArchivedOwnedDeferredCallablePlan struct{
    program *IRProgram
    rows []typedIRArchivedOwnedDeferredCallableReceipt
    functions map[*ast.Ident]typedIRArchivedOwnedDeferredCallableBinding
    closures map[*ast.FuncLit]typedIRArchivedOwnedDeferredCallableBinding
}
func(p *typedIRArchivedOwnedDeferredCallablePlan) receipts()[]typedIRArchivedOwnedDeferredCallableReceipt{
    if p==nil{return nil}
    return append([]typedIRArchivedOwnedDeferredCallableReceipt(nil),p.rows...)
}
func(p *typedIRArchivedOwnedDeferredCallablePlan) matchFunctionValue(fn *types.Func,use ast.Node)bool{
    if p==nil||p.program==nil||fn==nil||fn.Origin()!=fn{return false}
    id,ok:=use.(*ast.Ident);if !ok{return false}
    row,ok:=p.functions[id]
    return ok&&row.operand.ident==id&&row.operand.expression==id&&row.operand.origin==fn&&row.receipt.Kind=="source_function_value_registration"
}
func(p *typedIRArchivedOwnedDeferredCallablePlan) matchFunctionValueInRoot(fn *types.Func,use ast.Node,root ast.Expr)bool{
    if root==nil||!p.matchFunctionValue(fn,use){return false}
    return p.functions[use.(*ast.Ident)].rootExpression==root
}
func(p *typedIRArchivedOwnedDeferredCallablePlan) matchClosureInRoot(lit *ast.FuncLit,root ast.Expr)bool{
    if root==nil||!p.matchClosure(lit){return false}
    return p.closures[lit].rootExpression==root
}
func(p *typedIRArchivedOwnedDeferredCallablePlan) matchClosure(lit *ast.FuncLit)bool{
    if p==nil||p.program==nil||lit==nil{return false}
    row,ok:=p.closures[lit]
    return ok&&row.operand.literal==lit&&row.operand.expression==lit&&row.receipt.Kind=="source_closure_value_registration"
}

// Independent physical checked object-use census. Source report counts
// alone cannot authorize a specific observed operand or later demand.
type typedIRArchivedDeferredPhysicalUse struct{
    owner,kind,access,invocation,file,goSHA,sha string
    start,end,closureDepth int
}
func typedIRArchivedDeferredPhysicalKey(file string,start,end int)string{
    return fmt.Sprintf("%s:%d:%d",file,start,end)
}
func (u typedIRArchivedDeferredPhysicalUse) referenceMatches(row typedIRArchiveDiagnosticSourceReference)bool{
    return u.owner==row.Owner&&u.kind==row.Kind&&u.access==row.Access&&u.invocation==""&&
        u.file==row.GoFile&&u.goSHA==row.GoSHA256&&u.sha==row.SHA256&&u.start==row.Start&&u.end==row.End&&u.closureDepth==row.ClosureDepth
}
func (u typedIRArchivedDeferredPhysicalUse) callMatches(row typedIRArchiveDiagnosticSourceCall)bool{
    return u.owner==row.Owner&&u.kind==row.Kind&&u.invocation==row.Invocation&&u.access==""&&
        u.file==row.GoFile&&u.goSHA==row.GoSHA256&&u.sha==row.SHA256&&u.start==row.Start&&u.end==row.End&&u.closureDepth==row.ClosureDepth
}
func typedIRArchivedDeferredPhysicalUses(p *IRProgram,l *typedIRLoader)(map[types.Object]int,map[types.Object]map[string]typedIRArchivedDeferredPhysicalUse,error){
    fail:=func()(map[types.Object]int,map[types.Object]map[string]typedIRArchivedDeferredPhysicalUse,error){
        return nil,nil,fmt.Errorf("different selected checked physical callable/global use census")
    }
    counts:=map[types.Object]int{}
    uses:=map[types.Object]map[string]typedIRArchivedDeferredPhysicalUse{}
    for _,name:=range p.Compiler.keys(){
        pkg:=p.Compiler.pkgs[name]
        if pkg==nil||pkg.Type==nil||pkg.Info==nil{return fail()}
        for _,obj:=range pkg.Info.Uses{if obj!=nil{counts[obj]++}}
        for _,file:=range pkg.Files{
            fid:=p.fileIDs[file]
            if fid==0||int(fid)>=len(p.Files){return fail()}
            raw:=p.Files[fid];tf:=p.Compiler.fs.File(file.Pos())
            if raw.AST!=file||tf==nil||tf.Size()!=len(raw.Source){return fail()}
            fileSHA:=typedIRManualDigest(raw.Source)
            parents:=typedIRDiagnosticParents(file)
            owners:=map[*ast.FuncDecl]string{}
            for _,node:=range file.Decls{
                if d,ok:=node.(*ast.FuncDecl);ok{
                    got,e:=typedIRArchiveDiagnosticSourceDeclarationFor(l,pkg,file,typedIRArchiveDiagnosticPhysicalFile{raw.Path,raw.Source},d,p.archiveSource.graph.main)
                    if e!=nil{return fail()}
                    owners[d]=got.ID
                }
            }
            var invalid bool
            ast.Inspect(file,func(n ast.Node)bool{
                if invalid{return false}
                id,ok:=n.(*ast.Ident);if !ok{return true}
                obj:=pkg.Info.Uses[id]
                if obj==nil{return true}
                expr:=typedIRArchiveDiagnosticReferenceExpr(id,pkg.Info,parents)
                u:=typedIRArchivedDeferredPhysicalUse{file:raw.Path,goSHA:fileSHA}
                switch v:=obj.(type){
                case *types.Var:
                    if typedIRArchiveDiagnosticGlobalID(v)==""{return true}
                    u.kind="global";u.access=typedIRArchiveDiagnosticGlobalAccess(expr,parents)
                case *types.Func:
                    sig,ok:=v.Type().(*types.Signature)
                    if !ok||sig==nil||sig.Recv()!=nil||v.Origin()!=v||v.Pkg()==nil||
                        p.Compiler.pkgs[v.Pkg().Path()]==nil||typedIRParamLen(sig.TypeParams())!=0{return true}
                    u.kind="function_value"
                    if typedIRArchiveDiagnosticReferenceIsCall(expr,id,pkg.Info,parents){
                        var call *ast.CallExpr
                        node:=ast.Node(expr)
                        for {
                            parent:=parents.parent[node]
                            if paren,ok:=parent.(*ast.ParenExpr);ok&&paren.X==node{node=paren;continue}
                            if c,ok:=parent.(*ast.CallExpr);ok&&c.Fun==node{call=c}
                            break
                        }
                        if call==nil{return true}
                        actual,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(pkg.Info,call.Fun)
                        if actual!=v||sel!=nil||generic||kind!="direct_function"{return true}
                        u.kind=kind;u.invocation="call";expr=call
                        switch x:=parents.parent[call].(type){
                        case *ast.GoStmt:if x.Call==call{u.invocation="go"}
                        case *ast.DeferStmt:if x.Call==call{u.invocation="defer"}
                        }
                    }
                default:return true
                }
                if parents.ambiguous[id]||parents.ambiguous[expr]||p.Compiler.fs.File(expr.Pos())!=tf||p.Compiler.fs.File(expr.End())!=tf{
                    invalid=true;return false
                }
                for parent:=parents.parent[expr];parent!=nil;parent=parents.parent[parent]{
                    if _,ok:=parent.(*ast.FuncLit);ok{u.closureDepth++}
                    switch x:=parent.(type){
                    case *ast.FuncDecl:
                        if x.Body!=nil&&expr.Pos()>=x.Body.Pos()&&expr.End()<=x.Body.End(){u.owner=owners[x]}
                    case *ast.ValueSpec:
                        gen,ok:=parents.parent[x].(*ast.GenDecl)
                        if ok&&gen.Tok==token.VAR{
                            for _,v:=range x.Values{if expr.Pos()>=v.Pos()&&expr.End()<=v.End(){
                                u.owner=fmt.Sprintf("go.source-region/v1:%s#%s:%d",name,raw.Path,tf.Offset(x.Pos()))
                            }}
                        }
                    }
                    if u.owner!=""{break}
                }
                if u.owner==""{return true} // e.g. type syntax, not the measured body/root census
                u.start,u.end=tf.Offset(expr.Pos()),tf.Offset(expr.End())
                if u.start<0||u.end<=u.start||u.end>len(raw.Source){invalid=true;return false}
                u.sha=typedIRManualDigest(raw.Source[u.start:u.end])
                key:=typedIRArchivedDeferredPhysicalKey(u.file,u.start,u.end)
                if uses[obj]==nil{uses[obj]=map[string]typedIRArchivedDeferredPhysicalUse{}}
                if _,ok:=uses[obj][key];ok{invalid=true;return false}
                uses[obj][key]=u
                return true
            })
            if invalid{return fail()}
        }
    }
    return counts,uses,nil
}

func typedIRArchivedOwnedDeferredStartupCallables(p *IRProgram)(*typedIRArchivedOwnedDeferredCallablePlan,error){
    fail:=func()(*typedIRArchivedOwnedDeferredCallablePlan,error){return nil,fmt.Errorf("different complete selected archived stored callable source census")}
    if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||
        p.archiveSource.graph.checker==nil||p.archiveSource.graph.checker.c!=p.Compiler||
        (p.ownedV7==nil)!=p.archiveSource.ownedAuthor||p.ownedV7!=nil&&!p.ownedV7.archiveSourceIntent(){return fail()}
    // The explicit registry author itself is source-only. This permits
    // independent actual archived source fixtures and no ordinary
    // translation route or terminal construction.
    a,l:=p.archiveSource.graph.ownedSource,p.archiveSource.graph.checker
    if a.compiler!=p.Compiler||a.report==nil||!a.report.Complete||
        a.report.StartupRoots==nil||!a.report.StartupRoots.Complete||
        a.report.SourceReferences==nil||!a.report.SourceReferences.Complete||
        a.report.SourceCalls==nil||!a.report.SourceCalls.Complete{return fail()}
    out:=&typedIRArchivedOwnedDeferredCallablePlan{program:p,rows:[]typedIRArchivedOwnedDeferredCallableReceipt{},
        functions:map[*ast.Ident]typedIRArchivedOwnedDeferredCallableBinding{},closures:map[*ast.FuncLit]typedIRArchivedOwnedDeferredCallableBinding{}}
    roots:=map[string]typedIRArchiveDiagnosticInitPackage{}
    globals:=map[string]typedIRArchiveDiagnosticGlobalDeclaration{}
    decls:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
    for _,row:=range a.report.StartupRoots.Packages{if roots[row.Package].Package!=""{return fail()};roots[row.Package]=row}
    for _,row:=range a.report.SourceReferences.Globals{if globals[row.ID].ID!=""{return fail()};globals[row.ID]=row}
    for _,owner:=range a.report.Packages{for _,row:=range owner.Declarations{if decls[row.ID].ID!=""{return fail()};decls[row.ID]=row}}
    // Every checked source belongs to the same original registry.
    // Opaque imports are not included in this source-use census.
    actualUses,physicalUses,e:=typedIRArchivedDeferredPhysicalUses(p,l)
    if e!=nil{return nil,e}
    for _,name:=range p.Compiler.keys(){
        pkg:=p.Compiler.pkgs[name];ordering,ok:=roots[name]
        if !ok||len(ordering.Initializers)!=len(pkg.Info.InitOrder){return fail()}
        for index,init:=range pkg.Info.InitOrder{
            if init==nil||init.Rhs==nil{return fail()}
            if len(init.Lhs)!=1||init.Lhs[0]==nil{continue}
            global:=init.Lhs[0]
            globalID:=typedIRArchiveDiagnosticGlobalID(global)
            if globalID==""||global.Pkg()!=pkg.Type||global.Exported(){continue}
            operands,valid:=typedIRArchivedOwnedStoredCallableExpressions(pkg.Info,init.Rhs,global.Type())
            if !valid||len(operands)==0{continue}
            root:=ordering.Initializers[index];g,ok:=globals[globalID]
            if !ok||g.Package!=name||root.Index!=index||len(root.LHS)!=1||root.LHS[0].Name!=global.Name(){return fail()}
            tf:=p.Compiler.fs.File(init.Rhs.Pos())
            var file *ast.File
            for _,candidate:=range pkg.Files{if p.Compiler.fs.File(candidate.Pos())==tf{if file!=nil{return fail()};file=candidate}}
            if file==nil||!typedIRCallableRegistrationExtent(p,file,init.Rhs,root.GoFile,root.GoSHA256,root.Start,root.End,root.SHA256){return fail()}
            declarations:=0
            unsupportedRoot:=false
            for _,node:=range file.Decls{
                gen,ok:=node.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
                for _,raw:=range gen.Specs{
                    vs,ok:=raw.(*ast.ValueSpec);if !ok{continue}
                    for _,id:=range vs.Names{if pkg.Info.Defs[id]==global{
                        if len(vs.Names)!=1||len(vs.Values)!=1||vs.Values[0]!=init.Rhs{
                            unsupportedRoot=true;continue
                        }
                        if root.Owner!=fmt.Sprintf("go.source-region/v1:%s#%s:%d",name,g.GoFile,g.Start)||
                            tf.Offset(id.Pos())!=root.LHS[0].GoStart||tf.Offset(id.End())!=root.LHS[0].GoEnd||
                            !typedIRCallableRegistrationExtent(p,file,vs,g.GoFile,g.GoSHA256,g.Start,g.End,g.SHA256){return fail()}
                        declarations++
                    }}
                }
            }
            if unsupportedRoot{continue}
            if declarations!=1{return fail()}
            rootCalls:=[]typedIRArchiveDiagnosticSourceCall{}
            globalRefs:=[]typedIRArchiveDiagnosticSourceReference{}
            for _,call:=range a.report.SourceCalls.Sites{if call.Owner==root.Owner{rootCalls=append(rootCalls,call)}}
            for _,ref:=range a.report.SourceReferences.Sites{if ref.Target==globalID{globalRefs=append(globalRefs,ref)}}
            if len(globalRefs)!=actualUses[global]||len(physicalUses[global])!=len(globalRefs){continue}
            globalExact:=true
            for _,ref:=range globalRefs{
                key:=typedIRArchivedDeferredPhysicalKey(ref.GoFile,ref.Start,ref.End)
                got,ok:=physicalUses[global][key]
                if !ok||!got.referenceMatches(ref){globalExact=false;break}
            }
            if !globalExact{continue}
            for _,operand:=range operands{
                if operand.expression==nil||operand.signature==nil{return fail()}
                lo,hi:=tf.Offset(operand.expression.Pos()),tf.Offset(operand.expression.End())
                if lo<root.Start||hi>root.End||hi<=lo{return fail()}
                physical:=p.Files[p.fileIDs[file]]
                row:=typedIRArchivedOwnedDeferredCallableReceipt{Package:name,NativePackageIndex:ordering.Index,Root:root,Global:g,
                    FieldPath:operand.fields,FieldTypes:operand.fieldTypes,OperandStart:lo,OperandEnd:hi,
                    OperandSHA256:typedIRManualDigest(physical.Source[lo:hi]),Signature:typedIRDiagnosticTypeDisplay(operand.signature),
                    RootCalls:rootCalls,RootGlobalReferences:globalRefs,TargetCalls:[]typedIRArchiveDiagnosticSourceCall{},
                    TargetReferences:[]typedIRArchiveDiagnosticSourceReference{},ClosureCalls:[]typedIRArchiveDiagnosticSourceCall{},
                    ClosureReferences:[]typedIRArchiveDiagnosticSourceReference{},
                    Disposition:"actual_selected_source_value_registration_body_demand_and_storage_effect_unproved_no_provider_or_omission"}
                if operand.origin!=nil{
                    fn:=operand.origin
                    if fn.Pkg()!=pkg.Type||operand.ident==nil||pkg.Info.Uses[operand.ident]!=fn{continue}
                    id:="go.func/v1:"+name+"#"+fn.Name()
                    want,ok:=decls[id]
                    // Bodyless/foreign registrations have a different
                    // explicit source custody lane. Never absorb them.
                    if !ok||want.Role!="function"||want.Generic||want.BodySHA256==""{continue}
                    n:=0
                    for _,f:=range pkg.Files{for _,raw:=range f.Decls{
                        d,ok:=raw.(*ast.FuncDecl);if !ok||pkg.Info.Defs[d.Name]!=fn{continue}
                        if d.Body==nil{return fail()}
                        phys:=p.Files[p.fileIDs[f]]
                        got,e:=typedIRArchiveDiagnosticSourceDeclarationFor(l,pkg,f,typedIRArchiveDiagnosticPhysicalFile{phys.Path,phys.Source},d,p.archiveSource.graph.main)
                        if e!=nil||got!=want{return fail()}
                        n++
                    }}
                    if n!=1{return fail()}
                    row.Kind="source_function_value_registration";row.Target=&want
                    refs:=0
                    for _,ref:=range a.report.SourceReferences.Sites{
                        if ref.Target!=id{continue}
                        row.TargetReferences=append(row.TargetReferences,ref)
                        if ref.Owner==root.Owner&&ref.Kind=="function_value"&&ref.ClosureDepth==0&&ref.GoFile==root.GoFile&&
                            ref.GoSHA256==root.GoSHA256&&ref.Start==lo&&ref.End==hi&&ref.SHA256==row.OperandSHA256{refs++}
                    }
                    for _,call:=range a.report.SourceCalls.Sites{if call.Target==id{row.TargetCalls=append(row.TargetCalls,call)}}
                    if refs!=1||len(row.TargetReferences)+len(row.TargetCalls)!=actualUses[fn]||
                        len(physicalUses[fn])!=actualUses[fn]{continue}
                    targetExact:=true
                    for _,ref:=range row.TargetReferences{
                        key:=typedIRArchivedDeferredPhysicalKey(ref.GoFile,ref.Start,ref.End)
                        got,ok:=physicalUses[fn][key];if !ok||!got.referenceMatches(ref){targetExact=false;break}
                    }
                    for _,call:=range row.TargetCalls{
                        key:=typedIRArchivedDeferredPhysicalKey(call.GoFile,call.Start,call.End)
                        got,ok:=physicalUses[fn][key];if !ok||!got.callMatches(call){targetExact=false;break}
                    }
                    if !targetExact{continue}
                    if _,duplicate:=out.functions[operand.ident];duplicate{return fail()}
                    out.functions[operand.ident]=typedIRArchivedOwnedDeferredCallableBinding{operand,init.Rhs,row}
                }else if operand.literal!=nil{
                    row.Kind="source_closure_value_registration"
                    for _,call:=range rootCalls{if call.Start>=lo&&call.End<=hi{
                        if call.ClosureDepth==0{return fail()}
                        row.ClosureCalls=append(row.ClosureCalls,call)
                    }}
                    for _,ref:=range a.report.SourceReferences.Sites{if ref.Owner==root.Owner&&ref.Start>=lo&&ref.End<=hi{
                        if ref.ClosureDepth==0{return fail()}
                        row.ClosureReferences=append(row.ClosureReferences,ref)
                    }}
                    if _,duplicate:=out.closures[operand.literal];duplicate{return fail()}
                    out.closures[operand.literal]=typedIRArchivedOwnedDeferredCallableBinding{operand,init.Rhs,row}
                }else{return fail()}
                out.rows=append(out.rows,row)
                if len(out.rows)>1024{return fail()}
            }
        }
    }
    return out,nil
}
