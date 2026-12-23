package compiler

import (
    "bytes"
    _ "embed"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "strings"
)

const nativeCoreRegexpBoundedProfile="go1.26.3-regexp-lite-bounded-v1"

// Held final adapter for the actual two original receiver owners. This
// deliberately still needs an explicitly selected bounded regex profile,
// complete native command startup, exact provided offline crate, and the
// same canonical Go Unicode fold owner. The default command mode is not
// silently restricted by merely having this source available.
type preparedNativeCoreRegexpEmission struct {
    compiler *Compiler
    source *preparedNativeCoreRegexpSource
    vendor *preparedNativeRegexpLiteVendor
    fold *nativeStockEqualFold
    init *closedPackageInitPlan
    profile string
    rendered map[*ast.CallExpr]bool
}

func(c *Compiler) prepareNativeCoreRegexpEmission(src *preparedNativeCoreRegexpSource,vendor *preparedNativeRegexpLiteVendor,
    fold *nativeStockEqualFold,init *closedPackageInitPlan,selectedProfile string)*preparedNativeCoreRegexpEmission{
    if c==nil||src==nil||src.compiler!=c||src.pkg==nil||src.compileCall==nil||src.fmt==nil||src.errorPair==nil||
        len(src.calls)!=4||len(src.receiver)!=2||vendor==nil||vendor.compiler!=c||vendor.archiveSHA!=nativeRegexpLiteCrateSHA||
        len(vendor.files)==0||fold==nil||fold.compiler!=c||fold.root!=c.heapGoRoot||fold.table==""||
        init==nil||init.stockTestOnly||selectedProfile!=nativeCoreRegexpBoundedProfile{
        return nil
    }
    stringOwner:=0
    for _,p:=range src.pkg.Type.Imports(){if p==fold.stock&&p.Path()=="strings"{stringOwner++}}
    coreOwner:=0
    for _,u:=range init.units{if u.pkg==src.pkg{coreOwner++}}
    if stringOwner!=1||coreOwner!=1{return nil}
    return &preparedNativeCoreRegexpEmission{compiler:c,source:src,vendor:vendor,fold:fold,init:init,
        profile:selectedProfile,rendered:make(map[*ast.CallExpr]bool)}
}
func(q *preparedNativeCoreRegexpEmission) matchesFinal(c *Compiler,init *closedPackageInitPlan)bool{
    return q!=nil&&c!=nil&&q.compiler==c&&q.source!=nil&&q.source.compiler==c&&q.vendor!=nil&&q.vendor.compiler==c&&
        q.vendor.archiveSHA==nativeRegexpLiteCrateSHA&&q.fold!=nil&&q.fold.compiler==c&&q.fold.root==c.heapGoRoot&&
        q.profile==nativeCoreRegexpBoundedProfile&&q.init==init&&init!=nil&&c.closedPackageInit==init
}
func(q *preparedNativeCoreRegexpEmission) ownsPhysical(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec,init *closedPackageInitPlan)bool{
    if !q.matchesFinal(c,init)||p!=q.source.pkg||f!=q.source.file{return false}
    if im==q.source.importSpec{
        return checkedInitImport(p,im)==q.source.binding
    }
    return q.source.fmt.owns(c,p,f,im)
}
func(q *preparedNativeCoreRegexpEmission) ownsType(e Emitter,t types.Type)bool{
    return q!=nil&&q.matchesFinal(e.c,e.c.closedPackageInit)&&q.source.pkg==e.p&&e.production()&&e.genericName==""&&
        t!=nil&&types.Identical(t,types.NewPointer(q.source.regexp))
}
func(q *preparedNativeCoreRegexpEmission) rustType(e Emitter,t types.Type)string{
    if !q.ownsType(e,t){return ""}
    // Only the proved local successful Compile receivers are nonnil;
    // the original function's error return still carries a real nil.
    return "Option<std::rc::Rc<crate::go_native_regexp::Compiled>>"
}
func(q *preparedNativeCoreRegexpEmission) render(e Emitter,n *ast.CallExpr)string{
    if q==nil||!q.matchesFinal(e.c,e.c.closedPackageInit)||q.source.pkg!=e.p||!e.production()||e.genericName!=""||
        n==nil||n.Ellipsis.IsValid(){return ""}
    src:=q.source
    str,integer:=types.Typ[types.String],types.Typ[types.Int]
    if n==src.compileCall{
        if len(n.Args)!=1||!e.c.checkedRegexpCompileProducer(e.p,n){e.reject(n,"lost actual closed regexp Compile")}
        e.c.usesStd,e.c.usesSlice=true,true
        q.rendered[n]=true
        // GoSyntax alone is the original local regexp syntax error's text
        // observation. The same original guard immediately formats it;
        // no nominal error identity or alias is observed in this source.
        // Other statuses explicitly refuse the unsupported native profile.
        return "{ let _g_regexp_pattern = "+e.eval(n.Args[0],str)+
            "; match crate::go_native_regexp::compile(_g_regexp_pattern, crate::go_std::go_simple_fold) { "+
            "Ok(re) => (Some(std::rc::Rc::new(re)), <"+e.errorType()+">::default()), "+
            "Err(fault) => match fault.syntax_error_text() { Some(text) => (None, "+e.newTextError("text")+
            "), None => crate::go_native_regexp::refuse(fault) } } }"
    }
    if n==src.plainFormat{
        if len(n.Args)!=2||e.c.startupErrorfStringVerb(e.p,n,src.fmt.plan.binding.Imported())!='q'{e.reject(n,"lost exact original regex flag error")}
        q.rendered[n]=true
        return e.newTextError("crate::go_string::Str::new(&"+e.formatBytes(n,false)+")")
    }
    if n==src.errorPair.format{
        pair:=src.errorPair
        if len(n.Args)!=3||!directStartupErrorfFunction(e.c,e.p,n,src.fmt.plan.binding.Imported()){e.reject(n,"lost exact original regexp syntax error formatter")}
        q.rendered[n]=true
        e.checkSiblingTrapOrder(n.Args,"original paired regexp Errorf operands mix calls and traps")
        return "{ let _g_regexp_quoted = "+e.eval(n.Args[1],str)+"; let _g_regexp_error = "+e.eval(n.Args[2],nil)+
            "; let mut _g_regexp_text = "+rustByteLiteral(pair.leading)+".to_vec(); "+
            "_g_regexp_text.extend(crate::go_string::go_quote(&_g_regexp_quoted)); "+
            "_g_regexp_text.extend_from_slice("+rustByteLiteral(pair.middle)+"); "+
            "let Some(_g_regexp_error_value) = &_g_regexp_error else { crate::go_native_regexp::refuse(crate::go_native_regexp::CompileFault::BackendMismatch) }; "+
            "_g_regexp_text.extend_from_slice("+e.errorByteView("_g_regexp_error_value")+"); "+
            "_g_regexp_text.extend_from_slice("+rustByteLiteral(pair.trailing)+"); "+
            e.newTextError("crate::go_string::Str::new(&_g_regexp_text)")+" }"
    }
    op:=src.calls[n];if op==""{return ""}
    sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
    if sel==nil||e.p.Info.Selections[sel]==nil{e.reject(n,"lost actual native regexp receiver method")}
    v,_:=e.p.Info.ObjectOf(nativeOriginalStringsIdent(sel.X)).(*types.Var)
    if src.receiver[v]==nil{e.reject(n,"lost original successful local regexp receiver")}
    q.rendered[n]=true;e.c.usesSlice=true
    e.checkSiblingTrapOrder(n.Args,"original regexp method operands mix calls and traps")
    code:="{ let _g_regexp_receiver = "+e.eval(sel.X,nil)+"; "
    if op=="subexp_names"&&len(n.Args)==0{
        return code+"let Some(re) = _g_regexp_receiver else { crate::go_native_regexp::refuse(crate::go_native_regexp::CompileFault::BackendMismatch) }; re.subexp_names() }"
    }
    if len(n.Args)<1||len(n.Args)>2{e.reject(n,"lost original regexp method argument order")}
    code+="let _g_regexp_input = "+e.eval(n.Args[0],str)+"; "
    values:="_g_regexp_input"
    if len(n.Args)==2{
        code+="let _g_regexp_limit: i64 = "+e.eval(n.Args[1],integer)+"; "
        values+=", _g_regexp_limit"
    }
    return code+"let Some(re) = _g_regexp_receiver else { crate::go_native_regexp::refuse(crate::go_native_regexp::CompileFault::BackendMismatch) }; "+
        "match re."+op+"("+values+") { Ok(value) => value, Err(fault) => crate::go_native_regexp::refuse(fault) } }"
}

