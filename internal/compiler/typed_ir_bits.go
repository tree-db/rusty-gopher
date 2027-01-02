package compiler

// Generic math/bits native provider for total integer bit counts,
// permutations and rotations at their predeclared widths. No application, source
// shape, function-name-at-call-site, or fixture admission. This descriptor
// is held independently of the generic standard-provider registry.

import (
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
)

type typedIRBitsSourceProfile struct {
    dir string
}

// Select the actual stock Go package from the same go list metadata that
// supplies the checker's authoritative export. Both the function bodies
// and the private constant/startup tables must be the pinned stock ones.
func authenticateTypedIRBitsSource(goVersion,goRoot string,m GoPackage)(*typedIRBitsSourceProfile,error){
    if goVersion!="go1.26.3"||!m.Standard||!m.Goroot||m.ImportPath!="math/bits"||!filepath.IsAbs(goRoot)||!filepath.IsAbs(m.Dir){
        return nil,fmt.Errorf("math/bits requires the selected stock Go 1.26.3 package")
    }
    root,err:=filepath.EvalSymlinks(goRoot)
    if err!=nil{return nil,err}
    dir:=filepath.Join(root,"src","math","bits")
    selected,err:=filepath.EvalSymlinks(m.Dir)
    if err!=nil{return nil,err}
    if selected!=dir||len(m.GoFiles)!=3||len(m.CgoFiles)+len(m.SFiles)+len(m.CFiles)+len(m.CXXFiles)+len(m.MFiles)+len(m.FFiles)+len(m.SwigFiles)+len(m.SwigCXXFiles)+len(m.SysoFiles)+len(m.EmbedFiles)+len(m.EmbedPatterns)!=0{
        return nil,fmt.Errorf("math/bits selected source layout differs from pinned stock")
    }
    pins:=map[string]string{
        "bits.go":"694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2",
        "bits_tables.go":"c4cb4a05dab6d395d9d51720893a42f0a9d1cdf8a0c2383d87268e49acb73f7f",
        "bits_errors.go":"1341283973609b16798176456337e3a0cbff9bfb32f79673a45197223471d7c6",
    }
    for _,name:=range m.GoFiles{
        digest,ok:=pins[name]
        if !ok{return nil,fmt.Errorf("math/bits unexpected selected Go source: %s",name)}
        path:=filepath.Join(dir,name)
        info,err:=os.Lstat(path)
        if err!=nil{return nil,err}
        if !info.Mode().IsRegular(){return nil,fmt.Errorf("math/bits source is not a regular file: %s",name)}
        data,err:=os.ReadFile(path)
        if err!=nil{return nil,err}
        if fmt.Sprintf("%x",sha256.Sum256(data))!=digest{return nil,fmt.Errorf("math/bits source digest mismatch: %s",name)}
        delete(pins,name)
    }
    if len(pins)!=0{return nil,fmt.Errorf("math/bits incomplete stock source")}
    return &typedIRBitsSourceProfile{dir:dir},nil
}

type typedIRBitsIntrinsic struct {
    method string
    kind types.BasicKind
}

// These descriptors use exact predeclared signature identities. Counts
// return Go int; bit permutations, rotations and wide arithmetic preserve the input type.
func (i typedIRBitsIntrinsic) resultKind() types.BasicKind {
    switch i.method {
    case "reverse_bits","swap_bytes","rotate_left","wide_add","wide_sub","wide_mul","wide_div":return i.kind
    }
    return types.Int
}
func (i typedIRBitsIntrinsic) paramCount() int {
    switch i.method{
    case "rotate_left","wide_mul":return 2
    case "wide_add","wide_sub","wide_div":return 3
    }
    return 1
}
func (i typedIRBitsIntrinsic) resultCount() int {
    switch i.method{
    case "wide_add","wide_sub","wide_mul","wide_div":return 2
    }
    return 1
}
func (i typedIRBitsIntrinsic) parameterKind(position int) types.BasicKind {
    if i.method=="rotate_left"&&position==1{return types.Int}
    return i.kind
}

