package compiler

// Canonical, ordinary strings.EqualFold and strings.ToLower only. The
// selected stock source and Unicode tables are independently authenticated;
// first-class values use the ordinary checked function-reference descriptor.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
    "runtime"
    "strings"
    "unicode"
)

type typedIRStringCaseSource struct{
    equalFold,toLower bool
    unicodeInventory typedIRStockInventoryReceipt
    utf8 typedIRUTF8SDKSnapshot
    utf8Inventory typedIRStockInventoryReceipt
    tables [32]byte
}

func typedIRStringCaseSignature(fn *types.Func)bool{
    if fn==nil||fn.Origin()!=fn||fn.Pkg()==nil||fn.Pkg().Path()!="strings"||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return false}
    str:=types.Typ[types.String]
    switch fn.Name(){
    case "EqualFold":return irStdSignature(sig,false,[]types.Type{str,str},[]types.Type{types.Typ[types.Bool]})
    case "ToLower":return irStdSignature(sig,false,[]types.Type{str},[]types.Type{str})
    }
    return false
}

func typedIRStringCaseData()string{
    // The compiler's host Go Unicode tables must match the admitted
    // Go toolchain. Generate the complete one-step SimpleFold table,
    // not just the lowercase-equivalent or ASCII case pairs.
    lower,_:=goSimpleLowerTable()
    type run struct{lo,hi,delta rune}
    var ranges []run
    for u:=rune(0);u<=unicode.MaxRune;u++{
        v:=unicode.SimpleFold(u)
        if v==u{continue}
        if n:=len(ranges);n>0&&ranges[n-1].hi+1==u&&ranges[n-1].delta==v-u{
            ranges[n-1].hi=u
        }else{ranges=append(ranges,run{u,u,v-u})}
    }
    var fold strings.Builder
    fold.WriteString("const GO_SIMPLE_FOLD: &[(i32,i32,i32)] = &[\n")
    for _,r:=range ranges{fmt.Fprintf(&fold,"(%d,%d,%d),\n",r.lo,r.hi,r.delta)}
    fold.WriteString("];\n")
    return lower+fold.String()
}

