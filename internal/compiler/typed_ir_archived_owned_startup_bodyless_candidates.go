package compiler

// A startup-only manual ABI candidate is an exact checked source shape,
// never an implementation grant. The foreign object remains unentered;
// selected native file/archive custody cannot prove its symbol/effects.
// This first candidate census recognizes direct zero-argument bool or
// two-bool bodyless results stored to actual original package globals.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "sort"
)

type typedIRArchivedOwnedStartupBodylessCandidate struct{
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    RootKind string `json:"root_kind"`
    RootOrdinal int `json:"root_ordinal"`
    RootOwner string `json:"root_owner"`
    RootGoFile string `json:"root_go_file"`
    RootGoSHA256 string `json:"root_go_sha256"`
    RootSHA256 string `json:"root_extent_sha256"`
    CallStart int `json:"call_start"`
    CallEnd int `json:"call_end"`
    CallSHA256 string `json:"call_sha256"`
    BodylessID string `json:"bodyless_id"`
    BodylessGoFile string `json:"bodyless_go_file"`
    BodylessGoSHA256 string `json:"bodyless_go_sha256"`
    BodylessDeclarationSHA256 string `json:"bodyless_declaration_sha256"`
    BodylessStart int `json:"bodyless_declaration_start"`
    BodylessEnd int `json:"bodyless_declaration_end"`
    CheckedSignature string `json:"go_signature"`
    GlobalDeclarations []typedIRArchiveDiagnosticGlobalDeclaration `json:"result_global_declarations"`
    GlobalIDs []string `json:"result_global_ids"`
    ResultCount int `json:"bool_result_count"`
    SourceUseCount int `json:"selected_source_use_count"`
    NativeInputs typedIRArchivedOwnedNativePackage `json:"selected_native_input_custody"`
    Disposition string `json:"disposition"`
}

func typedIRArchivedOwnedStartupBodylessCall(s *typedIRArchivedOwnedSource,p *Package,expr ast.Expr)(*ast.CallExpr,*ast.Ident,*types.Func,*typedIRSelectedBodylessReceipt){
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok||call==nil||p==nil||p.Info==nil||len(call.Args)!=0||call.Ellipsis.IsValid(){return nil,nil,nil,nil}
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok{return nil,nil,nil,nil}
    fn,ok:=p.Info.Uses[id].(*types.Func)
    if !ok||fn==nil||fn.Origin()!=fn||fn.Pkg()!=p.Type||p.Type.Scope().Lookup(fn.Name())!=fn{return nil,nil,nil,nil}
    receipt:=s.bodylessOrigins[fn]
    if receipt==nil||!s.bodyless(p,receipt.decl,fn){return nil,nil,nil,nil}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=0||sig.Results().Len()<1||sig.Results().Len()>2{return nil,nil,nil,nil}
    for j:=0;j<sig.Results().Len();j++{if !types.Identical(sig.Results().At(j).Type(),types.Typ[types.Bool]){return nil,nil,nil,nil}}
    actual:=p.Info.TypeOf(call)
    if sig.Results().Len()==1{if actual==nil||!types.Identical(actual,types.Typ[types.Bool]){return nil,nil,nil,nil}}else{
        tuple,ok:=actual.(*types.Tuple)
        if !ok||tuple.Len()!=sig.Results().Len(){return nil,nil,nil,nil}
        for j:=0;j<tuple.Len();j++{if !types.Identical(tuple.At(j).Type(),sig.Results().At(j).Type()){return nil,nil,nil,nil}}
    }
    return call,id,fn,receipt
}