func typedIRBitsSignature(fn *types.Func)(typedIRBitsIntrinsic,bool,error){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="math/bits"||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
        return typedIRBitsIntrinsic{},false,nil
    }
    var intrinsic typedIRBitsIntrinsic
    switch fn.Name(){
    case "OnesCount":intrinsic=typedIRBitsIntrinsic{"count_ones",types.Uint}
    case "OnesCount8":intrinsic=typedIRBitsIntrinsic{"count_ones",types.Uint8}
    case "OnesCount16":intrinsic=typedIRBitsIntrinsic{"count_ones",types.Uint16}
    case "OnesCount32":intrinsic=typedIRBitsIntrinsic{"count_ones",types.Uint32}
    case "OnesCount64":intrinsic=typedIRBitsIntrinsic{"count_ones",types.Uint64}
    case "TrailingZeros":intrinsic=typedIRBitsIntrinsic{"trailing_zeros",types.Uint}
    case "TrailingZeros8":intrinsic=typedIRBitsIntrinsic{"trailing_zeros",types.Uint8}
    case "TrailingZeros16":intrinsic=typedIRBitsIntrinsic{"trailing_zeros",types.Uint16}
    case "TrailingZeros32":intrinsic=typedIRBitsIntrinsic{"trailing_zeros",types.Uint32}
    case "TrailingZeros64":intrinsic=typedIRBitsIntrinsic{"trailing_zeros",types.Uint64}
    case "Len":intrinsic=typedIRBitsIntrinsic{"bit_length",types.Uint}
    case "Len8":intrinsic=typedIRBitsIntrinsic{"bit_length",types.Uint8}
    case "Len16":intrinsic=typedIRBitsIntrinsic{"bit_length",types.Uint16}
    case "Len32":intrinsic=typedIRBitsIntrinsic{"bit_length",types.Uint32}
    case "Len64":intrinsic=typedIRBitsIntrinsic{"bit_length",types.Uint64}
    case "LeadingZeros":intrinsic=typedIRBitsIntrinsic{"leading_zeros",types.Uint}
    case "LeadingZeros8":intrinsic=typedIRBitsIntrinsic{"leading_zeros",types.Uint8}
    case "LeadingZeros16":intrinsic=typedIRBitsIntrinsic{"leading_zeros",types.Uint16}
    case "LeadingZeros32":intrinsic=typedIRBitsIntrinsic{"leading_zeros",types.Uint32}
    case "LeadingZeros64":intrinsic=typedIRBitsIntrinsic{"leading_zeros",types.Uint64}
    case "Reverse":intrinsic=typedIRBitsIntrinsic{"reverse_bits",types.Uint}
    case "Reverse8":intrinsic=typedIRBitsIntrinsic{"reverse_bits",types.Uint8}
    case "Reverse16":intrinsic=typedIRBitsIntrinsic{"reverse_bits",types.Uint16}
    case "Reverse32":intrinsic=typedIRBitsIntrinsic{"reverse_bits",types.Uint32}
    case "Reverse64":intrinsic=typedIRBitsIntrinsic{"reverse_bits",types.Uint64}
    case "ReverseBytes":intrinsic=typedIRBitsIntrinsic{"swap_bytes",types.Uint}
    case "ReverseBytes16":intrinsic=typedIRBitsIntrinsic{"swap_bytes",types.Uint16}
    case "ReverseBytes32":intrinsic=typedIRBitsIntrinsic{"swap_bytes",types.Uint32}
    case "ReverseBytes64":intrinsic=typedIRBitsIntrinsic{"swap_bytes",types.Uint64}
    case "RotateLeft":intrinsic=typedIRBitsIntrinsic{"rotate_left",types.Uint}
    case "RotateLeft8":intrinsic=typedIRBitsIntrinsic{"rotate_left",types.Uint8}
    case "RotateLeft16":intrinsic=typedIRBitsIntrinsic{"rotate_left",types.Uint16}
    case "RotateLeft32":intrinsic=typedIRBitsIntrinsic{"rotate_left",types.Uint32}
    case "RotateLeft64":intrinsic=typedIRBitsIntrinsic{"rotate_left",types.Uint64}
    case "Add":intrinsic=typedIRBitsIntrinsic{"wide_add",types.Uint}
    case "Add32":intrinsic=typedIRBitsIntrinsic{"wide_add",types.Uint32}
    case "Add64":intrinsic=typedIRBitsIntrinsic{"wide_add",types.Uint64}
    case "Sub":intrinsic=typedIRBitsIntrinsic{"wide_sub",types.Uint}
    case "Sub32":intrinsic=typedIRBitsIntrinsic{"wide_sub",types.Uint32}
    case "Sub64":intrinsic=typedIRBitsIntrinsic{"wide_sub",types.Uint64}
    case "Mul":intrinsic=typedIRBitsIntrinsic{"wide_mul",types.Uint}
    case "Mul32":intrinsic=typedIRBitsIntrinsic{"wide_mul",types.Uint32}
    case "Mul64":intrinsic=typedIRBitsIntrinsic{"wide_mul",types.Uint64}
    case "Div64":intrinsic=typedIRBitsIntrinsic{"wide_div",types.Uint64}
    default:return typedIRBitsIntrinsic{},false,nil
    }
    sig,ok:=fn.Type().(*types.Signature)
    badSignature:=func()(typedIRBitsIntrinsic,bool,error){
        return intrinsic,true,fmt.Errorf("math/bits canonical signature differs: %s",fn.Name())
    }
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=intrinsic.paramCount()||
        sig.Results().Len()!=intrinsic.resultCount()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0{
        return badSignature()
    }
    for n:=0;n<sig.Params().Len();n++{
        if !types.Identical(sig.Params().At(n).Type(),types.Typ[intrinsic.parameterKind(n)]){return badSignature()}
    }
    for n:=0;n<sig.Results().Len();n++{
        if !types.Identical(sig.Results().At(n).Type(),types.Typ[intrinsic.resultKind()]){return badSignature()}
    }
    return intrinsic,true,nil
}

