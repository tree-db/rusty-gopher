package compiler

// Held second explicit external startup class, independent of v1.
// The actual selected dependency is still closed: no imports, foreign
// code, directives or explicit init. Unlike v1 it has exactly one real
// private owned-value InitOrder row. The manual value initializer is a
// checked typed function, executes once, and installs one actual typed
// immutable root used by the explicit selected Rust callable wrappers.
// This is a source/ABI contract for a trusted hand implementation, not
// proof of arbitrary Rust purity, termination, startup parity, or any
// permission to omit other package/dependency effects. No common loader
// or emitter activation is included here.

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/build/constraint"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "os"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

type typedIRExternalValueInitializerEntry struct {
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Variable string `json:"variable"`
    RustFile string `json:"rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    Observers []string `json:"observers"`
}
type typedIRExternalUnsupportedObserverEntry struct {
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Function string `json:"function"`
    Reason string `json:"reason"`
}
type typedIRExternalValueStartupManifest struct {
    dependency typedIRExternalPackageEntry
    initializer typedIRExternalValueInitializerEntry
    unsupported []typedIRExternalUnsupportedObserverEntry
}
type typedIRExternalValueStartupPlan struct {
    base *typedIRExternalPlan
    spec typedIRExternalValueInitializerEntry
    unsupported []typedIRExternalUnsupportedObserverEntry
    physicalRust string
    rust []byte
    proof *typedIRExternalValueStartupProof
}

// This exact v2 manifest parser authenticates its own raw root and
// initializer field spellings before any typed decode. The dependency
// subobject has exactly the same v1 schema; reuse its pure validation
// in memory, never replace a physical manifest or create a fake v1
// source/startup owner.
func typedIRExternalValueStartupDecode(raw []byte)(typedIRExternalValueStartupManifest,error){
    var out typedIRExternalValueStartupManifest
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return out,err}
    if _,err:=d.Token();err!=io.EOF{return out,fmt.Errorf("trailing external value-startup JSON")}
    var fields map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&fields);err!=nil{return out,err}
    if len(fields)!=5||fields["schema"]==nil||fields["dependency"]==nil||fields["initializer"]==nil||
        fields["unsupported_observers"]==nil||fields["unrepresented_startup_effects"]==nil{
        return out,fmt.Errorf("different explicit external value-startup manifest fields")
    }
    // All actual startup work in this first state capsule is
    // represented by the single initializer. More general manual
    // dependency effect projections need their own actual receipt.
    var omitted []json.RawMessage
    if err:=json.Unmarshal(fields["unrepresented_startup_effects"],&omitted);err!=nil||omitted==nil||len(omitted)!=0{
        return out,fmt.Errorf("first external value-startup capsule must represent every startup effect")
    }
    var unsupported []map[string]json.RawMessage
    if err:=json.Unmarshal(fields["unsupported_observers"],&unsupported);err!=nil||unsupported==nil{
        return out,fmt.Errorf("missing explicit external unsupported observer inventory")
    }
    for _,entry:=range unsupported{
        if len(entry)!=4{return out,fmt.Errorf("different explicit unsupported observer fields")}
        for _,key:=range []string{"go_file","go_sha256","function","reason"}{
            var value *string
            if err:=json.Unmarshal(entry[key],&value);err!=nil||value==nil{
                return out,fmt.Errorf("missing exact unsupported observer field")
            }
        }
    }
    decoderUnsupported:=json.NewDecoder(bytes.NewReader(fields["unsupported_observers"]));decoderUnsupported.DisallowUnknownFields()
    if err:=decoderUnsupported.Decode(&out.unsupported);err!=nil{return out,err}
    if out.unsupported==nil{return out,fmt.Errorf("missing exact unsupported observer inventory")}
    for _,entry:=range out.unsupported{
        if !typedIRExternalSourceName(entry.GoFile)||!typedIRManualCanonicalDigest(entry.GoSHA256)||
            !token.IsIdentifier(entry.Function)||!ast.IsExported(entry.Function)||strings.TrimSpace(entry.Reason)==""{
            return out,fmt.Errorf("invalid explicit unsupported external observer declaration")
        }
    }
    var schema string
    if err:=json.Unmarshal(fields["schema"],&schema);err!=nil||schema!="go2rust-external-manual/v2"{
        return out,fmt.Errorf("expected explicit external value-startup v2 manifest")
    }
    sub,err:=json.Marshal(map[string]json.RawMessage{
        "schema":json.RawMessage("\"go2rust-external-manual/v1\""),"dependency":fields["dependency"]})
    if err!=nil{return out,err}
    dependency,err:=typedIRExternalDecode(sub);if err!=nil{return out,err}
    out.dependency=dependency.Dependency
    var initFields map[string]json.RawMessage
    if err:=json.Unmarshal(fields["initializer"],&initFields);err!=nil{return out,err}
    if len(initFields)!=6{return out,fmt.Errorf("different explicit external initializer fields")}
    for _,key:=range []string{"go_file","go_sha256","variable","rust_file","rust_sha256","observers"} {
        if initFields[key]==nil{return out,fmt.Errorf("missing exact external initializer field")}
    }
    decoder:=json.NewDecoder(bytes.NewReader(fields["initializer"]));decoder.DisallowUnknownFields()
    if err:=decoder.Decode(&out.initializer);err!=nil{return out,err}
    i:=out.initializer
    if !typedIRExternalSourceName(i.GoFile)||!typedIRManualCanonicalDigest(i.GoSHA256)||
        !token.IsIdentifier(i.Variable)||i.Variable=="_"||ast.IsExported(i.Variable)||
        !typedIRManualRelative(i.RustFile,".rs")||!typedIRManualCanonicalDigest(i.RustSHA256)||
        len(i.Observers)==0{return out,fmt.Errorf("invalid explicit external private value initializer")}
    return out,nil
}

// The actual v2 input remains a distinct plan: no v1 Startup receipt
// is constructed. This uses the existing physical source/package/input
// types and selection validator, with the same closed dependency class.
func prepareTypedIRExternalValueStartupPlan(mainRoot,manifestPath string,raw []byte)(*typedIRExternalValueStartupPlan,error){
    root,err:=typedIRExternalCanonicalDir(mainRoot);if err!=nil{return nil,err}
    adapters,err:=typedIRExternalCanonicalDir(filepath.Dir(manifestPath));if err!=nil{return nil,err}
    if !in(root,adapters)||filepath.Ext(manifestPath)!=".json"{return nil,fmt.Errorf("external value-startup manifest must be in actual main module")}
    actual,err:=typedIRExternalFileBytes(manifestPath);if err!=nil{return nil,err}
    if !bytes.Equal(actual,raw){return nil,fmt.Errorf("different actual external value-startup manifest")}
    manifest,err:=typedIRExternalValueStartupDecode(raw);if err!=nil{return nil,err}
    mainMod,err:=typedIRExternalFileBytes(filepath.Join(root,"go.mod"));if err!=nil{return nil,err}
    mainSum,err:=typedIRExternalFileBytes(filepath.Join(root,"go.sum"));if err!=nil{return nil,err}
    if !typedIRExternalRecordedSums(mainSum,manifest.dependency){return nil,fmt.Errorf("missing actual external value-startup module sums")}
    base:=&typedIRExternalPlan{mainRoot:root,adapterRoot:adapters,manifestPath:manifestPath,manifest:append([]byte(nil),raw...),
        spec:manifest.dependency,mainMod:mainMod,mainSum:mainSum,sources:map[string]string{},
        inputs:map[string]*typedIRExternalManualInput{}}
    for _,f:=range base.spec.Sources{
        if !typedIRExternalSourceName(f.File)||!typedIRManualCanonicalDigest(f.SHA256)||base.sources[f.File]!=""{
            return nil,fmt.Errorf("different actual external selected value-startup source")
        }
        base.sources[f.File]=f.SHA256
    }
    spec:=manifest.initializer
    if base.sources[spec.GoFile]!=spec.GoSHA256{return nil,fmt.Errorf("different actual external initializer source digest")}
    physical,data,err:=typedIRManualRustBytes(adapters,spec.RustFile);if err!=nil{return nil,err}
    if len(data)==0||typedIRManualDigest(data)!=spec.RustSHA256{return nil,fmt.Errorf("different actual handwritten external initializer")}
    used:=map[string]bool{physical:true}
    for _,f:=range base.spec.Functions{
        if base.sources[f.GoFile]==""||!token.IsIdentifier(f.Function)||!ast.IsExported(f.Function)||
            f.Args==nil||!typedIRManualRelative(f.RustFile,".rs")||
            !typedIRManualCanonicalDigest(f.RustSHA256)||base.inputs[f.Function]!=nil{
            return nil,fmt.Errorf("different explicit external value-startup callable input")
        }
        path,raw,err:=typedIRManualRustBytes(adapters,f.RustFile);if err!=nil{return nil,err}
        if used[path]||len(raw)==0||typedIRManualDigest(raw)!=f.RustSHA256{return nil,fmt.Errorf("different actual distinct external Rust source")}
        used[path]=true
        f.Args=append([]typedIRManualArgMode{},f.Args...)
        base.inputs[f.Function]=&typedIRExternalManualInput{spec:f,physical:path,raw:raw}
    }
    observed:=map[string]bool{}
    for _,name:=range spec.Observers{
        if base.inputs[name]==nil||observed[name]{return nil,fmt.Errorf("different explicit external state observer callable")}
        observed[name]=true
    }
    if len(observed)!=len(base.inputs){return nil,fmt.Errorf("first value-startup class needs every selected callable to own the actual private read")}
    unsupported:=map[string]bool{}
    for _,entry:=range manifest.unsupported{
        if base.sources[entry.GoFile]!=entry.GoSHA256||base.inputs[entry.Function]!=nil||unsupported[entry.Function]{
            return nil,fmt.Errorf("different actual explicit unsupported external observer input")
        }
        unsupported[entry.Function]=true
    }
    spec.Observers=append([]string(nil),spec.Observers...)
    return &typedIRExternalValueStartupPlan{base:base,spec:spec,
        unsupported:append([]typedIRExternalUnsupportedObserverEntry{},manifest.unsupported...),
        physicalRust:physical,rust:append([]byte(nil),data...)},nil
}

func(p *typedIRExternalValueStartupPlan) recheckInputs()error{
    if p==nil||p.base==nil{return fmt.Errorf("missing actual external value-startup plan")}
    if err:=p.base.recheckInputs();err!=nil{return err}
    spec,err:=typedIRExternalValueStartupDecode(p.base.manifest);if err!=nil{return err}
    old:=p.spec;now:=spec.initializer
    if !reflect.DeepEqual(spec.dependency,p.base.spec)||!reflect.DeepEqual(spec.unsupported,p.unsupported)||
        old.GoFile!=now.GoFile||old.GoSHA256!=now.GoSHA256||old.Variable!=now.Variable||
        old.RustFile!=now.RustFile||old.RustSHA256!=now.RustSHA256||len(old.Observers)!=len(now.Observers){
        return fmt.Errorf("different actual handwritten external initialization entry")
    }
    for j,name:=range old.Observers{if name!=now.Observers[j]{return fmt.Errorf("different explicit external observer identity")}}
    physical,raw,err:=typedIRManualRustBytes(p.base.adapterRoot,old.RustFile);if err!=nil{return err}
    if physical!=p.physicalRust||!bytes.Equal(raw,p.rust)||typedIRManualDigest(raw)!=old.RustSHA256{
        return fmt.Errorf("different actual external initializer source bytes")
    }
    return nil
}

func typedIRExternalValueStartupSourceAllowed(file *ast.File)bool{
    if file==nil||len(file.Imports)!=0{return false}
    for _,group:=range file.Comments{for _,c:=range group.List{
        if c==nil{return false}
        text:=strings.TrimSpace(c.Text)
        if strings.HasPrefix(text,"//go:")||strings.HasPrefix(text,"//line")||strings.HasPrefix(text,"/*line")||
            strings.HasPrefix(text,"//export")||constraint.IsPlusBuild(text)||constraint.IsGoBuild(text){return false}
    }}
    for _,node:=range file.Decls{
        switch d:=node.(type){
        case *ast.GenDecl:
            if d.Tok!=token.CONST&&d.Tok!=token.TYPE&&d.Tok!=token.VAR{return false}
        case *ast.FuncDecl:
            if d.Body==nil||d.Name==nil||(d.Recv==nil&&d.Name.Name=="init"){return false}
        default:return false
        }
    }
    return true
}

// Structural integral/bool/fixed arrays, no source-private named type
// installed into the caller IR and no reachable reference carrier.
// Cost bounds concern finite value size, not application input matching.
func typedIRExternalValueRootCarrier(t types.Type,sizes types.Sizes,budget *int)(string,error){
    if t==nil||budget==nil||*budget<=0{return "",fmt.Errorf("missing or oversized private external initialized value")}
    *budget = *budget - 1
    switch x:=types.Unalias(t).(type){
    case *types.Basic:
        rt,_,_,err:=typedIRStockConstScalarType(x,sizes);return rt,err
    case *types.Array:
        if x.Len()<0||x.Len()>int64(*budget){return "",fmt.Errorf("oversized external initialized value array")}
        prior:=*budget
        elem,err:=typedIRExternalValueRootCarrier(x.Elem(),sizes,budget);if err!=nil{return "",err}
        cost:=prior-*budget
        // Account for every actual array component, even nested values.
        extra:=x.Len()-1
        if extra>0&&extra>int64(*budget/cost){return "",fmt.Errorf("oversized external initialized value tree")}
        if extra>0{*budget = *budget - int(extra)*cost}
        return fmt.Sprintf("crate::go_memory::Array<%s, %d>",elem,x.Len()),nil
    default:return "",fmt.Errorf("external initialized root requires ordinary structural owned integral/bool value")
    }
}

// These are actual source/export declarations outside the supported
// observable API, not Go functions claimed dead. No implementation,
// call permission, local/generated body or startup grant is inferred.
type typedIRExternalUnsupportedObserver struct {
    spec typedIRExternalUnsupportedObserverEntry
    file *typedIRExternalCheckedFile
    decl *ast.FuncDecl
    origin,exportOrigin *types.Func
    signature *types.Signature
}

func(p *typedIRExternalValueStartupPlan) checkUnsupported(o *typedIRExternalSourceOwner)([]*typedIRExternalUnsupportedObserver,error){
    if p==nil||o==nil||o.Package==nil||o.Package.Type==nil||o.exportPackage==nil{return nil,fmt.Errorf("missing actual external exported API census")}
    seen:=map[string]bool{}
    for _,f:=range o.Functions{
        if f==nil||f.Origin==nil||f.owner!=o||seen[f.Origin.Name()]{return nil,fmt.Errorf("different actual supported external callable set")}
        seen[f.Origin.Name()]=true
    }
    out:=make([]*typedIRExternalUnsupportedObserver,0,len(p.unsupported))
    for _,entry:=range p.unsupported{
        if seen[entry.Function]{return nil,fmt.Errorf("duplicate actual supported/unsupported observer")}
        var file *typedIRExternalCheckedFile
        var decl *ast.FuncDecl
        for _,f:=range o.files{
            if f.name!=entry.GoFile||f.digest!=entry.GoSHA256{continue}
            for _,node:=range f.ast.Decls{
                d,ok:=node.(*ast.FuncDecl)
                if !ok||d.Recv!=nil||d.Name.Name!=entry.Function{continue}
                if decl!=nil{return nil,fmt.Errorf("duplicate actual unsupported external observer source")}
                file,decl=f,d
            }
        }
        if file==nil||decl==nil||decl.Body==nil{return nil,fmt.Errorf("missing actual unsupported external declaration")}
        source,_:=o.Package.Info.Defs[decl.Name].(*types.Func)
        export,_:=o.exportPackage.Scope().Lookup(entry.Function).(*types.Func)
        if source==nil||export==nil||source.Pkg()!=o.Package.Type||export.Pkg()!=o.exportPackage||
            source.Origin()!=source||export.Origin()!=export||!source.Exported()||!export.Exported()||
            source.Parent()!=o.Package.Type.Scope()||o.Package.Type.Scope().Lookup(entry.Function)!=source||
            export.Parent()!=o.exportPackage.Scope(){return nil,fmt.Errorf("different actual unsupported source/export observer")}
        sig,_:=source.Type().(*types.Signature)
        exportSig,_:=export.Type().(*types.Signature)
        if sig==nil||exportSig==nil||sig.Recv()!=nil||exportSig.Recv()!=nil||
            !types.Identical(sig,exportSig){return nil,fmt.Errorf("different actual unsupported structural external observer signature")}
        seen[entry.Function]=true
        out=append(out,&typedIRExternalUnsupportedObserver{spec:entry,file:file,decl:decl,
            origin:source,exportOrigin:export,signature:sig})
    }
    // First capsule admits only the explicit source/export public free
    // function surface; a different exported object kind needs its own
    // later typed state/observer contract, not implicit support.
    for _,pkg:=range []*types.Package{o.Package.Type,o.exportPackage}{
        count:=0
        for _,name:=range pkg.Scope().Names(){
            obj:=pkg.Scope().Lookup(name)
            if obj==nil||!obj.Exported(){continue}
            fn,ok:=obj.(*types.Func)
            if !ok||fn.Pkg()!=pkg||!seen[name]{return nil,fmt.Errorf("unclassified actual external exported observer")}
            count++
        }
        if count!=len(seen){return nil,fmt.Errorf("different complete external supported/unsupported API census")}
    }
    return out,nil
}

type typedIRExternalValueRead struct {
    use *ast.Ident
    function *typedIRExternalFunctionDecl
    unsupported *typedIRExternalUnsupportedObserver
    file *typedIRExternalCheckedFile
    spanStart,spanEnd int
}

type typedIRExternalValueStartupProof struct {
    plan *typedIRExternalValueStartupPlan
    owner *typedIRExternalSourceOwner
    file *typedIRExternalCheckedFile
    variable *types.Var
    valueSpec *ast.ValueSpec
    init *types.Initializer
    literal *ast.FuncLit
    result types.Type
    carrier string
    unsupported []*typedIRExternalUnsupportedObserver
    reads []typedIRExternalValueRead
}

// Explicit complete root-use fence on the checked source package. The
// only root value paths are actual scalar/array value copies, optional
// pure scalar conversion or canonical len/cap. Never return or pass a
// Place/Ptr/array window, take an address, write or use an unknown
// captured state. Every observer is either an explicitly supported
// hand-owned source declaration or an actual explicitly unsupported
// public observer. The latter's original Go body is source evidence,
// not claimed dead; retained caller-visible access must refuse.
func typedIRExternalValueReadCensus(o *typedIRExternalSourceOwner,v *types.Var,
    unsupported []*typedIRExternalUnsupportedObserver)([]typedIRExternalValueRead,error){
    parents:=map[ast.Node]ast.Node{}
    for _,f:=range o.files{
        var stack []ast.Node
        ast.Inspect(f.ast,func(n ast.Node)bool{
            if n==nil{stack=stack[:len(stack)-1];return false}
            if len(stack)>0{parents[n]=stack[len(stack)-1]}
            stack=append(stack,n);return true
        })
    }
    outer:=func(e ast.Expr)ast.Expr{
        for{p,ok:=parents[e].(*ast.ParenExpr);if !ok||p.X!=e{return e};e=p}
    }
    selected:=map[*ast.FuncDecl]*typedIRExternalFunctionDecl{}
    for _,d:=range o.Functions{selected[d.Decl]=d}
    excluded:=map[*ast.FuncDecl]*typedIRExternalUnsupportedObserver{}
    for _,d:=range unsupported{excluded[d.decl]=d}
    var reads []typedIRExternalValueRead
    for id,obj:=range o.Package.Info.Uses{
        if obj!=v{continue}
        expr:=outer(id)
        t:=v.Type()
        // Follow only actual array indexing to a by-value leaf/array.
        // No slice conversion, address or lvalue path is admitted.
        for{
            index,ok:=parents[expr].(*ast.IndexExpr)
            if !ok||index.X!=expr{break}
            array,ok:=types.Unalias(t).(*types.Array)
            if !ok||!types.Identical(o.Package.Info.TypeOf(index),array.Elem()){
                return nil,fmt.Errorf("different actual private external root index")
            }
            expr=outer(index);t=array.Elem()
        }
        safe:=false
        switch use:=parents[expr].(type){
        case *ast.ReturnStmt:
            for _,result:=range use.Results{if result==expr{safe=true}}
        case *ast.AssignStmt:
            if use.Tok==token.ASSIGN||use.Tok==token.DEFINE{
                for _,rhs:=range use.Rhs{if rhs==expr{safe=true}}
            }
        case *ast.CallExpr:
            if len(use.Args)==1&&use.Args[0]==expr&&!use.Ellipsis.IsValid(){
                tv:=o.Package.Info.Types[ast.Unparen(use.Fun)]
                if tv.IsType()&&tv.Type!=nil&&types.ConvertibleTo(t,tv.Type){
                    budget:=65536
                    _,err:=typedIRExternalValueRootCarrier(tv.Type,o.sizes,&budget)
                    safe=err==nil
                }else if fn,ok:=ast.Unparen(use.Fun).(*ast.Ident);ok{
                    object:=o.Package.Info.Uses[fn]
                    _,array:=types.Unalias(t).(*types.Array)
                    safe=array&&(object==types.Universe.Lookup("len")||object==types.Universe.Lookup("cap"))
                }
            }
        }
        if !safe{return nil,fmt.Errorf("unproved private external initialized root value/alias use")}
        var owner *typedIRExternalFunctionDecl
        var omitted *typedIRExternalUnsupportedObserver
        var inside ast.Node=id
        for node:=parents[id];node!=nil;node=parents[node]{
            if _,ok:=node.(*ast.FuncLit);ok{return nil,fmt.Errorf("external initialized root captured by unproved closure")}
            if d,ok:=node.(*ast.FuncDecl);ok{
                if d.Body!=inside{return nil,fmt.Errorf("external initialized root not a checked body read")}
                owner=selected[d];omitted=excluded[d];break
            }
            inside=node
        }
        var actualFile *typedIRExternalCheckedFile
        if owner!=nil&&owner.owner==o&&omitted==nil{actualFile=owner.file
        }else if owner==nil&&omitted!=nil&&omitted.origin.Pkg()==o.Package.Type{actualFile=omitted.file
        }else{return nil,fmt.Errorf("external initialized root read outside explicit supported/unsupported observer")}
        file:=o.fset.File(id.Pos())
        if file==nil||file.Name()!=actualFile.physical||o.fset.File(id.End())!=file{
            return nil,fmt.Errorf("missing physical external initialized root read")
        }
        reads=append(reads,typedIRExternalValueRead{use:id,function:owner,unsupported:omitted,file:actualFile,
            spanStart:file.Offset(id.Pos()),spanEnd:file.Offset(id.End())})
    }
    sort.Slice(reads,func(i,j int)bool{
        a,b:=reads[i],reads[j];if a.file.name!=b.file.name{return a.file.name<b.file.name}
        return a.spanStart<b.spanStart
    })
    seen:=map[*typedIRExternalFunctionDecl]bool{}
    for j,read:=range reads{
        if read.spanStart<0||read.spanEnd<=read.spanStart||read.spanEnd>len(read.file.source)||
            (j>0&&reads[j-1].file==read.file&&reads[j-1].spanEnd>read.spanStart){
            return nil,fmt.Errorf("different physical external initialized root read census")
        }
        if read.function!=nil{seen[read.function]=true}
    }
    if len(seen)!=len(o.Functions){return nil,fmt.Errorf("missing actual initialized value observer")}
    return reads,nil
}

func(p *typedIRExternalValueStartupPlan) prove(o *typedIRExternalSourceOwner)(*typedIRExternalValueStartupProof,error){
    if p==nil||o==nil||o.plan!=p.base||o.Startup!=nil||o.Package==nil||o.Package.Type==nil||
        o.Package.Info==nil||!o.Package.Type.Complete()||len(o.Package.Type.Imports())!=0||
        len(o.Package.GoPackage.Imports)!=0||len(o.Package.Info.InitOrder)!=1||
        len(o.files)==0||len(o.files)!=len(o.Package.Files)||len(o.Functions)==0{
        return nil,fmt.Errorf("external value-startup proof needs one actual checked private initializer and closed selected source")
    }
    spec:=p.spec
    var file *typedIRExternalCheckedFile
    var row *ast.ValueSpec
    var variable *types.Var
    for j,f:=range o.files{
        if f==nil||f.ast!=o.Package.Files[j]||!typedIRExternalValueStartupSourceAllowed(f.ast){
            return nil,fmt.Errorf("unowned actual external value-startup source declaration")
        }
        for _,node:=range f.ast.Decls{
            d,ok:=node.(*ast.GenDecl);if !ok||d.Tok!=token.VAR{continue}
            for _,s:=range d.Specs{
                v,ok:=s.(*ast.ValueSpec)
                if !ok||len(v.Names)!=1||len(v.Values)!=1||v.Names[0].Name!=spec.Variable||file!=nil||
                    f.name!=spec.GoFile||f.digest!=spec.GoSHA256{return nil,fmt.Errorf("unowned external variable/init row")}
                actual,_:=o.Package.Info.Defs[v.Names[0]].(*types.Var)
                if actual==nil||actual.Exported()||actual.Pkg()!=o.Package.Type||actual.Parent()!=o.Package.Type.Scope()||
                    o.Package.Type.Scope().Lookup(actual.Name())!=actual{return nil,fmt.Errorf("different private external source variable")}
                file,row,variable=f,v,actual
            }
        }
    }
    if file==nil||row==nil||variable==nil{return nil,fmt.Errorf("missing actual external value initializer declaration")}
    init:=o.Package.Info.InitOrder[0]
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]!=variable||init.Rhs!=row.Values[0]{
        return nil,fmt.Errorf("different actual external checked InitOrder identity")
    }
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){return nil,fmt.Errorf("external value startup requires actual noarg literal invocation")}
    literal,ok:=ast.Unparen(call.Fun).(*ast.FuncLit)
    if !ok||literal.Body==nil||!typedIRManualInitializerLocalUses(o.Package,literal){
        return nil,fmt.Errorf("different checked local-only external initializer value computation")
    }
    sig,_:=o.Package.Info.TypeOf(literal).(*types.Signature)
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
        sig.Params().Len()!=0||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),variable.Type())||
        !types.Identical(o.Package.Info.TypeOf(call),variable.Type()){
        return nil,fmt.Errorf("different actual external initialized owned value result type")
    }
    budget:=65536
    carrier,err:=typedIRExternalValueRootCarrier(variable.Type(),o.sizes,&budget);if err!=nil{return nil,err}
    unsupported,err:=p.checkUnsupported(o);if err!=nil{return nil,err}
    reads,err:=typedIRExternalValueReadCensus(o,variable,unsupported);if err!=nil{return nil,err}
    return &typedIRExternalValueStartupProof{plan:p,owner:o,file:file,variable:variable,valueSpec:row,
        init:init,literal:literal,result:variable.Type(),carrier:carrier,unsupported:unsupported,reads:reads},nil
}

// A separate actual selected canonical source checker route, callable
// only by a future explicit v2 loader. It uses the same v1 physical
// selection/input helpers but never constructs a v1 empty-startup
// receipt, and never places external source into the generated registry.
func(p *typedIRExternalValueStartupPlan) checkSelected(meta GoPackage,compiled []string,
    fs *token.FileSet,sizes types.Sizes)(*typedIRExternalValueStartupProof,error){
    if p==nil||p.base==nil||fs==nil||sizes==nil||sizes.Sizeof(types.Typ[types.Int])!=8||
        sizes.Sizeof(types.Typ[types.Uintptr])!=8{return nil,fmt.Errorf("missing actual external value-startup checker target")}
    if p.proof!=nil{if err:=p.proof.revalidate(meta,compiled,fs,sizes);err!=nil{return nil,err};return p.proof,nil}
    if p.base.owner!=nil{return nil,fmt.Errorf("different existing external source owner")}
    if err:=p.recheckInputs();err!=nil{return nil,err}
    selected,err:=p.base.selectedPhysical(meta,compiled);if err!=nil{return nil,err}
    metadata,err:=json.Marshal(meta);if err!=nil{return nil,err}
    pkg:=&Package{GoPackage:meta}
    pkg.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
        Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
        Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
    for _,file:=range selected.files{
        actual,err:=parser.ParseFile(fs,file.physical,file.source,parser.ParseComments|parser.SkipObjectResolution)
        if err!=nil{return nil,err}
        if !typedIRExternalValueStartupSourceAllowed(actual){return nil,fmt.Errorf("unowned external value-startup source")}
        file.ast=actual;pkg.Files=append(pkg.Files,actual)
    }
    cfg:=types.Config{Importer:typedIRExternalClosedImporter{},Sizes:sizes,GoVersion:"go"+meta.Module.GoVersion}
    checked,err:=cfg.Check(meta.ImportPath,fs,pkg.Files,pkg.Info)
    if err!=nil{return nil,err}
    if checked==nil||checked.Path()!=meta.ImportPath||checked.Name()!=meta.Name||!checked.Complete(){
        return nil,fmt.Errorf("different actual checked external value-startup package")
    }
    for _,file:=range pkg.Files{if !version.IsValid(pkg.Info.FileVersions[file]){
        return nil,fmt.Errorf("missing actual external value-startup checked file language version")
    }}
    pkg.Type=checked;pkg.State=2
    // No-import external structural callable signatures only; a
    // separate selected export object is corroboration, not the
    // actual source owner used by the ordinary local caller checker.
    exportImporter:=importer.ForCompiler(token.NewFileSet(),"gc",func(name string)(io.ReadCloser,error){
        if name!=meta.ImportPath{return nil,fmt.Errorf("closed external value-startup export imports another package")}
        if err:=typedIRExternalRegular(meta.Export);err!=nil{return nil,err}
        return os.Open(meta.Export)
    })
    exportPkg,err:=exportImporter.Import(meta.ImportPath);if err!=nil{return nil,err}
    currentExport,err:=typedIRExternalExportDigest(meta.Export)
    if err!=nil||currentExport!=selected.exportSHA256{return nil,fmt.Errorf("actual external value-startup export changed")}
    o:=&typedIRExternalSourceOwner{plan:p.base,Package:pkg,fset:fs,sizes:sizes,
        selectedMetadata:metadata,compiled:append([]string(nil),compiled...),moduleRoot:selected.moduleRoot,
        packageDir:selected.packageDir,moduleGoMod:selected.goMod,files:selected.files,exportPath:selected.exportPath,
        exportSHA256:selected.exportSHA256,exportPackage:exportPkg,byOrigin:map[*types.Func]*typedIRExternalFunctionDecl{}}
    o.Functions,err=o.checkFunctions();if err!=nil{return nil,err}
    for _,f:=range o.Functions{o.byOrigin[f.Origin]=f}
    proof,err:=p.prove(o);if err!=nil{return nil,err}
    p.base.owner=o;p.proof=proof
    if err=proof.revalidate(meta,compiled,fs,sizes);err!=nil{p.base.owner=nil;p.proof=nil;return nil,err}
    return proof,nil
}

func(d *typedIRExternalValueStartupProof) revalidate(meta GoPackage,compiled []string,
    fs *token.FileSet,sizes types.Sizes)error{
    if d==nil||d.plan==nil||d.owner==nil||d.plan.proof!=d||d.plan.base.owner!=d.owner||
        d.owner.fset!=fs||d.owner.sizes!=sizes||d.owner.Package==nil{return fmt.Errorf("different actual canonical external value-startup proof")}
    if err:=d.plan.recheckInputs();err!=nil{return err}
    o:=d.owner
    before,err:=json.Marshal(meta);if err!=nil{return err}
    now,err:=json.Marshal(o.Package.GoPackage);if err!=nil{return err}
    if !bytes.Equal(before,o.selectedMetadata)||!bytes.Equal(now,o.selectedMetadata)||len(compiled)!=len(o.compiled){
        return fmt.Errorf("different actual external value-startup metadata")
    }
    for j,name:=range compiled{if name!=o.compiled[j]{return fmt.Errorf("different actual external compiled order")}}
    selected,err:=d.plan.base.selectedPhysical(meta,compiled);if err!=nil{return err}
    if selected.moduleRoot!=o.moduleRoot||selected.packageDir!=o.packageDir||
        !bytes.Equal(selected.goMod,o.moduleGoMod)||selected.exportPath!=o.exportPath||
        selected.exportSHA256!=o.exportSHA256||len(selected.files)!=len(o.files){return fmt.Errorf("different actual external value-startup physical receipt")}
    for j,f:=range o.files{
        n:=selected.files[j]
        if f.name!=n.name||f.physical!=n.physical||f.digest!=n.digest||!bytes.Equal(f.source,n.source)||
            o.fset.PositionFor(f.ast.Pos(),false).Filename!=f.physical{return fmt.Errorf("different actual external value-startup source snapshot")}
    }
    functions,err:=o.checkFunctions();if err!=nil{return err}
    if len(functions)!=len(o.Functions)||len(o.byOrigin)!=len(o.Functions){return fmt.Errorf("different actual external state callable set")}
    for j,actual:=range o.Functions{
        n:=functions[j]
        if actual.owner!=o||actual.input!=n.input||actual.file!=n.file||actual.Decl!=n.Decl||
            actual.Origin!=n.Origin||actual.Signature!=n.Signature||actual.exportOrigin!=n.exportOrigin||
            o.byOrigin[actual.Origin]!=actual{return fmt.Errorf("different actual external state callable identity")}
    }
    n,err:=d.plan.prove(o);if err!=nil{return err}
    if n.file!=d.file||n.variable!=d.variable||n.valueSpec!=d.valueSpec||n.init!=d.init||
        n.literal!=d.literal||n.result!=d.result||n.carrier!=d.carrier||len(n.reads)!=len(d.reads)||
        len(n.unsupported)!=len(d.unsupported){
        return fmt.Errorf("different actual checked external InitOrder value/root")
    }
    sameUnsupported:=func(a,b *typedIRExternalUnsupportedObserver)bool{
        return a==b||(a!=nil&&b!=nil&&a.spec==b.spec&&a.file==b.file&&a.decl==b.decl&&
            a.origin==b.origin&&a.exportOrigin==b.exportOrigin&&a.signature==b.signature)
    }
    for j,a:=range d.unsupported{if !sameUnsupported(a,n.unsupported[j]){
        return fmt.Errorf("different actual unsupported external observer")}}
    for j,read:=range d.reads{
        other:=n.reads[j]
        if read.use!=other.use||read.function!=other.function||read.file!=other.file||
            read.spanStart!=other.spanStart||read.spanEnd!=other.spanEnd||!sameUnsupported(read.unsupported,other.unsupported){
            return fmt.Errorf("different actual external initialized root observer")}
    }
    return nil
}

// A distinct real generated initializer module plus the explicit
// supplied Rust initializer. The one typed immutable value is installed
// at the original single InitOrder row. Root borrow ends before invoking
// any manual observer; only a shared immutable reference to a structural
// owned primitive/array value crosses the observer ABI. No header,
// pointer, dynamic or mutable alias is exposed. F must schedule exactly
// one action before actual importing local package initializers and
// bind every actual external source observer's wrapper to with_value;
// these preview assets alone give no import or call authority.
type typedIRExternalValueStartupAssets struct {
    module,sourcePath,wrapperPath string
    source,wrapper []byte
    owner *types.Package
    variable *types.Var
    init *types.Initializer
    ordinal int
    sourceDigest,wrapperDigest string
}
func(d *typedIRExternalValueStartupProof) privateAssets()(*typedIRExternalValueStartupAssets,error){
    if d==nil||d.owner==nil{return nil,fmt.Errorf("missing actual external initialized root assets")}
    o:=d.owner
    if err:=d.revalidate(o.Package.GoPackage,o.compiled,o.fset,o.sizes);err!=nil{return nil,err}
    var b strings.Builder
    b.WriteString("// Explicit external value startup; generated actual typed state owner.\n")
    b.WriteString("#[forbid(unsafe_code)]\n#[path = \"manual_external_startup_source.rs\"]\nmod source;\n")
    fmt.Fprintf(&b,"pub(crate) type RootValue = %s;\n",d.carrier)
    b.WriteString("use std::cell::RefCell;\nuse std::rc::Rc;\n")
    b.WriteString("const INITIALIZER: fn() -> RootValue = source::initialize;\n")
    b.WriteString("enum State { Empty, Initializing, Ready(Rc<RootValue>) }\n")
    b.WriteString("thread_local! { static ROOT: RefCell<State> = RefCell::new(State::Empty); }\n")
    b.WriteString("pub(crate) fn initialize() {\n")
    b.WriteString("    ROOT.with(|root| { let mut slot = root.borrow_mut(); assert!(matches!(&*slot, State::Empty)); *slot = State::Initializing; });\n")
    b.WriteString("    let value = Rc::new(INITIALIZER());\n")
    b.WriteString("    ROOT.with(|root| { let mut slot = root.borrow_mut(); assert!(matches!(&*slot, State::Initializing)); *slot = State::Ready(value); });\n}\n")
    b.WriteString("pub(crate) fn with_value<R>(observe: impl for<'a> FnOnce(&'a RootValue) -> R) -> R {\n")
    b.WriteString("    let value = ROOT.with(|root| match &*root.borrow() { State::Ready(value) => Rc::clone(value), _ => panic!(\"external value root is not initialized\") });\n")
    b.WriteString("    observe(value.as_ref())\n}\n")
    wrapper:=[]byte(b.String())
    return &typedIRExternalValueStartupAssets{module:"manual_external_startup",
        sourcePath:"src/manual_external_startup_source.rs",wrapperPath:"src/manual_external_startup.rs",
        source:append([]byte(nil),d.plan.rust...),wrapper:wrapper,owner:o.Package.Type,
        variable:d.variable,init:d.init,ordinal:0,sourceDigest:typedIRManualDigest(d.plan.rust),
        wrapperDigest:typedIRManualDigest(wrapper)},nil
}
func(d *typedIRExternalValueStartupProof) actionCode(a *typedIRExternalValueStartupAssets)(string,error){
    actual,err:=d.privateAssets();if err!=nil{return "",err}
    if a==nil||a.owner!=actual.owner||a.variable!=actual.variable||a.init!=actual.init||a.ordinal!=0||
        a.module!=actual.module||a.sourcePath!=actual.sourcePath||a.wrapperPath!=actual.wrapperPath||
        a.sourceDigest!=actual.sourceDigest||a.wrapperDigest!=actual.wrapperDigest||
        !bytes.Equal(a.source,actual.source)||!bytes.Equal(a.wrapper,actual.wrapper){
        return "",fmt.Errorf("different actual external value startup action/owner")
    }
    return "crate::manual_external_startup::initialize();\n",nil
}

type typedIRExternalValueRootReadReceipt struct {
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"start"`
    End int `json:"end"`
    Function string `json:"function"`
    Role string `json:"role"`
}
type typedIRExternalUnsupportedObserverReceipt struct {
    GoPackage string `json:"go_package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"source_start"`
    End int `json:"source_end"`
    Function string `json:"function"`
    GoSignature string `json:"go_signature"`
    Reason string `json:"reason"`
    Role string `json:"role"`
}
type typedIRExternalValueInitializationReceipt struct {
    GoPackage string `json:"go_package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Variable string `json:"variable"`
    VariableStart int `json:"variable_start"`
    VariableEnd int `json:"variable_end"`
    InitializerStart int `json:"initializer_start"`
    InitializerEnd int `json:"initializer_end"`
    InitOrderIndex int `json:"init_order_index"`
    GoType string `json:"go_type"`
    RustCarrier string `json:"rust_carrier"`
    SourcePath string `json:"source_path"`
    WrapperPath string `json:"wrapper_path"`
    InputRustFile string `json:"input_rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    RootReads []typedIRExternalValueRootReadReceipt `json:"root_reads"`
    UnsupportedObservers []typedIRExternalUnsupportedObserverReceipt `json:"unsupported_observers"`
    UnrepresentedStartupEffects []string `json:"unrepresented_startup_effects"`
    Role string `json:"role"`
}