func typedIRArchivedOwnedStartupBodylessCandidates(s *typedIRArchivedOwnedSource,l *typedIRLoader)([]typedIRArchivedOwnedStartupBodylessCandidate,error){
    if s==nil||l==nil||l.c==nil||s.compiler!=l.c||s.report==nil||!s.report.Complete||
        s.report.StartupRoots==nil||!s.report.StartupRoots.Complete||s.report.SourceReferences==nil||!s.report.SourceReferences.Complete{
        return nil,fmt.Errorf("missing exact original bodyless startup candidate source registry")
    }
    decls:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
    globals:=map[string]typedIRArchiveDiagnosticGlobalDeclaration{}
    native:=map[string]typedIRArchivedOwnedNativePackage{}
    packageRows:=map[string]typedIRArchiveDiagnosticInitPackage{}
    for _,n:=range s.native{if _,ok:=native[n.Package];ok{return nil,fmt.Errorf("duplicate actual selected startup native input owner")};native[n.Package]=n}
    for _,pkg:=range s.report.Packages{for _,d:=range pkg.Declarations{if decls[d.ID].ID!=""{return nil,fmt.Errorf("duplicate exact bodyless startup declaration")};decls[d.ID]=d}}
    for _,g:=range s.report.SourceReferences.Globals{if globals[g.ID].ID!=""{return nil,fmt.Errorf("duplicate exact startup global")};globals[g.ID]=g}
    for _,pkg:=range s.report.StartupRoots.Packages{packageRows[pkg.Package]=pkg}
    // The complete actual selected checker universe is scanned for use
    // identities. A second reference, including function value/address,
    // makes this particular startup-only candidate unavailable.
    count:=map[*types.Func]int{}
    only:=map[*types.Func]*ast.Ident{}
    for _,name:=range l.c.keys(){
        p:=l.c.pkgs[name]
        if p==nil||p.Info==nil||p.Type==nil{return nil,fmt.Errorf("different actual checked bodyless startup reference owner")}
        for _,f:=range p.Files{ast.Inspect(f,func(node ast.Node)bool{
            id,ok:=node.(*ast.Ident);if !ok{return true}
            fn,ok:=p.Info.Uses[id].(*types.Func);if !ok||fn==nil{return true}
            origin:=fn.Origin();if s.bodylessOrigins[origin]!=nil{count[origin]++;only[origin]=id}
            return true
        })}
    }
    out:=[]typedIRArchivedOwnedStartupBodylessCandidate{}
    seen:=map[*types.Func]bool{}
    for _,name:=range l.c.keys(){
        p:=l.c.pkgs[name];ordered,ok:=packageRows[name]
        if !ok||len(ordered.Initializers)!=len(p.Info.InitOrder){return nil,fmt.Errorf("different actual original bodyless startup package ordinal")}
        // The candidate row is source-bound only; inability to recognize
        // a shape is not a new program refusal and does not omit a root.
        add:=func(kind string,ordinal int,owner,file,goSHA,rootSHA string,rootLo,rootHi int,call *ast.CallExpr,use *ast.Ident,fn *types.Func,receipt *typedIRSelectedBodylessReceipt,lhs []*types.Var)error{
            if count[fn]!=1||only[fn]!=use||seen[fn]{return nil}
            sig:=fn.Type().(*types.Signature)
            if len(lhs)!=sig.Results().Len(){return nil}
            ids:=[]string{}
            globalRows:=[]typedIRArchiveDiagnosticGlobalDeclaration{}
            already:=map[string]bool{}
            for _,v:=range lhs{
                if v==nil||v.Pkg()!=p.Type||v.Parent()!=p.Type.Scope()||p.Type.Scope().Lookup(v.Name())!=v||!types.Identical(v.Type(),types.Typ[types.Bool]){return nil}
                id:=typedIRArchiveDiagnosticGlobalID(v);g,ok:=globals[id]
                if id==""||already[id]||!ok||g.Package!=name{return nil}
                already[id]=true;ids=append(ids,id);globalRows=append(globalRows,g)
            }
            checked,ok:=decls[receipt.id]
            if !ok||checked.Role!="bodyless"||checked.GoFile!=receipt.goFile||checked.GoSHA256!=receipt.goSHA256||
                checked.DeclarationSHA256!=receipt.declarationSHA256||checked.Start!=receipt.declarationStart||checked.End!=receipt.declarationEnd{
                return fmt.Errorf("changed exact checked bodyless startup declaration receipt")
            }
            bodyTF:=l.c.fs.File(receipt.decl.Pos())
            bodyRaw:=l.captured[receipt.file]
            if bodyTF==nil||l.c.fs.File(receipt.file.Pos())!=bodyTF||l.c.fs.File(receipt.decl.End())!=bodyTF||
                len(bodyRaw)!=bodyTF.Size()||externalSHA(bodyRaw)!=receipt.goSHA256{
                return fmt.Errorf("different actual selected startup bodyless parser source")
            }
            relative,e:=filepath.Rel(l.c.root,bodyTF.Name())
            bodyLo,bodyHi:=bodyTF.Offset(receipt.decl.Pos()),bodyTF.Offset(receipt.decl.End())
            if e!=nil||filepath.ToSlash(relative)!=receipt.goFile||bodyLo!=receipt.declarationStart||bodyHi!=receipt.declarationEnd||
                bodyLo<0||bodyHi<=bodyLo||bodyHi>len(bodyRaw)||externalSHA(bodyRaw[bodyLo:bodyHi])!=receipt.declarationSHA256{
                return fmt.Errorf("different physical startup bodyless declaration origin")
            }
            n,ok:=native[name];if !ok||n.ExportSHA256==""||n.ExportBytes<=0{return nil}
            asm:=false;for _,f:=range n.Files{if f.Role=="selected_assembly"{asm=true;break}}
            if !asm{return nil}
            var raw []byte;var actualFile string
            tf:=l.c.fs.File(call.Pos());if tf==nil||l.c.fs.File(call.End())!=tf{return fmt.Errorf("different actual checked bodyless startup call file")}
            for _,f:=range p.Files{
                if l.c.fs.File(f.Pos())!=tf{continue}
                if raw!=nil{return fmt.Errorf("duplicate actual bodyless startup parser file")}
                raw=l.captured[f]
                rel,err:=filepath.Rel(l.c.root,tf.Name());if err!=nil{return err};actualFile=filepath.ToSlash(rel)
            }
            lo,hi:=tf.Offset(call.Pos()),tf.Offset(call.End())
            if raw==nil||actualFile!=file||externalSHA(raw)!=goSHA||lo<rootLo||hi>rootHi||lo<0||hi<=lo||hi>len(raw)||
                rootLo<0||rootHi>len(raw)||rootHi<=rootLo||externalSHA(raw[rootLo:rootHi])!=rootSHA{
                return fmt.Errorf("different actual original startup-only call/source extent")
            }
            seen[fn]=true
            out=append(out,typedIRArchivedOwnedStartupBodylessCandidate{Package:name,NativePackageIndex:ordered.Index,RootKind:kind,
                RootOrdinal:ordinal,RootOwner:owner,RootGoFile:file,RootGoSHA256:goSHA,RootSHA256:rootSHA,CallStart:lo,CallEnd:hi,
                CallSHA256:externalSHA(raw[lo:hi]),BodylessID:checked.ID,BodylessGoFile:checked.GoFile,BodylessGoSHA256:checked.GoSHA256,
                BodylessDeclarationSHA256:checked.DeclarationSHA256,BodylessStart:checked.Start,BodylessEnd:checked.End,
                CheckedSignature:checked.Signature,GlobalDeclarations:globalRows,GlobalIDs:ids,ResultCount:len(ids),SourceUseCount:count[fn],NativeInputs:n,
                Disposition:"exact_checked_source_startup_only_candidate_native_effect_unproved_no_linkage_or_provider"})
            return nil
        }
        for i,init:=range p.Info.InitOrder{
            if init==nil{return nil,fmt.Errorf("different original actual InitOrder")}
            call,use,fn,receipt:=typedIRArchivedOwnedStartupBodylessCall(s,p,init.Rhs)
            if fn==nil{continue}
            row:=ordered.Initializers[i]
            if row.Index!=i{return nil,fmt.Errorf("different actual original startup root ordinal")}
            if err:=add("variable_initializer",i,row.Owner,row.GoFile,row.GoSHA256,row.SHA256,row.Start,row.End,call,use,fn,receipt,init.Lhs);err!=nil{return nil,err}
        }
        explicitOrdinal:=0
        for _,file:=range p.Files{for _,node:=range file.Decls{
            init,ok:=node.(*ast.FuncDecl);if !ok||init.Recv!=nil||init.Name==nil||init.Name.Name!="init"{continue}
            i:=explicitOrdinal;explicitOrdinal++
            if i>=len(ordered.InitFunctions){return nil,fmt.Errorf("different actual original explicit init order")}
            d,ok:=decls[ordered.InitFunctions[i]];if !ok||d.Role!="init"{return nil,fmt.Errorf("different original explicit init declaration")}
            if init.Body==nil||len(init.Body.List)!=1{continue}
            assign,ok:=init.Body.List[0].(*ast.AssignStmt)
            if !ok||assign.Tok!=token.ASSIGN||len(assign.Rhs)!=1{continue}
            call,use,fn,receipt:=typedIRArchivedOwnedStartupBodylessCall(s,p,assign.Rhs[0]);if fn==nil{continue}
            lhs:=[]*types.Var{}
            for _,expr:=range assign.Lhs{
                id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{lhs=nil;break}
                v,ok:=p.Info.Uses[id].(*types.Var);if !ok{lhs=nil;break}
                lhs=append(lhs,v)
            }
            tf:=l.c.fs.File(init.Pos());if tf==nil||tf.Offset(init.Pos())!=d.Start||tf.Offset(init.End())!=d.End{return nil,fmt.Errorf("different actual explicit startup declaration extent")}
            if err:=add("explicit_init_function",i,d.ID,d.GoFile,d.GoSHA256,d.DeclarationSHA256,d.Start,d.End,call,use,fn,receipt,lhs);err!=nil{return nil,err}
        }}
        if explicitOrdinal!=len(ordered.InitFunctions){return nil,fmt.Errorf("different actual original explicit startup count")}
    }
    sort.Slice(out,func(i,j int)bool{
        if out[i].NativePackageIndex!=out[j].NativePackageIndex{return out[i].NativePackageIndex<out[j].NativePackageIndex}
        if out[i].RootKind!=out[j].RootKind{return out[i].RootKind=="variable_initializer"}
        return out[i].RootOrdinal<out[j].RootOrdinal
    })
    return out,nil
}
