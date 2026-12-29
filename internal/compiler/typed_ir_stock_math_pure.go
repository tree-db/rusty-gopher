package compiler

import (
    "bytes"
    "fmt"
    "go/types"
)

// Exactly these stock scalar signatures are admitted. The source proof
// independently checks and follows their pinned actual Go bodies.
func typedIRMathPureRootNames()map[string]bool{
    return map[string]bool{"Float64bits":true,"Float64frombits":true,"Float32bits":true,"Float32frombits":true,"Inf":true,"NaN":true,"IsInf":true,"IsNaN":true,"Abs":true,"Copysign":true,"Signbit":true,"Sqrt":true,"Round":true,"Nextafter":true,"Nextafter32":true,"Min":true,"Max":true,"Logb":true,"Ilogb":true,"Ldexp":true,"Mod":true}
}
func typedIRMathPureBitName(name string)bool{
    switch name{case "Float64bits","Float64frombits","Float32bits","Float32frombits":return true}
    return false
}
type typedIRMathPureOperation struct{
    name string
    params []types.BasicKind
    result types.BasicKind
}
func typedIRMathPureSignature(fn *types.Func)(typedIRMathPureOperation,bool,error){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="math"||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
        return typedIRMathPureOperation{},false,nil
    }
    i:=typedIRMathPureOperation{name:fn.Name()}
    switch i.name{
    case "Float32bits":i.params,i.result=[]types.BasicKind{types.Float32},types.Uint32
    case "Float32frombits":i.params,i.result=[]types.BasicKind{types.Uint32},types.Float32
    case "Float64bits":i.params,i.result=[]types.BasicKind{types.Float64},types.Uint64
    case "Float64frombits":i.params,i.result=[]types.BasicKind{types.Uint64},types.Float64
    case "Inf":i.params,i.result=[]types.BasicKind{types.Int},types.Float64
    case "NaN":i.result=types.Float64
    case "IsInf":i.params,i.result=[]types.BasicKind{types.Float64,types.Int},types.Bool
    case "IsNaN","Signbit":i.params,i.result=[]types.BasicKind{types.Float64},types.Bool
    case "Abs","Sqrt","Round","Logb":i.params,i.result=[]types.BasicKind{types.Float64},types.Float64
    case "Ilogb":i.params,i.result=[]types.BasicKind{types.Float64},types.Int
    case "Ldexp":i.params,i.result=[]types.BasicKind{types.Float64,types.Int},types.Float64
    case "Copysign":i.params,i.result=[]types.BasicKind{types.Float64,types.Float64},types.Float64
    case "Nextafter","Min","Max","Mod":i.params,i.result=[]types.BasicKind{types.Float64,types.Float64},types.Float64
    case "Nextafter32":i.params,i.result=[]types.BasicKind{types.Float32,types.Float32},types.Float32
    default:return typedIRMathPureOperation{},false,nil
    }
    bad:=func()(typedIRMathPureOperation,bool,error){return i,true,fmt.Errorf("canonical stock math signature differs: %s",fn.Name())}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.RecvTypeParams())!=0||
        typedIRParamLen(sig.TypeParams())!=0||sig.Params().Len()!=len(i.params)||sig.Results().Len()!=1||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[i.result]){return bad()}
    for n,kind:=range i.params{
        if !types.Identical(sig.Params().At(n).Type(),types.Typ[kind]){return bad()}
    }
    return i,true,nil
}
type typedIRMathPureProvider struct{
    program *IRProgram
    stock *types.Package
    receipt *typedIRMathPureSourceReceipt
    owners map[*types.Package]bool
    unitReach map[IRSymbolID]bool // separate original unit-root profile; nil in commands
    unitTestingProfile []byte
}
func(q *typedIRMathPureProvider) symbol(id IRSymbolID)types.Object{
    if q==nil||q.program==nil||id==0||int(id)>=len(q.program.Symbols){return nil}
    return q.program.Symbols[id].Object
}
func(q *typedIRMathPureProvider) valueMatches(f *IRFunction,id IRValueID,kind types.BasicKind)bool{
    if f==nil||id==0||int(id)>=len(f.Values){return false}
    t:=f.Values[id].Type
    return t!=0&&int(t)<len(q.program.Types)&&q.program.Types[t].Go!=nil&&types.Identical(q.program.Types[t].Go,types.Typ[kind])
}
func(q *typedIRMathPureProvider) checkCall(f *IRFunction,i IRInstr)(typedIRMathPureOperation,error){
    fn,_:=q.symbol(i.Symbol).(*types.Func)
    op,ok,err:=typedIRMathPureSignature(fn)
    if err!=nil{return op,err}
    if !ok||fn.Pkg()!=q.stock||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.Closure!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||
        len(i.Inputs)!=len(op.params)||len(i.Results)>1||i.Type==0||int(i.Type)>=len(q.program.Types){
        return op,irUnsupported(i.Span,"unsupported or mismatched canonical pure math call")
    }
    declaration,callable:=typedIRStockFunctionSignatures(fn,q.program.Types[i.Type].Go)
    if declaration==nil||callable==nil||!types.Identical(declaration,callable){
        return op,irUnsupported(i.Span,"canonical pure math callable signature differs")
    }
    for n,v:=range i.Inputs{
        if !q.valueMatches(f,v,op.params[n]){return op,irUnsupported(i.Span,"canonical pure math argument differs from checked type")}
    }
    if len(i.Results)==1&&!q.valueMatches(f,i.Results[0],op.result){
        return op,irUnsupported(i.Span,"canonical pure math result differs from checked type")
    }
    return op,nil
}