type typedIRBitsProvider struct {
    program *IRProgram
    stock *types.Package
    owners map[*types.Package]bool // only direct actual import owners with supported IR uses
    profile *typedIRBitsSourceProfile
}

func (q *typedIRBitsProvider) symbol(id IRSymbolID)types.Object{
    if id==0||int(id)>=len(q.program.Symbols){return nil}
    return q.program.Symbols[id].Object
}

func(q *typedIRBitsProvider) matchesValue(f *IRFunction,id IRValueID,want types.Type)bool{
    if id==0||int(id)>=len(f.Values){return false}
    t:=f.Values[id].Type
    return t!=0&&int(t)<len(q.program.Types)&&q.program.Types[t].Go!=nil&&types.Identical(q.program.Types[t].Go,want)
}

func(q *typedIRBitsProvider) checkCall(f *IRFunction,i IRInstr)(typedIRBitsIntrinsic,error){
    obj,_:=q.symbol(i.Symbol).(*types.Func)
    intrinsic,ok,err:=typedIRBitsSignature(obj)
    if err!=nil{return intrinsic,err}
    if !ok||obj.Pkg()!=q.stock||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.Closure!=0||i.Spread||i.Ellipsis||len(i.FieldPath)!=0||len(i.Places)!=0||
        len(i.Inputs)!=intrinsic.paramCount()||len(i.Results)!=0&&len(i.Results)!=intrinsic.resultCount()||
        i.Type==0||int(i.Type)>=len(q.program.Types)||!types.Identical(q.program.Types[i.Type].Go,obj.Type()){
        return intrinsic,irUnsupported(i.Span,"unsupported or mismatched canonical math/bits operation")
    }
    for n,v:=range i.Inputs{
        if !q.matchesValue(f,v,types.Typ[intrinsic.parameterKind(n)]){
            return intrinsic,irUnsupported(i.Span,"canonical math/bits input differs from checked signature")
        }
    }
    seen:=map[IRValueID]bool{}
    for _,v:=range i.Results{
        if seen[v]||!q.matchesValue(f,v,types.Typ[intrinsic.resultKind()]){
            return intrinsic,irUnsupported(i.Span,"canonical math/bits result differs from checked signature")
        }
        seen[v]=true
    }
    if intrinsic.method=="wide_div"&&!q.provesWideDiv64Domain(f,i){
        return intrinsic,irUnsupported(i.Span,"canonical math/bits Div64 requires a checked high dividend below its divisor")
    }
    return intrinsic,nil
}