//go:embed runtime/go_native_regexp.rs
var nativeCoreRegexpRuntime []byte

func(q *preparedNativeCoreRegexpEmission) emitRuntime(c *Compiler,out *strings.Builder){
    if !q.matchesFinal(c,c.closedPackageInit)||len(q.rendered)!=7||!c.usesStd||!c.usesSlice{
        fail("codegen","closed native regexp lost its exact actual call/format/source owner")
    }
    foldLeaf:=append(append([]byte(nil),nativeStockEqualFoldRuntime...),q.fold.table...)
    have:=bytes.Count(c.files["src/go_std.rs"],foldLeaf)
    if have==0{
        q.fold.appendRuntime(c)
    }else if have!=1{
        fail("codegen","native regexp has conflicting Go fold provider")
    }
    if bytes.Count(c.files["src/go_std.rs"],[]byte("fn go_simple_fold("))!=1{
        fail("codegen","native regexp requires the exact sole Go SimpleFold owner")
    }
    if err:=q.vendor.emitFiles(c);err!=nil{fail("codegen",err.Error())}
    out.WriteString("mod go_native_regexp;\n")
    c.files["src/go_native_regexp.rs"]=nativeCoreRegexpRuntime
    rec,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        Profile string `json:"profile"`
        Crate string `json:"crate"`
        ArchiveSHA string `json:"archive_sha256"`
        Scope string `json:"scope"`
    }{"go2rust-native-regexp-profile/v1",q.profile,"regex-lite=0.1.8",q.vendor.archiveSHA,
        "bounded explicit Go syntax, named/numbered captures, raw byte offsets and original split; unsupported dialect/backend statuses are not Go errors or whole regexp compatibility"},"","  ")
    if err!=nil{fail("codegen",err.Error())}
    c.files["go2rust-native-regexp-profile.json"]=append(rec,'\n')
}