// Require the actual concrete command root and reject a loaded testing
// profile, not only selected test calls. Libraries and tests have a
// different initialization contract; neither inherits this receipt.
func typedIRMathPureOrdinaryCommand(p *IRProgram,profile *typedIRStockProfile)bool{
    if p==nil||profile==nil||profile!=p.StockProfile||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
        len(p.TestingProfile)!=0||p.TestingGoVersion!=""||p.TestingGoRoot!=""||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.manualOrdinaryResources!=nil||
        p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||p.manualUnsafeRegions!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil{return false}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Symbol!=p.Entry||entry.Instance==0||entry.Entry==0{return false}
    obj,ok:=p.Symbols[p.Entry].Object.(*types.Func)
    source:=p.SourcePackage(entry.Package)
    return ok&&obj!=nil&&source!=nil&&source.Type!=nil&&source.Type.Name()=="main"&&
        obj.Name()=="main"&&obj.Pkg()==source.Type&&source.Type.Scope().Lookup("main")==obj
}

// The math-only original unit route must never broaden the shared command
// predicate, which also gates other stock providers.  The selected testing
// owner/receipt and all ordinary-route exclusions remain independent.
func typedIRMathPureOrdinaryUnit(p *IRProgram,profile *typedIRStockProfile)bool{
    if p==nil||profile==nil||profile!=p.StockProfile||p.Entry!=0||
        len(p.TestRoots)==0||testingNamedOwner(p)==nil||p.TestingPackage==nil||
        !p.TestingPackage.Complete()||p.packageIDs[p.TestingPackage]!=0||!p.StockPaths["testing"]||
        p.TestingGoVersion!=profile.GoVersion||p.TestingGoRoot!=profile.GoRoot||
        len(p.TestingProfile)==0||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.manualOrdinaryResources!=nil||
        p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||p.manualUnsafeRegions!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil{return false}
    return true
}

// Rejoin the actual original Test roots and package initializer graph on
// each prepared/final transaction.  All math sites must be in conservatively
// reachable Test bodies and not in the startup graph. Unknown startup
// invocations cannot lend permission to omit math's checked private startup.
func typedIRMathPureUnitReach(p *IRProgram,profile *typedIRStockProfile)(map[IRSymbolID]bool,error){
    if !typedIRMathPureOrdinaryUnit(p,profile){return nil,fmt.Errorf("missing actual ordinary pure math unit profile")}
    receipt,err:=typedIRTestingProfile(p.TestingGoVersion,p.TestingGoRoot)
    if err!=nil{return nil,err}
    if !bytes.Equal(receipt,p.TestingProfile){return nil,fmt.Errorf("different actual pure math testing source receipt")}
    tests,startup,err:=typedIRTestingShortRoots(p)
    if err!=nil{return nil,err}
    seen:=map[IRSymbolID]bool{}
    for _,test:=range p.TestRoots{
        source:=p.SourcePackage(test.Package)
        if source==nil||source.Type==nil||test.Object==nil||test.Object.Origin()!=test.Object||
            test.Object.Pkg()!=source.Type||source.Type.Scope().Lookup(test.Name)!=test.Object||
            test.Name!=test.Object.Name()||!typedIRTestName(test.Name)||seen[test.Symbol]||
            !p.testingOwnsStandardImport(source.Type,p.TestingPackage){
            return nil,fmt.Errorf("different actual pure math original Test root")
        }
        seen[test.Symbol]=true
    }
    fromTests,_,err:=typedIRTestingShortReach(p,tests,false)
    if err!=nil{return nil,err}
    fromStartup,unknown,err:=typedIRTestingShortReach(p,startup,true)
    if err!=nil{return nil,err}
    if unknown{return nil,fmt.Errorf("unproved invocation in pure math unit startup graph")}
    // The shared synchronous reach helper intentionally does not follow
    // asynchronously dispatched bodies. A unit-only stock math profile
    // cannot treat a startup spawn as an initialization-free call: the
    // launched body could run before, during, or after Test execution.
    // Keep the testing.Short helper and the ordinary command profile
    // unchanged; conservatively refuse every actual startup spawn here.
    for id:=range fromStartup{
        f:=p.Function(id)
        if f==nil||f.Symbol!=id{return nil,fmt.Errorf("different actual pure math unit startup body")}
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            switch op.Op{
            case IRGo,IRGoClosure,IRGoIndirect,IRGoMethod:
                return nil,fmt.Errorf("unproved asynchronous invocation in pure math unit startup graph")
            }
        }}
        delete(fromTests,id)
    }
    return fromTests,nil
}

