package compiler

// Generic direct native stock encoding/binary.Uvarint and Varint, and
// PutUvarint only on an independently proved sufficient sampled slice
// or exact checked whole-formal length guard, and AppendUvarint only
// under a checked immutable whole-formal spare-capacity guard.
// The same binary source authenticator owns these exact sites, not
// arbitrary other binary functions or mutating/streaming varint APIs.

import (
    "fmt"
    "go/types"
    "os"
    "path/filepath"
)

type typedIRVarintSourceProfile struct {
    root, dir string
}

// Reuse the single stock binary pin set (including both endian files
// and varint.go). Also require the actual selected linux/amd64 metadata
// from the same Go loader and regular physical source files. This
// proves the direct receiverless functions, not a package-wide permit.
func authenticateTypedIRVarintSource(profile *typedIRStockProfile)(*typedIRVarintSourceProfile,error){
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){
        return nil,fmt.Errorf("binary varint requires the selected stock Go 1.26.3 linux/amd64 package")
    }
    pkg,ok:=profile.packages["encoding/binary"]
    if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!="encoding/binary"||!filepath.IsAbs(pkg.Dir){
        return nil,fmt.Errorf("missing actual stock binary varint metadata")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return nil,err}
    dir:=filepath.Join(root,"src","encoding","binary")
    selected,err:=filepath.EvalSymlinks(pkg.Dir)
    if err!=nil{return nil,err}
    if selected!=dir||len(pkg.GoFiles)!=3||
        len(pkg.CgoFiles)+len(pkg.SFiles)+len(pkg.CFiles)+len(pkg.CXXFiles)+len(pkg.MFiles)+len(pkg.FFiles)+
        len(pkg.SwigFiles)+len(pkg.SwigCXXFiles)+len(pkg.SysoFiles)+len(pkg.EmbedFiles)+len(pkg.EmbedPatterns)!=0{
        return nil,fmt.Errorf("binary varint selected source layout differs from pinned stock")
    }
    want:=map[string]bool{"binary.go":true,"native_endian_little.go":true,"varint.go":true}
    for _,name:=range pkg.GoFiles{
        if !want[name]{return nil,fmt.Errorf("unexpected selected stock binary file: %s",name)}
        delete(want,name)
    }
    if len(want)!=0{return nil,fmt.Errorf("incomplete selected stock binary source")}
    for _,name:=range []string{"binary.go","native_endian_big.go","native_endian_little.go","varint.go"}{
        info,err:=os.Lstat(filepath.Join(dir,name))
        if err!=nil{return nil,err}
        if !info.Mode().IsRegular(){return nil,fmt.Errorf("stock binary source is not regular: %s",name)}
    }
    if err=typedIREndianStockProfile(profile);err!=nil{return nil,err}
    return &typedIRVarintSourceProfile{root:root,dir:dir},nil
}

type typedIRVarintOperation struct {
    signed bool
    put bool
    appendU bool
    value types.Type
}

// Check the actual stock package-level declaration, independent of any
// receiver metadata retained by the canonical callable interner.
func typedIRVarintSignature(fn *types.Func)(typedIRVarintOperation,bool,error){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="encoding/binary"||
        fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
        return typedIRVarintOperation{},false,nil
    }
    var op typedIRVarintOperation
    switch fn.Name(){
    case "Uvarint":op.value=types.Typ[types.Uint64]
    case "Varint":op.signed,op.value=true,types.Typ[types.Int64]
    case "PutUvarint":op.put,op.value=true,types.Typ[types.Uint64]
    case "AppendUvarint":op.appendU,op.value=true,types.Typ[types.Uint64]
    default:return op,false,nil
    }
    sig,ok:=fn.Type().(*types.Signature)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0{
        return op,true,fmt.Errorf("canonical binary varint signature differs: %s",fn.Name())
    }
    if op.put{
        if sig.Params().Len()!=2||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),byts)||!types.Identical(sig.Params().At(1).Type(),op.value)||
            !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){
            return op,true,fmt.Errorf("canonical binary PutUvarint signature differs")
        }
    }else if op.appendU{
        if sig.Params().Len()!=2||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),byts)||!types.Identical(sig.Params().At(1).Type(),op.value)||
            !types.Identical(sig.Results().At(0).Type(),byts){
            return op,true,fmt.Errorf("canonical binary AppendUvarint signature differs")
        }
    }else if sig.Params().Len()!=1||sig.Results().Len()!=2||
        !types.Identical(sig.Params().At(0).Type(),byts)||
        !types.Identical(sig.Results().At(0).Type(),op.value)||
        !types.Identical(sig.Results().At(1).Type(),types.Typ[types.Int]){
        return op,true,fmt.Errorf("canonical binary varint signature differs: %s",fn.Name())
    }
    return op,true,nil
}

