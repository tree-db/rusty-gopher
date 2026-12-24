package compiler

import (
    "fmt"
    "go/types"
)

// Actual per-site method operation authorization and the independently
// checked source declaration import edge remain separate. This first
// bridge is conditional on E's real immutable checkedBoundMethodSite
// receipt, never an inferred/fabricated selector or caller-wide grant.
type typedIRFactoryMethodKey struct {
    fn *IRFunction
    result IRValueID
}
type typedIRFactoryMethodAuthorization struct {
    stock *preparedTypedIRStock
    site *typedIRCheckedMethodSite
    exposure *typedIRFactoryMethodExposure
    original IRInstr
}

func prepareTypedIRFactoryMethodAuthorization(s *preparedTypedIRStock,f *IRFunction,i IRInstr,
    stockType *types.TypeName)(*typedIRFactoryMethodAuthorization,error){
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||s.bindings==nil||
        s.bindings.Program!=s.program||s.profile==nil||s.program.StockProfile!=s.profile||
        f==nil||len(i.Results)!=1||stockType==nil{
        return nil,irUnsupported(i.Span,"missing actual canonical factory method owner")
    }
    // Provider must have already validated the actual method operation
    // and stock source. The shared graph identity is retained here too.
    if err:=s.checkExternalInstance(i);err!=nil{return nil,err}
    site,err:=s.bindings.checkedBoundMethodSite(f,i);if err!=nil{return nil,err}
    if site==nil||site.function!=f||site.instance!=f.Instance||
        site.source!=s.program.SourcePackage(f.Package)||site.target!=s.bindings.Graph.Instance(i.Instance){
        return nil,irUnsupported(i.Span,"different actual checked factory method site")
    }
    exposure,err:=prepareTypedIRFactoryMethodExposure(s.bindings,f,i,site.selector,site.ref,stockType)
    if err!=nil{return nil,err}
    original:=i
    original.Inputs=append([]IRValueID(nil),i.Inputs...)
    original.Results=append([]IRValueID(nil),i.Results...)
    return &typedIRFactoryMethodAuthorization{stock:s,site:site,exposure:exposure,original:original},nil
}
func(a *typedIRFactoryMethodAuthorization) recheck(s *preparedTypedIRStock,f *IRFunction,i IRInstr)error{
    if a==nil||a.stock!=s||a.exposure==nil||a.exposure.caller!=f{
        return fmt.Errorf("different prepared factory method source owner")
    }
    next,err:=prepareTypedIRFactoryMethodAuthorization(s,f,i,a.exposure.stockType);if err!=nil{return err}
    if !a.site.same(next.site)||!a.exposure.same(next.exposure){
        return fmt.Errorf("different final checked factory method exposure")
    }
    return nil
}

// Record only the actual physical result-type import edge in the
// translated factory's owning source, not a method call in that source
// or a manufactured import in the source that invokes the method.
// The provider retains its own selected startup/source proof and
// actual per-site operation authorization separately.
func(a *typedIRFactoryMethodAuthorization) recordSourceEdge(s *preparedTypedIRStock)error{
    if a==nil||a.exposure==nil{return fmt.Errorf("missing actual factory source exposure")}
    e:=a.exposure
    if err:=a.recheck(s,e.caller,a.original);err!=nil{return err}
    if !typedIRFactoryDirectImport(e.owner.Type,e.stockType.Pkg()){
        return fmt.Errorf("lost actual checked factory source direct import")
    }
    return s.owner.recordStandardUse(e.ownerID,s.program.SymbolID(e.stockType))
}
