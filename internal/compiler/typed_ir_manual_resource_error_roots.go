package compiler

// Actual selected source-only resource error roots. These first explicit
// resource error identities are original checked error-valued package
// variables initialized by canonical errors.New with literal text. They
// receive one real pre-task Rust construction only after the same actual
// linked native command's file-backed static interface/object/string
// data, original source/effect and complete observer proofs all bind.
// No error synthesis from a resource role, symbol string or task absence.

import (
    "bytes"
    "debug/elf"
    "encoding/binary"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

type typedIRManualResourceStaticRegion struct{
    Address,Offset,Size uint64
    SHA256 string
}
type typedIRManualResourceStaticNativeError struct{
    BinarySHA,Symbol,ItabSymbol string
    Interface,Itab,Object,String typedIRManualResourceStaticRegion
}
type typedIRManualResourceErrorUse struct{
    Package,File string
    Offset int
    Function string
}
type typedIRManualResourceErrorRoot struct{
    role string
    sourceOwner *typedIRDependencyCapsuleOwner
    variable *types.Var
    proofSHA,id string
    pureSHA string
    text []byte
    spec typedIRManualResourceErrorRootSpec
    sourceFile *typedIRDependencyCapsuleFile
    declaration *ast.ValueSpec
    rhs *ast.CallExpr
    initializer *types.Initializer
    ordinal int
    effect typedIRDependencyCapsuleEffectSpec
    uses []typedIRManualResourceErrorUse
    native typedIRManualResourceStaticNativeError
}

// Exact ordinary fixed Go amd64 ELF data, not arbitrary loaded process
// memory, symbol guessing or dynamic execution. No missing symbol can be
// treated as statically elided when the resource exposes that root.
func typedIRManualResourceSymbol(file *elf.File,symbols []elf.Symbol,name string,size uint64,section string)(elf.Symbol,error){
    var out elf.Symbol
    count:=0
    for _,sym:=range symbols{if sym.Name==name{out=sym;count++}}
    if count!=1||out.Size!=size||out.Value==0||elf.ST_TYPE(out.Info)!=elf.STT_OBJECT||elf.ST_BIND(out.Info)!=elf.STB_GLOBAL||
        out.Section==elf.SHN_UNDEF||int(out.Section)>=len(file.Sections){
        return out,fmt.Errorf("missing unique actual native static resource symbol: %s",name)
    }
    sec:=file.Sections[int(out.Section)]
    if sec==nil||(section!=""&&sec.Name!=section)||sec.Type!=elf.SHT_PROGBITS||
        sec.Flags&elf.SHF_ALLOC==0||out.Value<sec.Addr||size>sec.Size||out.Value-sec.Addr>sec.Size-size{
        return out,fmt.Errorf("different actual native static resource symbol extent: %s",name)
    }
    return out,nil
}
func typedIRManualResourceData(file *elf.File,raw []byte,address,size uint64,writable bool)(typedIRManualResourceStaticRegion,[]byte,error){
    var out typedIRManualResourceStaticRegion
    var data []byte
    count:=0
    if address==0||size==0||size>uint64(len(raw)){return out,nil,fmt.Errorf("invalid actual static resource data range")}
    for _,prog:=range file.Progs{
        if prog.Type!=elf.PT_LOAD||address<prog.Vaddr||size>prog.Filesz||address-prog.Vaddr>prog.Filesz-size{continue}
        delta:=address-prog.Vaddr
        if prog.Filesz>prog.Memsz||prog.Off>uint64(len(raw))||delta>uint64(len(raw))-prog.Off{return out,nil,fmt.Errorf("invalid actual file-backed static resource segment")}
        at:=prog.Off+delta
        if size>uint64(len(raw))-at||prog.Flags&elf.PF_R==0||prog.Flags&elf.PF_X!=0||
            (prog.Flags&elf.PF_W!=0)!=writable{return out,nil,fmt.Errorf("different actual static resource data permissions/extent")}
        data=raw[int(at):int(at+size)]
        out=typedIRManualResourceStaticRegion{Address:address,Offset:at,Size:size,SHA256:typedIRManualDigest(data)}
        count++
    }
    if count!=1{return out,nil,fmt.Errorf("missing unique actual file-backed static resource data")}
    return out,data,nil
}
func typedIRManualResourceNativeError(file *elf.File,symbols []elf.Symbol,raw []byte,binarySHA,name string,text []byte)(typedIRManualResourceStaticNativeError,error){
    var out typedIRManualResourceStaticNativeError
    root,err:=typedIRManualResourceSymbol(file,symbols,name,16,".data");if err!=nil{return out,err}
    const itabName="go:itab.*errors.errorString,error"
    itab,err:=typedIRManualResourceSymbol(file,symbols,itabName,32,"");if err!=nil{return out,err}
    iface,interfaceBytes,err:=typedIRManualResourceData(file,raw,root.Value,16,true);if err!=nil{return out,err}
    tab,_,err:=typedIRManualResourceData(file,raw,itab.Value,32,false);if err!=nil{return out,err}
    if binary.LittleEndian.Uint64(interfaceBytes[:8])!=itab.Value{return out,fmt.Errorf("different actual native resource errorString itab")}
    objectAddress:=binary.LittleEndian.Uint64(interfaceBytes[8:16])
    object,header,err:=typedIRManualResourceData(file,raw,objectAddress,16,true);if err!=nil{return out,err}
    stringAddress,stringLen:=binary.LittleEndian.Uint64(header[:8]),binary.LittleEndian.Uint64(header[8:])
    if stringLen!=uint64(len(text))||len(text)==0{return out,fmt.Errorf("different actual static resource error text length")}
    physicalText,data,err:=typedIRManualResourceData(file,raw,stringAddress,stringLen,false);if err!=nil{return out,err}
    if !bytes.Equal(data,text){return out,fmt.Errorf("different actual linked static resource error text")}
    if object.Address==iface.Address||object.Address==itab.Value{return out,fmt.Errorf("different actual static resource error object identity")}
    out=typedIRManualResourceStaticNativeError{BinarySHA:binarySHA,Symbol:name,ItabSymbol:itabName,Interface:iface,Itab:tab,Object:object,String:physicalText}
    return out,nil
}
func typedIRManualResourceNoNativeTask(native *typedIRDependencyCapsuleNativeInput,file *elf.File,symbols []elf.Symbol,owner *typedIRDependencyCapsuleOwner)error{
    if native==nil||native.linked==nil||owner==nil||owner.Package==nil||owner.Package.Type==nil||file==nil{return fmt.Errorf("missing actual resource static native/source owner")}
    name:=owner.Package.Type.Path()+"..inittask"
    alt:=owner.Package.Type.Path()+".inittask"
    for _,list:=range []typedIRNativeELFList{native.linked.Runtime,native.linked.Main}{
        for _,task:=range list.Tasks{if task.Symbol==name||task.Symbol==alt{return fmt.Errorf("static resource root has actual linked task")}}
    }
    for _,sym:=range symbols{if sym.Name==name||sym.Name==alt{return fmt.Errorf("static resource owner has a native task symbol")}}
    return nil
}

func typedIRManualResourcePhysicalRegion(plan *typedIRDependencyCapsulePlan,file *typedIRDependencyCapsuleFile,node ast.Node)([]byte,error){
    if plan==nil||plan.fset==nil||file==nil||file.ast==nil||node==nil||
        !node.Pos().IsValid()||!node.End().IsValid(){return nil,fmt.Errorf("missing actual resource original source region")}
    tf:=plan.fset.File(file.ast.Pos())
    if tf==nil||tf.Name()!=file.path||tf.Size()!=len(file.raw)||tf!=plan.fset.File(node.Pos())||tf!=plan.fset.File(node.End()){
        return nil,fmt.Errorf("different actual resource physical source region")
    }
    a,b:=int(node.Pos())-tf.Base(),int(node.End())-tf.Base()
    if a<0||b<=a||b>len(file.raw){return nil,fmt.Errorf("invalid actual resource original source region")}
    return file.raw[a:b],nil
}
func typedIRManualResourceHasPosition(n ast.Node,pos token.Pos)bool{
    return n!=nil&&n.Pos().IsValid()&&n.End().IsValid()&&n.Pos()<=pos&&pos<n.End()
}

// Explicit ordinary original source reads only. No address, mutation or
// initializer-time observer in any actual selected local checker source.
// A later whole retained IR/member/provider observer pass still must
// exclude direct use of these source-only Vars and all hidden providers.
func typedIRManualResourceErrorUses(plan *typedIRDependencyCapsulePlan,v *types.Var)([]typedIRManualResourceErrorUse,error){
    if plan==nil||plan.localDisposition==nil||v==nil||v.Pkg()==nil{return nil,fmt.Errorf("missing actual resource root original source census")}
    d:=plan.localDisposition
    paths:=[]string{}
    for path:=range d.roles{paths=append(paths,path)}
    sort.Strings(paths)
    out:=[]typedIRManualResourceErrorUse{}
    seen:=map[*ast.Ident]bool{}
    for _,path:=range paths{
        owner:=d.owners[path]
        if owner==nil||owner.pkg==nil||owner.info==nil{return nil,fmt.Errorf("missing actual local source observer")}
        for _,source:=range owner.files{
            tf:=plan.fset.File(source.ast.Pos())
            if tf==nil||tf.Name()!=source.path||tf.Size()!=len(source.raw){return nil,fmt.Errorf("different local resource observer source")}
            var stack []ast.Node
            var failure error
            ast.Inspect(source.ast,func(node ast.Node)bool{
                if node==nil{stack=stack[:len(stack)-1];return true}
                if failure!=nil{return false}
                stack=append(stack,node)
                id,ok:=node.(*ast.Ident)
                if !ok||owner.info.Uses[id]!=v{return true}
                if seen[id]||plan.fset.File(id.Pos())!=tf{failure=fmt.Errorf("different actual source error root use");return true}
                seen[id]=true
                function:=""
                for _,parent:=range stack[:len(stack)-1]{
                    switch x:=parent.(type){
                    case *ast.FuncDecl:if x.Name!=nil{function=x.Name.Name}
                    case *ast.AssignStmt:
                        for _,lhs:=range x.Lhs{if typedIRManualResourceHasPosition(lhs,id.Pos()){failure=fmt.Errorf("resource error root has actual original write")}}
                    case *ast.RangeStmt:
                        if typedIRManualResourceHasPosition(x.Key,id.Pos())||typedIRManualResourceHasPosition(x.Value,id.Pos()){failure=fmt.Errorf("resource error root has actual original range write")}
                    case *ast.IncDecStmt:
                        if typedIRManualResourceHasPosition(x.X,id.Pos()){failure=fmt.Errorf("resource error root has actual original mutation")}
                    case *ast.UnaryExpr:
                        if x.Op==token.AND&&typedIRManualResourceHasPosition(x.X,id.Pos()){failure=fmt.Errorf("resource error root has actual original address use")}
                    }
                }
                if function==""||function=="init"{failure=fmt.Errorf("resource error root has actual direct source initializer observer")}
                offset:=int(id.Pos())-tf.Base()
                if offset<0||offset+len(id.Name)>len(source.raw)||string(source.raw[offset:offset+len(id.Name)])!=id.Name{
                    failure=fmt.Errorf("different physical resource error root observer")
                }
                out=append(out,typedIRManualResourceErrorUse{Package:path,File:source.path,Offset:offset,Function:function})
                return true
            })
            if failure!=nil{return nil,failure}
        }
        for id,obj:=range owner.info.Uses{if obj==v&&!seen[id]{return nil,fmt.Errorf("unaccounted original checked resource error root use")}}
    }
    return out,nil
}

func prepareTypedIRManualResourceErrorRoots(r *preparedTypedIRDependencyCapsules)([]*typedIRManualResourceErrorRoot,error){
    if r==nil||r.input==nil||r.input.plan==nil||!r.input.plan.localV3()||r.input.native==nil||
        r.program==nil||r.planner==nil||r.planner.stock==nil||r.textErrors==nil||r.textErrors.owner==nil||r.textErrors.constructor==nil{
        return nil,fmt.Errorf("missing actual selected resource error root transaction")
    }
    plan,native:=r.input.plan,r.input.native
    if plan.localDisposition==nil||len(plan.manifest.ManualResources)!=1{
        return nil,fmt.Errorf("missing exact actual resource source-only owner")
    }
    declared:=&plan.manifest.ManualResources[0]
    owner:=plan.owner(declared.Package)
    if owner==nil||owner.Package==nil||owner.Source!=owner.Package||owner.Source.Type==nil||owner.Source.Info==nil||
        owner.spec.Provider!="manual_readonly_resource"||!plan.localDisposition.sourceOnly(owner.row.ImportPath){
        return nil,fmt.Errorf("different actual resource error-root original source owner")
    }
    if err:=owner.revalidate();err!=nil{return nil,err}
    if err:=r.textErrors.revalidate(r.planner.stock);err!=nil{return nil,err}
    errorOwner:=plan.owner(r.textErrors.owner.Path())
    if errorOwner==nil||errorOwner.Package==nil||errorOwner.Package.Type!=r.textErrors.owner||
        errorOwner.spec.Provider!="stock_text_error"||
        errorOwner.Package.Type.Scope().Lookup("New")!=r.textErrors.constructor||errorOwner.member(r.textErrors.constructor)==nil{
        return nil,fmt.Errorf("different canonical resource root errors.New source operation")
    }
    raw,err:=typedIRDependencyCapsuleRegular(native.binaryPath)
    if err!=nil{return nil,err}
    if typedIRManualDigest(raw)!=native.spec.BinarySHA256{return nil,fmt.Errorf("different same actual native resource root executable")}
    ef,err:=elf.NewFile(bytes.NewReader(raw));if err!=nil{return nil,err}
    defer ef.Close()
    if ef.Class!=elf.ELFCLASS64||ef.Data!=elf.ELFDATA2LSB||ef.Machine!=elf.EM_X86_64||ef.Type!=elf.ET_EXEC{
        return nil,fmt.Errorf("different actual fixed native static resource ELF profile")}
    symbols,err:=ef.Symbols();if err!=nil{return nil,err}
    if err:=typedIRManualResourceNoNativeTask(native,ef,symbols,owner);err!=nil{return nil,err}
    out:=[]*typedIRManualResourceErrorRoot{}
    used:=map[*types.Var]bool{}
    errorType:=types.Universe.Lookup("error")
    if errorType==nil{return nil,fmt.Errorf("missing actual canonical error type")}
    for _,spec:=range declared.ErrorRoots{
        v,_:=owner.Package.Type.Scope().Lookup(spec.Variable).(*types.Var)
        if v==nil||v.Pkg()!=owner.Package.Type||v.Parent()!=owner.Package.Type.Scope()||
            !types.Identical(v.Type(),errorType.Type())||used[v]{
            return nil,fmt.Errorf("different actual checked resource error variable")
        }
        used[v]=true
        // No generated global or independent symbol is introduced for the
        // local source-only resource Var; its one actual provider owns it.
        for _,sym:=range r.program.Symbols{
            if sym.Object==v{return nil,fmt.Errorf("resource error root gained a generated symbol")}
        }
        root:=&typedIRManualResourceErrorRoot{role:spec.Role,sourceOwner:owner,variable:v,spec:spec}
        info:=owner.Source.Info
        for _,f:=range owner.files{
            if f.role!="go"||f.ast==nil{continue}
            relative,err:=filepath.Rel(plan.root,f.path);if err!=nil{return nil,err}
            if filepath.ToSlash(relative)!=spec.GoFile{continue}
            if f.sha256!=spec.GoSHA256{return nil,fmt.Errorf("different actual resource error-root source file")}
            for _,node:=range f.ast.Decls{
                g,ok:=node.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
                for _,decl:=range g.Specs{
                    d,ok:=decl.(*ast.ValueSpec);if !ok{continue}
                    for _,name:=range d.Names{if info.Defs[name]==v{
                        if root.declaration!=nil||len(d.Names)!=1||len(d.Values)!=1{return nil,fmt.Errorf("different actual resource root initializer declaration")}
                        root.declaration,root.sourceFile=d,f
                        root.rhs,_=d.Values[0].(*ast.CallExpr)
                    }}
                }
            }
        }
        if root.declaration==nil||root.rhs==nil||root.sourceFile==nil{return nil,fmt.Errorf("missing original resource error-root ValueSpec/RHS")}
        declBytes,err:=typedIRManualResourcePhysicalRegion(plan,root.sourceFile,root.declaration);if err!=nil{return nil,err}
        rhsBytes,err:=typedIRManualResourcePhysicalRegion(plan,root.sourceFile,root.rhs);if err!=nil{return nil,err}
        if typedIRManualDigest(declBytes)!=spec.DeclarationSHA256||typedIRManualDigest(rhsBytes)!=spec.RHSSHA256{
            return nil,fmt.Errorf("different pinned original resource error root bytes")}
        selector,_:=root.rhs.Fun.(*ast.SelectorExpr)
        rhsType:=info.Types[root.rhs].Type
        if selector==nil||info.Uses[selector.Sel]!=r.textErrors.constructor||root.rhs.Ellipsis.IsValid()||
            len(root.rhs.Args)!=1||rhsType==nil||!types.Identical(rhsType,errorType.Type()){
            return nil,fmt.Errorf("resource static root is not actual canonical errors.New")
        }
        qualifier,_:=selector.X.(*ast.Ident)
        if qualifier==nil{return nil,fmt.Errorf("different actual resource root error constructor owner")}
        packageName,_:=info.Uses[qualifier].(*types.PkgName)
        if packageName==nil||packageName.Imported()!=r.textErrors.owner{return nil,fmt.Errorf("different actual resource root error source import")}
        lit,_:=root.rhs.Args[0].(*ast.BasicLit)
        if lit==nil||lit.Kind!=token.STRING{return nil,fmt.Errorf("resource root needs actual original literal text")}
        value:=info.Types[lit].Value
        if value==nil||value.Kind()!=constant.String{return nil,fmt.Errorf("different actual resource root constant text")}
        root.text=[]byte(constant.StringVal(value))
        for j,init:=range info.InitOrder{
            for _,lhs:=range init.Lhs{if lhs==v{
                if root.initializer!=nil||len(init.Lhs)!=1||init.Rhs!=root.rhs{return nil,fmt.Errorf("different actual resource root sole checked InitOrder row")}
                root.initializer,root.ordinal=init,j
            }}
        }
        if root.initializer==nil{return nil,fmt.Errorf("missing actual resource error-root initializer")}
        tf:=plan.fset.File(root.declaration.Names[0].Pos())
        if tf==nil{return nil,fmt.Errorf("missing original resource source root offset")}
        offset:=int(root.declaration.Names[0].Pos())-tf.Base()
        matched:=0
        for _,effect:=range owner.effects{
            if effect.File==root.sourceFile.name&&effect.Kind=="variable"&&effect.Offset==offset&&effect.Name==v.Name(){
                if effect.Disposition!="represented"||effect.Phase!="static"{return nil,fmt.Errorf("resource error root missing explicit represented-static effect role")}
                root.effect=effect;matched++
            }
        }
        if matched!=1{return nil,fmt.Errorf("missing unique actual selected resource source effect root")}
        root.id=typedIRDependencyCapsuleSiteID(owner.row.ImportPath,root.effect)
        root.uses,err=typedIRManualResourceErrorUses(plan,v);if err!=nil{return nil,err}
        symbol:=owner.Package.Type.Path()+"."+v.Name()
        root.native,err=typedIRManualResourceNativeError(ef,symbols,raw,native.spec.BinarySHA256,symbol,root.text)
        if err!=nil{return nil,err}
        proof,err:=typedIRDependencyCapsuleJSONDigest(struct{
            Role,ID,SourceFile,DeclSHA,RHSSHA,ManifestSHA,NativeSHA,NativeReceiptSHA string
            Ordinal int
            Text []byte
            Uses []typedIRManualResourceErrorUse
            Native typedIRManualResourceStaticNativeError
        }{root.role,root.id,root.sourceFile.sha256,spec.DeclarationSHA256,spec.RHSSHA256,plan.digest,
            native.spec.BinarySHA256,native.receiptSHA,root.ordinal,root.text,root.uses,root.native})
        if err!=nil{return nil,err}
        root.proofSHA=proof
        root.pureSHA=typedIRDependencyCapsuleDigest(proof,"original pure canonical New static resource identity from same native data")
        out=append(out,root)
    }
    if len(out)!=2||out[0].variable==out[1].variable||out[0].native.Interface.Address==out[1].native.Interface.Address||
        out[0].native.Object.Address==out[1].native.Object.Address||out[0].native.Itab!=out[1].native.Itab{
        return nil,fmt.Errorf("different actual distinct shared resource error-root native identities")
    }
    sort.Slice(out,func(i,j int)bool{return out[i].ordinal<out[j].ordinal})
    // Source-level prior writes are barred above; a linkname directly
    // naming either root would bypass that source identity census.
    checkLinkname:=func(text string)error{
        if !strings.HasPrefix(text,"//go:linkname "){return nil}
        for _,root:=range out{for _,field:=range strings.Fields(text){
            if field==root.native.Symbol{return fmt.Errorf("unproved direct linkname observer of resource error root")}
        }}
        return nil
    }
    for _,o:=range plan.owners{
        for _,site:=range o.blockers{
            if site.kind=="directive"{if err:=checkLinkname(site.name);err!=nil{return nil,err}}
        }
        for _,file:=range o.files{
            if file.role=="go"||file.role=="ignored_go"||file.role=="ignored_other"{continue}
            for _,root:=range out{if bytes.Contains(file.raw,[]byte(root.variable.Name())){
                return nil,fmt.Errorf("unproved actual selected foreign reference to resource error-root name")
            }}
        }
    }
    for _,owner:=range plan.localDisposition.owners{
        for _,file:=range owner.files{for _,group:=range file.ast.Comments{for _,comment:=range group.List{
            if err:=checkLinkname(comment.Text);err!=nil{return nil,err}
        }}}
    }
    return out,nil
}

func typedIRRevalidateManualResourceErrorRoots(r *preparedTypedIRDependencyCapsules,roots []*typedIRManualResourceErrorRoot) error{
    now,err:=prepareTypedIRManualResourceErrorRoots(r);if err!=nil{return err}
    if !reflect.DeepEqual(now,roots){return fmt.Errorf("changed actual source/native resource error-root proof")}
    return nil
}