// Every actual stock Math use must be one of the checked direct pure
// calls in an ordinary command or separately checked original unit
// execution. No import-only, retained-function, unknown-function, global,
// recovery or unsafe capability is implied. Other direct stock imports
// retain their own independent startup proof obligations.
func prepareTypedIRMathPureProvider(p *IRProgram,profile *typedIRStockProfile)(*typedIRMathPureProvider,error){
    if p==nil||len(p.Packages)==0{return nil,fmt.Errorf("missing actual pure math typed IR program")}
    q:=&typedIRMathPureProvider{program:p,owners:map[*types.Package]bool{}}
    // Do not impose any new source checks on programs with no selected
    // stock math package; this projection is opt-in by real import/use.
    if !p.StockPaths["math"]{return q,nil}
    imported:=map[*types.Package]bool{}
    for _,row:=range p.Packages[1:]{
        if row.Source==nil||row.Source.Type==nil{return nil,fmt.Errorf("missing actual source package in math preparation")}
        source:=row.Source.Type
        for _,dep:=range source.Imports(){
            if dep.Path()!="math"||!p.StockPaths["math"]||p.packageIDs[dep]!=0{continue}
            if q.stock!=nil&&q.stock!=dep{return nil,fmt.Errorf("duplicate actual stock math identities")}
            q.stock=dep
            imported[source]=true
        }
    }
    if q.stock==nil{return q,nil}
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil{return nil,fmt.Errorf("pure math use lacks source package")}
        for _,place:=range f.Places[1:]{
            if obj:=q.symbol(place.Symbol);obj!=nil&&obj.Pkg()==q.stock{
                return nil,irUnsupported(place.Span,"stock math state is outside the pure projection")
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            obj:=q.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=q.stock{continue}
            if !imported[source.Type]{return nil,irUnsupported(i.Span,"pure math call lacks actual direct stock import")}
            if _,err:=q.checkCall(f,i);err!=nil{return nil,err}
            if q.receipt==nil{
                if !typedIRMathPureOrdinaryCommand(p,profile){
                    if !typedIRMathPureOrdinaryUnit(p,profile){
                        return nil,irUnsupported(i.Span,"pure math projection requires its ordinary checked stock command profile or original unit profile")
                    }
                    reach,err:=typedIRMathPureUnitReach(p,profile)
                    if err!=nil{return nil,irUnsupported(i.Span,err.Error())}
                    q.unitReach=reach
                    q.unitTestingProfile=append([]byte(nil),p.TestingProfile...)
                }
                receipt,err:=authenticateTypedIRMathPureSource(p,q.stock)
                if err!=nil{return nil,err}
                q.receipt=receipt
            }
            if q.unitReach!=nil&&!q.unitReach[f.Symbol]{return nil,irUnsupported(i.Span,"pure math unit call requires proved post-initialization Test reachability")}
            q.owners[source.Type]=true
        }}
    }
    return q,nil
}
func(q *typedIRMathPureProvider) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.receipt==nil||q.program==nil||source==nil||dep==nil||dep!=q.stock||
        q.receipt.stock!=dep||q.receipt.program!=q.program||q.receipt.profile!=q.program.StockProfile||
        !(q.unitReach==nil&&typedIRMathPureOrdinaryCommand(q.program,q.receipt.profile)||
            q.unitReach!=nil&&typedIRMathPureOrdinaryUnit(q.program,q.receipt.profile)&&
            bytes.Equal(q.unitTestingProfile,q.program.TestingProfile))||
        q.program.packageIDs[source]==0||q.program.packageIDs[dep]!=0||!q.owners[source]||!q.program.StockPaths["math"]{return false}
    for _,actual:=range source.Imports(){if actual==dep{return true}}
    return false
}
func(q *typedIRMathPureProvider) revalidate()error{
    if q==nil||len(q.owners)==0{return nil}
    for source:=range q.owners{
        if !q.ownsStandardImport(source,q.stock){return fmt.Errorf("lost actual pure math direct source import owner")}
    }
    if q.unitReach!=nil{
        reach,err:=typedIRMathPureUnitReach(q.program,q.receipt.profile)
        if err!=nil{return err}
        if len(reach)!=len(q.unitReach){return fmt.Errorf("different final pure math unit reachable body census")}
        for id:=range reach{if !q.unitReach[id]{return fmt.Errorf("different final pure math unit reachable body")}}
        owners:=map[*types.Package]bool{}
        for _,f:=range q.program.Functions{
            source:=q.program.SourcePackage(f.Package)
            if source==nil||source.Type==nil{return fmt.Errorf("lost actual pure math unit source body")}
            for _,place:=range f.Places[1:]{
                if obj:=q.symbol(place.Symbol);obj!=nil&&obj.Pkg()==q.stock{
                    return irUnsupported(place.Span,"stock math state is outside the pure projection")
                }
            }
            for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=q.stock{continue}
                if !reach[f.Symbol]||!q.ownsStandardImport(source.Type,q.stock){
                    return irUnsupported(i.Span,"lost pure math unit post-initialization source/effect owner")
                }
                if _,err:=q.checkCall(f,i);err!=nil{return err}
                owners[source.Type]=true
            }}
        }
        if len(owners)!=len(q.owners){return fmt.Errorf("different final pure math unit direct owner census")}
    }
    current,err:=authenticateTypedIRMathPureSource(q.program,q.stock)
    if err!=nil{return err}
    if !q.receipt.same(current){return fmt.Errorf("different final pure math selected-source receipt")}
    return nil
}
func typedIRMathPureRustKind(kind types.BasicKind)string{
    switch kind{
    case types.Int:return "i64"
    case types.Bool:return "bool"
    case types.Float32:return "f32"
    case types.Float64:return "f64"
    case types.Uint32:return "u32"
    case types.Uint64:return "u64"
    }
    return ""
}
func(q *typedIRMathPureProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.program!=e.p||q.stock==nil||e.fn==nil{return "",false,nil}
    obj:=q.symbol(i.Symbol)
    if obj==nil||obj.Pkg()!=q.stock{return "",false,nil}
    source:=q.program.SourcePackage(e.fn.Package)
    if source==nil||!q.ownsStandardImport(source.Type,obj.Pkg()){
        return "",true,irUnsupported(i.Span,"pure math call lacks exact source/effect owner")
    }
    if q.unitReach!=nil&&!q.unitReach[e.fn.Symbol]{
        return "",true,irUnsupported(i.Span,"pure math unit call lost proved post-initialization Test reachability")
    }
    op,err:=q.checkCall(e.fn,i)
    if err!=nil{return "",true,err}
    args:=make([]string,len(i.Inputs))
    for n,id:=range i.Inputs{
        ty,err:=e.valueType(id);if err!=nil{return "",true,err}
        rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
        if want:=typedIRMathPureRustKind(op.params[n]);want==""||rust!=want{
            return "",true,irUnsupported(i.Span,"pure math input Rust carrier differs from checked Go type")
        }
        args[n]=e.value(id)
    }
    if len(i.Results)==1{
        ty,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
        if want:=typedIRMathPureRustKind(op.result);want==""||rust!=want{
            return "",true,irUnsupported(i.Span,"pure math result Rust carrier differs from checked Go type")
        }
    }
    // Stay within the exact IEEE representations. Rust's generic NaN
    // constants/payload policies are not substitutes for observed Go
    // bits. Bit masks preserve payloads (including signaling NaNs) and
    // handle signed zero without floating-point arithmetic.
    const sign="0x8000000000000000u64"
    const magnitude="0x7fffffffffffffffu64"
    const inf="0x7ff0000000000000u64"
    var expression string
    switch op.name{
    case "Float32bits","Float64bits":
        expression=args[0]+".to_bits()"
    case "Float32frombits":
        expression="f32::from_bits("+args[0]+")"
    case "Float64frombits":
        expression="f64::from_bits("+args[0]+")"
    case "NaN":
        expression="f64::from_bits(0x7ff8000000000001u64)"
    case "Inf":
        expression=fmt.Sprintf("f64::from_bits(if %s < 0 { 0xfff0000000000000u64 } else { %s })",args[0],inf)
    case "IsNaN":
        expression=fmt.Sprintf("((%s.to_bits() & %s) > %s)",args[0],magnitude,inf)
    case "IsInf":
        expression=fmt.Sprintf("{ let __rg_bits = %s.to_bits(); (__rg_bits & %s) == %s && (%s == 0 || ((__rg_bits & %s) != 0) == (%s < 0)) }",args[0],magnitude,inf,args[1],sign,args[1])
    case "Signbit":
        expression=fmt.Sprintf("((%s.to_bits() & %s) != 0)",args[0],sign)
    case "Abs":
        expression=fmt.Sprintf("f64::from_bits(%s.to_bits() & %s)",args[0],magnitude)
    case "Copysign":
        expression=fmt.Sprintf("f64::from_bits((%s.to_bits() & %s) | (%s.to_bits() & %s))",args[0],magnitude,args[1],sign)
    case "Sqrt":
        // The pinned Go AMD64 compiler uses SQRTSD. Its measured
        // invalid operand and NaN quieting bits are deterministic;
        // do not rely on Rust's unspecified NaN payload selection.
        // Nonnegative finite input uses the native correctly rounded sqrt.
        expression=fmt.Sprintf("{ let __rg_bits = %s.to_bits(); let __rg_abs = __rg_bits & %s; if __rg_abs > %s { f64::from_bits(__rg_bits | 0x0008000000000000u64) } else if __rg_abs == 0 || __rg_bits == %s { f64::from_bits(__rg_bits) } else if (__rg_bits & %s) != 0 { f64::from_bits(0xfff8000000000000u64) } else { %s.sqrt() } }",args[0],magnitude,inf,inf,sign,args[0])
    case "Round":
        // Go's AMD64 source preserves all NaN bits and has no
        // fractional part at |x| >= 2^52. Preserve signed zero for
        // |x| < 0.5; ordinary finite ties-away use native Rust round.
        expression=fmt.Sprintf("{ let __rg_bits = %s.to_bits(); let __rg_abs = __rg_bits & %s; if __rg_abs >= 0x4330000000000000u64 { f64::from_bits(__rg_bits) } else if __rg_abs < 0x3fe0000000000000u64 { f64::from_bits(__rg_bits & %s) } else { %s.round() } }",args[0],magnitude,sign,args[0])
    case "Nextafter":
        // Equal values return the left operand, including opposite
        // signed zeros. Go canonicalizes NaN rather than retaining it.
        expression=fmt.Sprintf("{ let __rg_x = %s; let __rg_y = %s; if (__rg_x.to_bits() & %s) > %s || (__rg_y.to_bits() & %s) > %s { f64::from_bits(0x7ff8000000000001u64) } else if __rg_x == __rg_y { __rg_x } else if __rg_y > __rg_x { __rg_x.next_up() } else { __rg_x.next_down() } }",args[0],args[1],magnitude,inf,magnitude,inf)
    case "Nextafter32":
        expression=fmt.Sprintf("{ let __rg_x = %s; let __rg_y = %s; if (__rg_x.to_bits() & 0x7fffffffu32) > 0x7f800000u32 || (__rg_y.to_bits() & 0x7fffffffu32) > 0x7f800000u32 { f32::from_bits(0x7fc00000u32) } else if __rg_x == __rg_y { __rg_x } else if __rg_y > __rg_x { __rg_x.next_up() } else { __rg_x.next_down() } }",args[0],args[1])
    case "Min","Max":
        // Unlike Go's predeclared min/max, math.Min/Max give the
        // dominant signed infinity precedence over either NaN.
        // Explicit zero-sign selection also avoids host tie ambiguity.
        dominant,zeroOp,operation:="0xfff0000000000000u64","|","min"
        if op.name=="Max"{dominant,zeroOp,operation=inf,"&","max"}
        expression=fmt.Sprintf("{ let __rg_xbits = %s.to_bits(); let __rg_ybits = %s.to_bits(); let __rg_absx = __rg_xbits & %s; let __rg_absy = __rg_ybits & %s; if __rg_xbits == %s || __rg_ybits == %s { f64::from_bits(%s) } else if __rg_absx > %s || __rg_absy > %s { f64::from_bits(0x7ff8000000000001u64) } else if __rg_absx == 0 && __rg_absy == 0 { f64::from_bits((__rg_xbits %s __rg_ybits) & %s) } else { %s.%s(%s) } }",args[0],args[1],magnitude,magnitude,dominant,dominant,dominant,inf,inf,zeroOp,sign,args[0],operation,args[1])
    case "Mod":
        // The Go source returns its canonical NaN for the invalid
        // special cases and the original finite dividend for an
        // infinite divisor. Preserve signed zero before the finite
        // native remainder operation; the divisor magnitude is the
        // same positive operand selected by the checked Go source.
        expression=fmt.Sprintf("{ let __rg_xbits = (%s).to_bits(); let __rg_ybits = (%s).to_bits(); let __rg_xabs = __rg_xbits & %s; let __rg_yabs = __rg_ybits & %s; if __rg_yabs == 0 || __rg_xabs >= %s || __rg_yabs > %s { f64::from_bits(0x7ff8000000000001u64) } else if __rg_yabs == %s || __rg_xabs == 0 { f64::from_bits(__rg_xbits) } else { f64::from_bits(__rg_xbits) %% f64::from_bits(__rg_yabs) } }",args[0],args[1],magnitude,magnitude,inf,inf,inf)
    case "Ldexp":
        // Match the selected Go source: return special input bits before
        // normalization, perform signed Go int additions in source order,
        // and round a denormal only at the final floating multiply.
        expression=fmt.Sprintf("{ let mut __rg_bits = (%s).to_bits(); let mut __rg_exp = %s; let __rg_abs = __rg_bits & %s; if __rg_abs == 0 || __rg_abs >= %s { f64::from_bits(__rg_bits) } else { if __rg_abs < 0x0010000000000000u64 { __rg_bits = (f64::from_bits(__rg_bits) * 4503599627370496.0f64).to_bits(); __rg_exp = __rg_exp.wrapping_add(-52i64); } __rg_exp = __rg_exp.wrapping_add((((__rg_bits >> 52) & 0x7ffu64) as i64) - 1023i64); if __rg_exp < -1075i64 { f64::from_bits(__rg_bits & %s) } else if __rg_exp > 1023i64 { f64::from_bits((__rg_bits & %s) | %s) } else { let __rg_subnormal = __rg_exp < -1022i64; if __rg_subnormal { __rg_exp = __rg_exp.wrapping_add(53i64); } let __rg_value = f64::from_bits((__rg_bits & !0x7ff0000000000000u64) | (((__rg_exp + 1023i64) as u64) << 52)); if __rg_subnormal { (1.0f64 / 9007199254740992.0f64) * __rg_value } else { __rg_value } } } }",args[0],args[1],magnitude,inf,sign,sign,inf)
    case "Logb","Ilogb":
        // The binary exponent is exact from the IEEE magnitude. A
        // nonzero subnormal with top bit k has exponent k-1074.
        // Go Ilogb uses 32-bit sentinels even on the checked int64 carrier;
        // Logb preserves NaN bits and returns signed infinity as specified.
        zero,special,finite:="(-2147483648i64)","2147483647i64","__rg_exp"
        if op.name=="Logb"{
            zero="f64::from_bits(0xfff0000000000000u64)"
            special="if __rg_abs == "+inf+" { f64::from_bits("+inf+") } else { f64::from_bits(__rg_bits) }"
            finite="(__rg_exp as f64)"
        }
        expression=fmt.Sprintf("{ let __rg_bits = %s.to_bits(); let __rg_abs = __rg_bits & %s; if __rg_abs == 0 { %s } else if __rg_abs >= %s { %s } else { let __rg_field = (__rg_abs >> 52) as i64; let __rg_exp = if __rg_field != 0 { __rg_field - 1023i64 } else { -1011i64 - (__rg_abs.leading_zeros() as i64) }; %s } }",args[0],magnitude,zero,inf,special,finite)
    default:return "",true,irUnsupported(i.Span,"unsupported canonical pure math operation")
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}