// Append the offline path dependency only to the exact ordinary or
// already-qualified BigInt production manifest. Any other dependency
// graph must be intentionally composed and re-qualified, never overwritten.
func nativeRegexpLiteCargo(base,lock []byte)([]byte,[]byte,bool){
    const ordinary="[package]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\nedition = \"2021\"\npublish = false\n"
    const header="# This file is automatically @generated by Cargo.\n# It is not intended for manual editing.\nversion = 4\n"
    const regexpPackage="\n[[package]]\nname = \"regex-lite\"\nversion = \"0.1.8\"\n"
    const root="\n[[package]]\nname = \"go2rust-output\"\nversion = \"0.0.0\"\ndependencies = [\n \"regex-lite\",\n]\n"
    if string(base)==ordinary&&len(lock)==0{
        return []byte(ordinary+"\n[dependencies]\n"+nativeRegexpLiteCargoDependency),[]byte(header+root+regexpPackage),true
    }
    bigManifest,bigLock,ok:=nativeBigIntProductionCargo([]byte(ordinary))
    if !ok||!bytes.Equal(base,bigManifest)||!bytes.Equal(lock,bigLock){return nil,nil,false}
    const priorRoot="name = \"go2rust-output\"\nversion = \"0.0.0\"\ndependencies = [\n \"num-bigint\",\n]\n"
    const nextRoot="name = \"go2rust-output\"\nversion = \"0.0.0\"\ndependencies = [\n \"num-bigint\",\n \"regex-lite\",\n]\n"
    if strings.Count(string(bigLock),priorRoot)!=1{return nil,nil,false}
    return []byte(string(bigManifest)+nativeRegexpLiteCargoDependency),
        []byte(strings.Replace(string(bigLock),priorRoot,nextRoot,1)+regexpPackage),true
}