type typedIRVarintProvider struct {
    program *IRProgram
    stock *types.Package
    profile *typedIRVarintSourceProfile
    owners map[*types.Package]bool
    putIndexes map[*IRFunction]*typedIRPutUvarintFrameIndex
    putGuardOwners map[IRSymbolID]typedIRPutUvarintGuardOwner
    putWidthHelpers map[*IRFunction]*typedIRPutUvarintWidthHelper
    focusedFragment *typedIRFocusedLocalFragment // exact non-startup fixed-array fragment only
}

func(q *typedIRVarintProvider) symbol(id IRSymbolID)types.Object{
    if q==nil||q.program==nil||id==0||int(id)>=len(q.program.Symbols){return nil}
    return q.program.Symbols[id].Object
}

// This selector is deliberately not the whole binary package. Endian
// methods keep their own real owner; other binary calls still need
// separate actual adapters or the existing explicit refusal.
func(q *typedIRVarintProvider) matchesSymbol(id IRSymbolID)bool{
    fn,_:=q.symbol(id).(*types.Func)
    if q==nil||q.stock==nil||fn==nil||fn.Pkg()!=q.stock{return false}
    _,matched,_:=typedIRVarintSignature(fn)
    return matched
}

func(q *typedIRVarintProvider) valueMatches(f *IRFunction,id IRValueID,expected types.Type)bool{
    if f==nil||id==0||int(id)>=len(f.Values){return false}
    t:=f.Values[id].Type
    return t!=0&&int(t)<len(q.program.Types)&&q.program.Types[t].Go!=nil&&types.Identical(q.program.Types[t].Go,expected)
}

func(q *typedIRVarintProvider) checkCall(f *IRFunction,block IRBlockID,index int,i IRInstr)(typedIRVarintOperation,error){
    fn,_:=q.symbol(i.Symbol).(*types.Func)
    op,ok,err:=typedIRVarintSignature(fn)
    if err!=nil{return op,err}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    inputs,results:=1,2
    if op.put||op.appendU{inputs,results=2,1}
    if !ok||fn.Pkg()!=q.stock||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.Closure!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||
        len(i.Inputs)!=inputs||(len(i.Results)!=0&&len(i.Results)!=results)||
        i.Type==0||int(i.Type)>=len(q.program.Types)||q.program.Types[i.Type].Go==nil||
        !q.valueMatches(f,i.Inputs[0],byts){
        return op,irUnsupported(i.Span,"unsupported or mismatched canonical binary varint call")
    }
    declaration,callable:=typedIRStockFunctionSignatures(fn,q.program.Types[i.Type].Go)
    if declaration==nil||callable==nil||!types.Identical(declaration,callable){
        return op,irUnsupported(i.Span,"canonical binary varint callable signature differs")
    }
    if q.focusedFragment!=nil&&(!op.put||!q.focusedFragment.matches(q.program,f,block,index,i)){
        return op,irUnsupported(i.Span,"different exact private fixed-array fragment operation")
    }
    if op.appendU{
        if len(i.Results)!=1||!q.valueMatches(f,i.Inputs[1],op.value)||!q.valueMatches(f,i.Results[0],byts){
            return op,irUnsupported(i.Span,"canonical binary AppendUvarint scalar argument or result differs")
        }
        if !q.appendSufficientGuard(f,block,index,i,fn){
            return op,irUnsupported(i.Span,"canonical binary AppendUvarint requires a proved exact immutable whole-formal spare-capacity guard")
        }
        return op,nil
    }
    if op.put{
        if !q.valueMatches(f,i.Inputs[1],op.value)||
            len(i.Results)==1&&!q.valueMatches(f,i.Results[0],types.Typ[types.Int]){
            return op,irUnsupported(i.Span,"canonical binary PutUvarint scalar argument or result differs")
        }
        sufficient:=false
        if q.focusedFragment!=nil{
            sufficient=q.focusedFragment.matches(q.program,f,block,index,i)&&q.putSufficientLocalArray(f,block,index,i,fn)
        }else{
            sufficient=q.putSufficientView(f,block,index,i,fn)||q.putSufficientGuard(f,block,index,i,fn)||
                q.putSufficientLocalArray(f,block,index,i,fn)
        }
        if !sufficient{
            return op,irUnsupported(i.Span,"canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard")
        }
        return op,nil
    }
    if len(i.Results)==2&&(!q.valueMatches(f,i.Results[0],op.value)||
        !q.valueMatches(f,i.Results[1],types.Typ[types.Int])){
        return op,irUnsupported(i.Span,"canonical binary varint result tuple differs")
    }
    return op,nil
}

