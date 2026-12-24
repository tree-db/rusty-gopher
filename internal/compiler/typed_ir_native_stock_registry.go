package compiler

// One preparation transaction for the actually selected native stock
// providers. The typed Go frontend and its concrete instance graph own
// identity; this registry does not admit a source package by spelling,
// create synthetic Go declarations or grant a blanket import waiver.

import (
    "bytes"
    "fmt"
    "go/types"
    "strings"
)

// Captured by the same loader which freezes the effective GOFLAGS on
// its actual local go list invocation. All stock source providers use
// this profile and its selected package metadata rather than separately
// probing a possibly different toolchain.
type typedIRStockProfile struct {
    GoRoot,GoVersion,GoOS,GoArch,GoFlags string
    packages map[string]GoPackage
}

// A canonical IR signature is interned by Go type identity, which
// deliberately ignores receivers. Its retained types.Signature can be
// the declaring method's metadata even for a sampled bound callable.
// The individual provider proves the actual selected method, instance,
// receiver mode and sampled receiver separately; compare only the real
// callable parameters, results and variadic identity here.
func typedIRStockBoundSignatureMatches(actual types.Type,declared *types.Signature)bool{
    if actual==nil||declared==nil{return false}
    a:=typedIRSignatureWithoutReceiver(actual.Underlying())
    d:=typedIRSignatureWithoutReceiver(declared)
    return a!=nil&&d!=nil&&types.Identical(a,d)
}

type preparedTypedIRStock struct {
    program *IRProgram
    owner *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    profile *typedIRStockProfile
    bits *typedIRBitsProvider
    slices *preparedTypedIRSlicesEqual
    endianUsed bool
}

func prepareTypedIRStock(q *typedIRInterfacePlanner,b *typedIRInstanceBindings)(*preparedTypedIRStock,error){
    if q==nil||q.program==nil||b==nil||b.Program!=q.program||b.Graph==nil||
        q.program.StockProfile==nil||len(q.program.Packages)==0||q.stock!=nil{
        return nil,fmt.Errorf("missing or repeated typed stock preparation for the actual concrete graph")
    }
    p:=q.program
    profile:=p.StockProfile
    s:=&preparedTypedIRStock{program:p,owner:q,bindings:b,profile:profile}
    // Existing checked provider APIs, prepared once for this q after
    // lowering all currently reachable concrete bodies. If the dynamic
    // root pass adds bodies the loader creates a new q and transaction.
    if err:=q.prepareStandardEndian(profile);err!=nil{return nil,err}
    if err:=q.prepareNativeStringReader();err!=nil{return nil,err}
    var bitsProfile *typedIRBitsSourceProfile
    directBits:=false
    for _,pkg:=range p.Packages[1:] {
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual source package in stock preparation")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()=="math/bits"&&p.StockPaths[dep.Path()]&&p.packageIDs[dep]==0{directBits=true}
        }
    }
    if directBits{
        metadata,ok:=profile.packages["math/bits"]
        if !ok{return nil,fmt.Errorf("missing selected math/bits metadata")}
        var err error
        bitsProfile,err=authenticateTypedIRBitsSource(profile.GoVersion,profile.GoRoot,metadata)
        if err!=nil{return nil,err}
    }
    var err error
    s.bits,err=prepareTypedIRBitsProvider(p,bitsProfile);if err!=nil{return nil,err}
    s.slices,err=q.prepareStandardSlices(profile.GoRoot,profile.GoVersion);if err!=nil{return nil,err}
    // Bind every claimed native function or method use to the very same
    // checked external instance. The providers still own their precise
    // operation-specific receiver/signature/operand checks.
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                endian,err:=typedIREndianPlanSite(p,f,i);if err!=nil{return nil,err}
                if endian!=nil{
                    s.endianUsed=true
                    if endian.method!=nil{if err=s.checkExternalInstance(i);err!=nil{return nil,err}}
                }
                reader,err:=q.stringReaderSite(f,i);if err!=nil{return nil,err}
                if reader!=nil{if err=s.checkExternalInstance(i);err!=nil{return nil,err}}
                if (i.Op==IRCall||i.Op==IRFuncRef)&&s.slices!=nil&&s.slices.usedBy[f][i.Symbol]{
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                }
                if s.bits!=nil&&s.bits.stock!=nil{
                    obj:=s.bits.symbol(i.Symbol)
                    if obj!=nil&&obj.Pkg()==s.bits.stock{
                        source:=p.SourcePackage(f.Package)
                        if source==nil||!s.bits.ownsStandardImport(source.Type,obj.Pkg()){
                            return nil,irUnsupported(i.Span,"missing prepared canonical math/bits import owner")
                        }
                        if _,err=s.bits.checkCall(f,i);err!=nil{return nil,err}
                        if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                        // The complete stock source and actual call were
                        // checked by the bits owner above. Merge that one
                        // actual import into the common q startup ledger.
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
            }
        }
    }
    q.stock=s
    return s,nil
}