func authenticateTypedIRStringCaseSource(p *IRProgram,actual,checked *types.Package,info *types.Info,files []*ast.File,
    unicodePkg,utf8Pkg *types.Package,root string,equalFold,toLower bool)(typedIRStringCaseSource,error){
    var result typedIRStringCaseSource
    fail:=func(reason string)(typedIRStringCaseSource,error){return typedIRStringCaseSource{},fmt.Errorf("stock strings case source: %s",reason)}
    if p==nil||p.StockProfile==nil||actual==nil||checked==nil||info==nil||unicodePkg==nil||utf8Pkg==nil||
        unicodePkg.Path()!="unicode"||utf8Pkg.Path()!="unicode/utf8"||!equalFold&&!toLower||
        runtime.Version()!=runeUnicodeGo||unicode.Version!=runeUnicodeVersion{return fail("different checked Go Unicode source or compiler tables")}
    // Unicode's exported ranges are mutable. The admitted program
    // may not directly import their owner or introduce a linker alias.
    // This is not permission to lower arbitrary unicode package use.
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return fail("missing checked caller source")}
        for _,dep:=range pkg.Source.Type.Imports(){if dep.Path()=="unicode"{return fail("direct Unicode package use is outside case projection")}}
        for _,file:=range pkg.Source.Files{for _,group:=range file.Comments{for _,comment:=range group.List{
            text:=strings.Fields(comment.Text)
            if len(text)>0&&text[0]=="//go:linkname"{return fail("linker alias outside case projection")}
        }}}
    }
    spec:=typedIRStockInventorySpec{path:"unicode",name:"unicode",sources:map[string]string{}}
    for _,pin:=range runeUnicodeSources{
        name:=filepath.Base(pin.path)
        spec.selected=append(spec.selected,name)
        spec.sources[name]=pin.hash
    }
    meta,err:=typedIRPrivateInitActualStockMetadata(p.StockProfile,"unicode","unicode")
    if err!=nil||len(meta.Imports)+len(meta.ImportMap)!=0{return fail("different selected Unicode dependency roster")}
    inventory,err:=authenticateTypedIRStockInventory(p.StockProfile,spec)
    if err!=nil{return result,err}
    utf8SDK,utf8Inventory,err:=typedIRReadUTF8Profile(p.StockProfile)
    if err!=nil||inventory==nil||utf8Inventory==nil||inventory.root!=root||utf8Inventory.root!=root{return fail("different case and UTF8 selected SDK roots")}

    exactDecl:=func(fn *types.Func)*ast.FuncDecl{
        var found *ast.FuncDecl
        for _,file:=range files{for _,raw:=range file.Decls{
            if d,ok:=raw.(*ast.FuncDecl);ok&&info.Defs[d.Name]==fn{
                if found!=nil||d.Body==nil||d.Recv!=nil{return nil}
                found=d
            }
        }}
        return found
    }
    exactFn:=func(pkg *types.Package,name string,params,results []types.Type)*types.Func{
        fn,_:=pkg.Scope().Lookup(name).(*types.Func)
        if fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg||!irStdSignature(typedIRStockCallableSignature(fn.Type()),false,params,results){return nil}
        return fn
    }
    runeType,num,str:=types.Typ[types.Int32],types.Typ[types.Int],types.Typ[types.String]
    fold:=exactFn(unicodePkg,"SimpleFold",[]types.Type{runeType},[]types.Type{runeType})
    lower:=exactFn(unicodePkg,"ToLower",[]types.Type{runeType},[]types.Type{runeType})
    decode:=exactFn(utf8Pkg,"DecodeRuneInString",[]types.Type{str},[]types.Type{runeType,num})
    runeLen:=exactFn(utf8Pkg,"RuneLen",[]types.Type{runeType},[]types.Type{num})
    if fold==nil||lower==nil||decode==nil||runeLen==nil{return fail("different canonical Unicode/UTF8 operation signatures")}
    runeSelf,runeError,utfMax:=utf8Pkg.Scope().Lookup("RuneSelf"),utf8Pkg.Scope().Lookup("RuneError"),utf8Pkg.Scope().Lookup("UTFMax")
    if runeSelf==nil||runeError==nil||utfMax==nil{return fail("missing canonical UTF8 constants")}
    mapFn,_:=checked.Scope().Lookup("Map").(*types.Func)
    mapper:=types.NewSignatureType(nil,nil,nil,types.NewTuple(types.NewVar(0,nil,"",runeType)),types.NewTuple(types.NewVar(0,nil,"",runeType)),false)
    if mapFn==nil||mapFn.Pkg()!=checked||!irStdSignature(typedIRStockCallableSignature(mapFn.Type()),false,[]types.Type{mapper,str},[]types.Type{str}){return fail("different checked strings.Map dependency")}

    // The public strings files and their exact source bytes were
    // already authenticated and typechecked by the parent owner.
    // Rejoin the selected Unicode dependency occurrences on the
    // checked bodies, including ToLower's function-valued Map.
    census:=func(fn *types.Func,want map[types.Object]int)bool{
        d:=exactDecl(fn)
        if d==nil{return false}
        seen:=map[types.Object]int{}
        valid:=true
        ast.Inspect(d.Body,func(n ast.Node)bool{
            if !valid{return false}
            switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false}
            id,ok:=n.(*ast.Ident);if !ok{return true}
            obj:=info.Uses[id]
            if obj==nil||obj.Pkg()==nil{return true}
            if _,ok:=obj.(*types.PkgName);ok{return true}
            if obj.Pkg()==unicodePkg||obj.Pkg()==utf8Pkg||obj==mapFn{
                if want[obj]==0{valid=false;return false}
                seen[obj]++
            }
            return true
        })
        if !valid||len(seen)!=len(want){return false}
        for obj,n:=range want{if seen[obj]!=n{return false}}
        return true
    }
    for _,row:=range []struct{name string;enabled bool;want map[types.Object]int}{
        {"EqualFold",equalFold,map[types.Object]int{fold:2,decode:1,runeSelf:2}},
        {"ToLower",toLower,map[types.Object]int{lower:1,mapFn:1,runeSelf:1}},
    }{
        if !row.enabled{continue}
        src,_:=checked.Scope().Lookup(row.name).(*types.Func)
        ext,_:=actual.Scope().Lookup(row.name).(*types.Func)
        if !typedIRStringCaseSignature(src)||!typedIRStringCaseSignature(ext)||ext.Pkg()!=actual||
            !types.Identical(src.Type(),ext.Type())||!census(src,row.want){return fail("different selected checked "+row.name+" source")}
    }
    if toLower&&!census(mapFn,map[types.Object]int{runeError:2,decode:1,runeLen:1,utfMax:1,runeSelf:1}){return fail("different selected checked Map source")}
    result=typedIRStringCaseSource{equalFold:equalFold,toLower:toLower,unicodeInventory:*inventory,
        utf8:utf8SDK,utf8Inventory:*utf8Inventory,tables:sha256.Sum256([]byte(typedIRStringCaseData()))}
    return result,nil
}

func(s *typedIRStringIndexProvider) caseOrigin(fn *types.Func)bool{
    return s!=nil&&fn!=nil&&(fn==s.equalFold||fn==s.toLower)
}

func(s *typedIRStringIndexProvider) checkCaseArguments(site *typedIRCheckedExternalFunctionSite)error{
    i:=site.instruction
    if !s.caseOrigin(site.origin)||!typedIRStringCaseSignature(site.origin){return irUnsupported(i.Span,"different actual strings case origin")}
    sig:=site.origin.Type().(*types.Signature)
    if len(i.Inputs)!=sig.Params().Len()||len(site.expression.Args)!=sig.Params().Len()||len(i.Results)>1||
        !types.Identical(site.source.Info.TypeOf(site.expression),sig.Results().At(0).Type()){return irUnsupported(i.Span,"different actual strings case argument roster")}
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing strings case scalar producer census")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        want:=types.Typ[types.String]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,want,0,&budget,&last){
            return irUnsupported(i.Span,"different checked strings case sampled argument source/order")
        }
    }
    return nil
}