// Prepare the actual direct sites after complete concrete reachability.
// Authenticate only if one of these canonical functions is actually
// used, so the existing endian-only programs keep their former profile
// and no import-only grant is introduced. The common registry verifies
// each site's actual bound external graph instance as well.
func prepareTypedIRVarintProvider(p *IRProgram,profile *typedIRStockProfile)(*typedIRVarintProvider,error){
    return prepareTypedIRVarintProviderWithFocusedFragment(p,profile,nil)
}
func prepareTypedIRVarintProviderWithFocusedFragment(p *IRProgram,profile *typedIRStockProfile,focus *typedIRFocusedLocalFragment)(*typedIRVarintProvider,error){
    if p==nil||len(p.Packages)==0{return nil,fmt.Errorf("missing actual varint typed IR program")}
    if focus!=nil&&!focus.matches(p,focus.function,focus.block,focus.index,focus.call){
        return nil,fmt.Errorf("different exact private fixed-array fragment provider owner")
    }
    q:=&typedIRVarintProvider{program:p,owners:map[*types.Package]bool{},putIndexes:map[*IRFunction]*typedIRPutUvarintFrameIndex{},focusedFragment:focus}
    imported:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual source package")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="encoding/binary"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{continue}
            if q.stock!=nil&&q.stock!=dep{return nil,fmt.Errorf("duplicate actual stock binary identities")}
            q.stock=dep
            imported[pkg.Source.Type]=true
        }
    }
    if q.stock==nil{return q,nil}
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil{return nil,fmt.Errorf("varint use lacks actual source owner")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if !q.matchesSymbol(i.Symbol){continue}
            if !imported[source.Type]{return nil,irUnsupported(i.Span,"binary varint lacks its actual caller's stock import")}
            fn,_:=q.symbol(i.Symbol).(*types.Func)
            op,_,err:=typedIRVarintSignature(fn)
            if err!=nil{return nil,err}
            if (op.put||op.appendU)&&i.Op==IRCall&&q.putIndexes[f]==nil{
                frame,err:=q.newPutFrameIndex(f,fn)
                if err!=nil{
                    if op.appendU{return nil,irUnsupported(i.Span,"canonical binary AppendUvarint requires a proved exact immutable whole-formal spare-capacity guard")}
                    return nil,irUnsupported(i.Span,err.Error())
                }
                q.putIndexes[f]=frame
            }
            if _,err:=q.checkCall(f,block.ID,index,i);err!=nil{return nil,err}
            if q.profile==nil{
                if profile==nil||profile!=p.StockProfile||p.IntBits!=64{
                    return nil,fmt.Errorf("binary varint needs the actual pinned linux/amd64 source and Go int width")
                }
                var err error
                q.profile,err=authenticateTypedIRVarintSource(profile)
                if err!=nil{return nil,err}
            }
            q.owners[source.Type]=true
        }}
    }
    return q,nil
}

func(q *typedIRVarintProvider) ownsStandardImport(source,dep *types.Package)bool{
    return q!=nil&&q.profile!=nil&&q.stock!=nil&&dep==q.stock&&q.owners[source]
}