func(s *preparedTypedIRStock) checkExternalInstance(i IRInstr)error{
    p:=s.program
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||s.bindings.functions[i.Instance]!=i.Symbol{
        return irUnsupported(i.Span,"native stock operation lacks its actual bound graph instance")
    }
    row:=p.Symbols[i.Symbol]
    fn,_:=row.Object.(*types.Func)
    instance:=s.bindings.Graph.Instance(i.Instance)
    if fn==nil||instance==nil||instance.Signature==nil||!instance.External||!row.External||instance.Origin!=fn.Origin()||
        row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||
        !types.Identical(instance.Signature,p.Types[row.Type].Go){
        return irUnsupported(i.Span,"native stock operation differs from the checked graph identity")
    }
    return nil
}

func(s *preparedTypedIRStock) matches(p *IRProgram,q *typedIRInterfacePlanner)bool{
    return s!=nil&&p!=nil&&q!=nil&&s.program==p&&s.owner==q&&q.program==p&&q.stock==s&&
        s.profile!=nil&&p.StockProfile==s.profile&&s.bindings!=nil&&s.bindings.Program==p&&s.bindings.Graph!=nil
}

// Native calls and first-class refs that are actually owned by a provider
// use the same final q transaction as preparation. A selected provider's
// rejection is a hard diagnostic, not a fallback to another renderer.
func(e irRustEmitter) stockInstruction(i IRInstr)(string,bool,error){
    if e.interfaces==nil||e.interfaces.stock==nil{return "",false,nil}
    s:=e.interfaces.stock
    if !s.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different prepared stock provider graph")}
    for _,lower:=range []func(IRInstr)(string,bool,error){
        e.standardEndianInstruction,e.stringReaderInstruction,
    }{
        if code,handled,err:=lower(i);handled||err!=nil{return code,handled,err}
    }
    if s.bits!=nil{
        if code,handled,err:=s.bits.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.slices!=nil{
        if code,handled,err:=s.slices.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    return "",false,nil
}

// Materialize only modules actually owned by the final checked provider
// transaction. Each output is a fixed native module path; never overwrite
// another module or a translated Go counterpart. Endian and bits are
// inline Rust primitives and require no generated runtime module.
func(s *preparedTypedIRStock) appendAssets(p *IRProgram,q *typedIRInterfacePlanner,root *strings.Builder,out map[string][]byte)error{
    if !s.matches(p,q){return fmt.Errorf("stock runtime assets have different prepared owner")}
    add:=func(module string,body []byte)error{
        path:="src/"+module+".rs"
        if len(body)==0{return fmt.Errorf("empty prepared native module %s",module)}
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate prepared native module %s",path)}
        fmt.Fprintf(root,"mod %s;\n",module);out[path]=body
        return nil
    }
    if s.endianUsed{
        if err:=typedIREndianStockProfile(s.profile);err!=nil{return err}
    }
    if s.bits!=nil&&len(s.bits.owners)!=0{
        metadata,ok:=s.profile.packages["math/bits"]
        if !ok{return fmt.Errorf("missing prepared math/bits metadata")}
        current,err:=authenticateTypedIRBitsSource(s.profile.GoVersion,s.profile.GoRoot,metadata)
        if err!=nil{return err}
        if s.bits.profile==nil||current.dir!=s.bits.profile.dir{return fmt.Errorf("different prepared math/bits stock root")}
    }
    if q.nativeStringReaderRuntimeNeeded(){
        body,err:=q.nativeStringReaderRuntimeAssets(s.profile);if err!=nil{return err}
        if err=add("go_native_string_reader",body);err!=nil{return err}
    }
    if s.slices!=nil&&s.slices.used(){
        if err:=typedIRPinSlicesEqualSource(s.profile.GoRoot,s.profile.GoVersion);err!=nil{return err}
        // Both providers use the exact canonical Go license; retain the
        // existing one copy from the shared compiler emission.
        if !bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){return fmt.Errorf("different shared Go license for native slices equality")}
        if err:=add("go_slices_equal",typedIRSlicesEqualRuntime);err!=nil{return err}
    }
    return nil
}