// Prepare after complete concrete reachability and before publishing
// Rust. Only actual direct supported calls may claim this stock package's
// initialization; unknown functions, retained values and state uses
// explicitly fail rather than being hidden by an import-level permission.
func prepareTypedIRBitsProvider(p *IRProgram,profile *typedIRBitsSourceProfile)(*typedIRBitsProvider,error){
    if p==nil||len(p.Packages)==0{return nil,fmt.Errorf("missing typed IR program")}
    q:=&typedIRBitsProvider{program:p,owners:map[*types.Package]bool{},profile:profile}
    imported:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual typed source package")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="math/bits"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{continue}
            if q.stock!=nil&&q.stock!=dep{return nil,fmt.Errorf("duplicate actual stock math/bits identities")}
            q.stock=dep
            imported[pkg.Source.Type]=true
        }
    }
    if q.stock==nil{return q,nil}
    if profile==nil||profile.dir==""||(p.IntBits!=32&&p.IntBits!=64)||p.GoSizes==nil||
        p.GoSizes.Sizeof(types.Typ[types.Int])!=int64(p.IntBits/8)||p.GoSizes.Sizeof(types.Typ[types.Uint])!=int64(p.IntBits/8){
        return nil,fmt.Errorf("math/bits needs verified stock source and Go word width")
    }
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil{return nil,fmt.Errorf("math/bits use lacks source owner")}
        for _,place:=range f.Places[1:]{
            if obj:=q.symbol(place.Symbol);obj!=nil&&obj.Pkg()==q.stock{
                return nil,irUnsupported(place.Span,"math/bits state use is not a supported direct scalar call")
            }
        }
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            obj:=q.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=q.stock{continue}
            if !imported[source.Type]{return nil,irUnsupported(i.Span,"math/bits call lacks actual stock source import")}
            if _,err:=q.checkCall(f,i);err!=nil{return nil,err}
            q.owners[source.Type]=true
        }}
    }
    return q,nil
}

func(q *typedIRBitsProvider) ownsStandardImport(source,dep *types.Package)bool{
    return q!=nil&&q.profile!=nil&&q.stock!=nil&&dep==q.stock&&q.owners[source]
}