// Source and state/action custody only. The actual startup scheduler
// and caller wrapper emission proof must separately bind local import
// ownership, real action due/order and actual emitted/linked invocation.
// No fake v1 empty startup receipt is fabricated from this object.
func(d *typedIRExternalValueStartupProof) receipt(a *typedIRExternalValueStartupAssets)(*typedIRExternalValueInitializationReceipt,error){
    if _,err:=d.actionCode(a);err!=nil{return nil,err}
    span:=func(file *typedIRExternalCheckedFile,node ast.Node)(int,int,error){
        if file==nil||node==nil{return 0,0,fmt.Errorf("missing actual external value source span")}
        f:=d.owner.fset.File(node.Pos())
        if f==nil||f.Name()!=file.physical||d.owner.fset.File(node.End())!=f{return 0,0,fmt.Errorf("different actual external value source span")}
        start,end:=f.Offset(node.Pos()),f.Offset(node.End())
        if start<0||end<=start||end>len(file.source){return 0,0,fmt.Errorf("invalid actual external value physical span")}
        return start,end,nil
    }
    vs,ve,err:=span(d.file,d.valueSpec.Names[0]);if err!=nil{return nil,err}
    is,ie,err:=span(d.file,d.init.Rhs);if err!=nil{return nil,err}
    qualifier:=func(pkg *types.Package)string{if pkg==nil{return ""};return pkg.Path()}
    out:=&typedIRExternalValueInitializationReceipt{GoPackage:d.owner.Package.Type.Path(),GoFile:d.file.name,GoSHA256:d.file.digest,
        Variable:d.variable.Name(),VariableStart:vs,VariableEnd:ve,InitializerStart:is,InitializerEnd:ie,
        InitOrderIndex:0,GoType:types.TypeString(d.result,qualifier),RustCarrier:d.carrier,
        SourcePath:a.sourcePath,WrapperPath:a.wrapperPath,InputRustFile:d.plan.spec.RustFile,
        RustSHA256:a.sourceDigest,WrapperSHA256:a.wrapperDigest,RootReads:[]typedIRExternalValueRootReadReceipt{},
        UnsupportedObservers:[]typedIRExternalUnsupportedObserverReceipt{},UnrepresentedStartupEffects:[]string{},
        Role:"manual_external_owned_value_startup"}
    for _,read:=range d.reads{
        var fn,role string
        if read.function!=nil{fn=read.function.Origin.Name();role="supported_owned_observer"
        }else if read.unsupported!=nil{fn=read.unsupported.origin.Name();role="unsupported_observer_not_implemented"
        }else{return nil,fmt.Errorf("missing actual external initialized root source read role")}
        out.RootReads=append(out.RootReads,typedIRExternalValueRootReadReceipt{GoFile:read.file.name,GoSHA256:read.file.digest,
            Start:read.spanStart,End:read.spanEnd,Function:fn,Role:role})
    }
    for _,entry:=range d.unsupported{
        start,end,err:=span(entry.file,entry.decl);if err!=nil{return nil,err}
        out.UnsupportedObservers=append(out.UnsupportedObservers,typedIRExternalUnsupportedObserverReceipt{
            GoPackage:d.owner.Package.Type.Path(),GoFile:entry.file.name,GoSHA256:entry.file.digest,
            Start:start,End:end,Function:entry.origin.Name(),GoSignature:types.TypeString(entry.signature,qualifier),
            Reason:entry.spec.Reason,Role:"unsupported_observer_not_implemented"})
    }
    return out,nil
}