// Render the stock total byte-slice result. Use one sampled live slice
// descriptor, no full backing copy, no pointer cast, no reader, no
// capacity changes. The loop considers at most the actual Go 64-bit
// varint bound plus its one overflow-detection byte. The shift is
// executed only for indices 0..9 (0..63 bits). Keep value/status together
// and decode signed zigzag only after obtaining that pair.
//
// The zero/negative status cases are part of this total API and are
// implemented, not evidence from a malformed/fault workload. The
// selected ordinary qualification must not broaden into those workloads.
func(q *typedIRVarintProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.program!=e.p||q.stock==nil||e.fn==nil||!q.matchesSymbol(i.Symbol){return "",false,nil}
    source:=q.program.SourcePackage(e.fn.Package)
    if source==nil||!q.ownsStandardImport(source.Type,q.stock){
        return "",true,irUnsupported(i.Span,"binary varint has no actual initialized provider owner")
    }
    op,err:=q.checkCall(e.fn,e.block,e.instructionIndex,i)
    if err!=nil{return "",true,err}
    input,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
    rust,err:=e.rustType(input);if err!=nil{return "",true,err}
    if rust!="crate::go_memory::Slice<u8>"{return "",true,irUnsupported(i.Span,"binary varint input differs from actual byte slice representation")}
    if op.appendU{
        scalar,err:=e.valueType(i.Inputs[1]);if err!=nil{return "",true,err}
        rt,err:=e.rustType(scalar);if err!=nil{return "",true,err}
        result,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        resultRust,err:=e.rustType(result);if err!=nil{return "",true,err}
        if rt!="u64"||resultRust!="crate::go_memory::Slice<u8>"{
            return "",true,irUnsupported(i.Span,"binary AppendUvarint scalar or result Rust type differs")
        }
        // The exact checked guard proves room for every one of at
        // most ten original stock byte appends. Clone only the header;
        // append_values writes the existing backing in order and
        // extends only the returned descriptor, never its capacity.
        expression:=fmt.Sprintf("{ let mut __rg_append_varint_buf = (%s).clone(); let mut __rg_append_varint_x = %s; while __rg_append_varint_x >= 0x80u64 { __rg_append_varint_buf = __rg_append_varint_buf.append_values(vec![(__rg_append_varint_x as u8) | 0x80u8], |_, _| panic!(\"checked ordinary no-growth append proof reached growth\")); __rg_append_varint_x >>= 7; } __rg_append_varint_buf.append_values(vec![__rg_append_varint_x as u8], |_, _| panic!(\"checked ordinary no-growth append proof reached growth\")) }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
        return e.value(i.Results[0])+" = "+expression+";\n",true,nil
    }
    if op.put{
        scalar,err:=e.valueType(i.Inputs[1]);if err!=nil{return "",true,err}
        rt,err:=e.rustType(scalar);if err!=nil{return "",true,err}
        if rt!="u64"{return "",true,irUnsupported(i.Span,"binary PutUvarint scalar Rust type differs")}
        if len(i.Results)==1{
            result,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
            resultRust,err:=e.rustType(result);if err!=nil{return "",true,err}
            if resultRust!="i64"{return "",true,irUnsupported(i.Span,"binary PutUvarint result Rust type differs")}
        }
        // The actual sampled view has independently sufficient length.
        // Clone only its header (same live backing/window), then perform
        // the original ordered byte stores. No short-view panic is added.
        expression:=fmt.Sprintf("{ let __rg_put_buf = (%s).clone(); let mut __rg_put_x = %s; let mut __rg_put_i = 0i64; while __rg_put_x >= 0x80u64 { __rg_put_buf.set(__rg_put_i, (__rg_put_x as u8) | 0x80u8); __rg_put_x >>= 7; __rg_put_i += 1; } __rg_put_buf.set(__rg_put_i, __rg_put_x as u8); __rg_put_i + 1 }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
        if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
        return e.value(i.Results[0])+" = "+expression+";\n",true,nil
    }
    if len(i.Results)==2{
        want:=[]string{"u64","i64"};if op.signed{want[0]="i64"}
        for k,id:=range i.Results{
            t,err:=e.valueType(id);if err!=nil{return "",true,err}
            rt,err:=e.rustType(t);if err!=nil{return "",true,err}
            if rt!=want[k]{return "",true,irUnsupported(i.Span,"binary varint result Rust type differs")}
        }
    }
    unsigned:=fmt.Sprintf("{ let __rg_buf = (%s).clone(); let mut __rg_acc = 0u64; let mut __rg_shift = 0u32; let mut __rg_pair = (0u64, 0i64); for __rg_idx in 0..__rg_buf.len().min(11i64) { let __rg_byte = __rg_buf.get(__rg_idx); if __rg_idx == 10 { __rg_pair = (0u64, -(__rg_idx+1)); break; } if __rg_byte < 0x80 { if __rg_idx == 9 && __rg_byte > 1 { __rg_pair = (0u64, -(__rg_idx+1)); } else { __rg_pair = (__rg_acc | (u64::from(__rg_byte) << __rg_shift), __rg_idx+1); } break; } __rg_acc |= u64::from(__rg_byte & 0x7f) << __rg_shift; __rg_shift += 7; } __rg_pair }",e.value(i.Inputs[0]))
    expression:=unsigned
    if op.signed{
        expression="{ let (__rg_u, __rg_n) = "+unsigned+"; let __rg_half = (__rg_u >> 1) as i64; (if __rg_u & 1 != 0 { !__rg_half } else { __rg_half }, __rg_n) }"
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    return "{ let (__rg_value, __rg_status) = "+expression+"; "+
        e.value(i.Results[0])+" = __rg_value; "+e.value(i.Results[1])+" = __rg_status; }\n",true,nil
}