func typedIRStringCaseRustABI(fn *types.Func)(string,string,int){
    if fn!=nil&&fn.Name()=="EqualFold"{return "equal_fold","bool",2}
    if fn!=nil&&fn.Name()=="ToLower"{return "to_lower","Vec<u8>",1}
    return "","",0
}
func typedIRStringCaseExpression(fn *types.Func,args []string)string{
    name,_,_:=typedIRStringCaseRustABI(fn)
    values:=make([]string,len(args))
    for j,arg:=range args{values[j]="&("+arg+")"}
    return "crate::go_native_string_case::"+name+"("+strings.Join(values,", ")+")"
}
func typedIRStringCaseReferenceInstruction(e irRustEmitter,i IRInstr,site *typedIRCheckedExternalFunctionReferenceSite)(string,bool,error){
    _,result,arity:=typedIRStringCaseRustABI(site.origin)
    t,ok,err:=e.callableSignature(site.typ)
    if err!=nil{return "",true,err}
    if !ok||arity==0||len(t.Params)!=arity||len(t.Results)!=1||t.Variadic{return "",true,irUnsupported(i.Span,"different strings case callable ABI")}
    for _,id:=range t.Params{
        ty,err:=e.rustType(id);if err!=nil{return "",true,err}
        if ty!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different strings case callable argument")}
    }
    ty,err:=e.rustType(t.Results[0]);if err!=nil{return "",true,err}
    if ty!=result{return "",true,irUnsupported(i.Span,"different strings case callable result")}
    args,pattern,err:=e.callableClosureArgs(t)
    if err!=nil{return "",true,err}
    if len(args)!=arity{return "",true,irUnsupported(i.Span,"different strings case callable sample roster")}
    code,err:=e.callableAssign(i,"crate::go_callable::Func::direct(|"+pattern+"| "+typedIRStringCaseExpression(site.origin,args)+")")
    return code,true,err
}
func typedIRStringCaseInstruction(e irRustEmitter,i IRInstr,fn *types.Func)(string,bool,error){
    _,result,arity:=typedIRStringCaseRustABI(fn)
    if arity==0||len(i.Inputs)!=arity||len(i.Results)>1{return "",true,irUnsupported(i.Span,"different strings case direct ABI")}
    args:=make([]string,arity)
    for j,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        ty,err:=e.rustType(t);if err!=nil{return "",true,err}
        if ty!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different strings case raw argument")}
        args[j]=e.value(v)
    }
    expr:=typedIRStringCaseExpression(fn,args)
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
    ty,err:=e.rustType(t);if err!=nil{return "",true,err}
    if ty!=result{return "",true,irUnsupported(i.Span,"different strings case direct result")}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}

func(s *typedIRStringIndexProvider) caseAsset()([]byte,error){
    if s==nil||s.source==nil||!s.sealed||s.equalFold==nil&&s.toLower==nil{return nil,fmt.Errorf("missing sealed stock strings case owner")}
    data:=typedIRStringCaseData()
    if sha256.Sum256([]byte(data))!=s.source.caseSource.tables{return nil,fmt.Errorf("changed prepared stock Unicode case tables")}
    return []byte(data+typedIRStringCaseRust),nil
}

const typedIRStringCaseRust = `
fn map_rune(table: &[(i32,i32,i32)], rune: i32) -> i32 {
    let at = table.partition_point(|&(_,hi,_)| hi < rune);
    if let Some(&(lo,_,delta)) = table.get(at) {
        if lo <= rune { return rune + delta; }
    }
    rune
}

pub(crate) fn equal_fold(mut s: &[u8], mut t: &[u8]) -> bool {
    while !s.is_empty() && !t.is_empty() {
        let (a,aw) = crate::go_string_range::raw_rune(s);
        let (b,bw) = crate::go_string_range::raw_rune(t);
        if a != b {
            let (lo,hi) = if a < b { (a,b) } else { (b,a) };
            let mut r = map_rune(GO_SIMPLE_FOLD,lo);
            while r != lo && r < hi { r = map_rune(GO_SIMPLE_FOLD,r); }
            if r != hi { return false; }
        }
        s = &s[aw..]; t = &t[bw..];
    }
    s.is_empty() && t.is_empty()
}

pub(crate) fn to_lower(mut s: &[u8]) -> Vec<u8> {
    let mut out = Vec::with_capacity(s.len());
    while !s.is_empty() {
        let (r,width) = crate::go_string_range::raw_rune(s);
        let mapped = map_rune(GO_SIMPLE_LOWER,r);
        if mapped == r && !(r == 0xfffd && width == 1) {
            out.extend_from_slice(&s[..width]);
        } else {
            let ch = char::from_u32(mapped as u32).expect("Go Unicode simple lowercase scalar");
            out.extend_from_slice(ch.encode_utf8(&mut [0;4]).as_bytes());
        }
        s = &s[width..];
    }
    out
}
`