// Rust's integer primitives count within the *actual input type width*
// and return u32 for counts. Go Len is width minus leading-zero count,
// including Len(0)==0. All count results fit Go int exactly. The bit
// permutations preserve the selected physical unsigned width.
func(q *typedIRBitsProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.program!=e.p||q.stock==nil||e.fn==nil{return "",false,nil}
    obj:=q.symbol(i.Symbol)
    if obj==nil||obj.Pkg()!=q.stock{return "",false,nil}
    source:=q.program.SourcePackage(e.fn.Package)
    if source==nil||!q.ownsStandardImport(source.Type,obj.Pkg()){
        return "",true,irUnsupported(i.Span,"math/bits call has no actual initialized provider owner")
    }
    intrinsic,err:=q.checkCall(e.fn,i)
    if err!=nil{return "",true,err}
    width:=q.program.IntBits
    switch intrinsic.kind{
    case types.Uint8:width=8
    case types.Uint16:width=16
    case types.Uint32:width=32
    case types.Uint64:width=64
    }
    actual,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
    inputRust,err:=e.rustType(actual);if err!=nil{return "",true,err}
    if inputRust!=fmt.Sprintf("u%d",width){return "",true,irUnsupported(i.Span,"math/bits input Rust width differs from checked Go width")}
    expectedResult:=inputRust
    if intrinsic.resultKind()==types.Int{expectedResult=fmt.Sprintf("i%d",q.program.IntBits)}
    for _,id:=range i.Results{
        result,err:=e.valueType(id);if err!=nil{return "",true,err}
        resultRust,err:=e.rustType(result);if err!=nil{return "",true,err}
        if resultRust!=expectedResult{return "",true,irUnsupported(i.Span,"math/bits result Rust type differs from checked Go width")}
    }
    var expression string
    switch intrinsic.method {
    case "bit_length":
        // The selected unsigned Rust type was checked against the
        // actual Go width above. leading_zeros is exactly that width
        // for zero, so the subtraction is total and cannot underflow.
        expression=fmt.Sprintf("((%du32 - %s.leading_zeros()) as i%d)",width,e.value(i.Inputs[0]),q.program.IntBits)
    case "count_ones","leading_zeros","trailing_zeros":
        expression=fmt.Sprintf("(%s.%s() as i%d)",e.value(i.Inputs[0]),intrinsic.method,q.program.IntBits)
    case "reverse_bits","swap_bytes":
        expression=fmt.Sprintf("%s.%s()",e.value(i.Inputs[0]),intrinsic.method)
    case "rotate_left":
        count,err:=e.valueType(i.Inputs[1]);if err!=nil{return "",true,err}
        countRust,err:=e.rustType(count);if err!=nil{return "",true,err}
        if countRust!=fmt.Sprintf("i%d",q.program.IntBits){return "",true,irUnsupported(i.Span,"math/bits rotate count Rust type differs from Go int")}
        // Go uses uint(k)&(width-1), including negative or huge signed
        // counts. All selected widths (8,16,32,64) divide 2^32, so
        // truncation to Rust's u32 rotate count preserves that residue.
        expression=fmt.Sprintf("%s.rotate_left(%s as u32)",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    case "wide_add","wide_sub","wide_mul","wide_div":
        if width!=32&&width!=64{return "",true,irUnsupported(i.Span,"math/bits wide arithmetic requires a concrete 32/64-bit unsigned width")}
        for _,id:=range i.Inputs[1:]{
            actual,err:=e.valueType(id);if err!=nil{return "",true,err}
            rust,err:=e.rustType(actual);if err!=nil{return "",true,err}
            if rust!=inputRust{return "",true,irUnsupported(i.Span,"math/bits wide input Rust type differs from checked Go width")}
        }
        x,y:=e.value(i.Inputs[0]),e.value(i.Inputs[1])
        if intrinsic.method=="wide_div"{
            // The checked high<divisor domain guarantees a nonzero divisor
            // and a quotient fitting uint64. The exact u128 dividend is
            // formed once, then quotient and remainder are staged together.
            if width!=64{return "",true,irUnsupported(i.Span,"canonical Div64 requires uint64 width")}
            expression=fmt.Sprintf("{ let __rg_dividend = ((%s as u128) << 64) | (%s as u128); let __rg_divisor = %s as u128; ((__rg_dividend / __rg_divisor) as u64, (__rg_dividend %% __rg_divisor) as u64) }",x,y,e.value(i.Inputs[2]))
        }else if intrinsic.method=="wide_mul"{
            // The full product of two w-bit integers fits 2w bits.
            // Wrapping at the widened type is therefore exact and avoids
            // an unnecessary debug overflow check on this operation.
            wide:=fmt.Sprintf("u%d",2*width)
            expression=fmt.Sprintf("{ let __rg_product = (%s as %s).wrapping_mul(%s as %s); ((__rg_product >> %d) as %s, __rg_product as %s) }",x,wide,y,wide,width,inputRust,inputRust)
        }else{
            // Go documents carry/borrow inputs as 0 or 1. For that
            // domain the two overflowing operations' flags combine by
            // eager boolean OR; their sum is at most one. Outside that documented
            // domain no Go behavior is promised by this mapping.
            op:="overflowing_add"
            if intrinsic.method=="wide_sub"{op="overflowing_sub"}
            expression=fmt.Sprintf("{ let (__rg_partial, __rg_first) = %s.%s(%s); let (__rg_result, __rg_second) = __rg_partial.%s(%s); (__rg_result, ((__rg_first | __rg_second) as %s)) }",x,op,y,op,e.value(i.Inputs[2]),inputRust)
        }
    default:return "",true,irUnsupported(i.Span,"unsupported math/bits scalar operation")
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    if intrinsic.resultCount()==2{
        // Stage both returned values before assigning any result slot.
        return fmt.Sprintf("{ let (__rg_first_result, __rg_second_result) = %s; %s = __rg_first_result; %s = __rg_second_result; }\n",expression,e.value(i.Results[0]),e.value(i.Results[1])),true,nil
    }
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}