// Future wrapper receipt: actual selected callable only, with the
// same checked initialized private value observer. Its hand source
// signature gets one hidden invocation-only &RootValue argument in
// front of the actual ordinary Go callable ABI, supplied by the
// generated with_value wrapper. No generated source signature change,
// no v1 Startup reuse, and no state argument synthesized from a name.
// Final retained source/IR caller gate consumes the exact unsupported
// actual canonical origin receipt. This method never admits a callable.
func(d *typedIRExternalValueStartupProof) unsupportedOrigin(fn *types.Func)*typedIRExternalUnsupportedObserver{
    if d==nil||fn==nil||d.owner==nil||d.owner.Package==nil||fn.Pkg()!=d.owner.Package.Type{return nil}
    for _,entry:=range d.unsupported{if entry.origin==fn{return entry}}
    return nil
}

func(d *typedIRExternalValueStartupProof) observer(f *typedIRExternalFunctionDecl)(string,error){
    if d==nil||d.owner==nil||f==nil||f.owner!=d.owner||d.owner.function(f.Origin)!=f{return "",fmt.Errorf("different actual external value observer")}
    if err:=d.revalidate(d.owner.Package.GoPackage,d.owner.compiled,d.owner.fset,d.owner.sizes);err!=nil{return "",err}
    for _,read:=range d.reads{if read.function==f{return "crate::manual_external_startup::RootValue",nil}}
    return "",fmt.Errorf("missing actual private initialized value read")
}
