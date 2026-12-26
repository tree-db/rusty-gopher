package compiler

import (
    "bytes"
    _ "embed"
    "go/ast"
    "go/types"
    "strings"
)

var stockExternalMathErfinvPins = map[string]nativeStockMathSourcePin{
    "erfinv.go": {3450,"becf9ccd6869b7035b79d8f4902286134b8a55e73747cca78bf787a66512e6da"},
    "sqrt.go": {4865,"c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94"},
    "const.go": {2828,"859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
}
type stockExternalMathErfinv struct{
    scalar *preparedNativeStockIEEE
    log *types.Func
    exp *nativeStockExpExamplePlan
    used map[*ast.CallExpr]bool
}
func nativeStockErfinvOperation(stock *types.Package,f *types.Func) string{
    if stock==nil||stock.Path()!="math"||f==nil||f.Origin()!=f||f.Pkg()!=stock||stock.Scope().Lookup(f.Name())!=f||
        !externalMathGoSignature(f,[]types.BasicKind{types.Float64},types.Float64){return ""}
    switch f.Name(){case "Erfinv":return "erfinv";case "Erfcinv":return "erfcinv"}
    return ""
}
func(q *stockExternalMathPlan) noteStockExternalErfinv(c *Compiler,n *ast.CallExpr,f *types.Func)bool{
    if c==nil||q==nil||n==nil||n.Ellipsis.IsValid()||len(n.Args)!=1||c.heapProfileName!=heapMode||!c.standardMathPredicates||
        externalCanonicalMathCall(q.pkg,q.stock,n)!=f{return false}
    op:=nativeStockErfinvOperation(q.stock,f)
    if op==""||q.erfInverseOperation!=""&&q.erfInverseOperation!=op{return false}
    if len(q.erfInverses)==0&&(!pinnedNativeStockMathLeaves(c.heapGoRoot,stockExternalMathErfinvPins)||
        !pinnedNativeStockMathLeaves(c.heapGoRoot,nativeStockLogSourcePins)||!pinnedNativeStockMathLeaves(c.heapGoRoot,nativeStockErfPins)){return false}
    q.erfInverseOperation=op;q.erfInverses[n]=f
    return true
}

// Same authentic external root and all actual inverse/forward sites.
// Two opposite round-trip calls and two actual table assertions;
// no bare generic stock signature or unrelated family permission.
func(q *stockExternalMathPlan) completeStockExternalErfinv()bool{
    if q==nil||q.root==nil||q.pkg==nil||len(q.erfInverses)!=4||len(q.erfs)!=2||len(q.order)!=4||
        q.fma!=nil||q.gamma!=nil||len(q.powers)!=0||len(q.besselCalls)!=0||len(q.lgammaCalls)!=0||
        len(q.scaleCalls)!=0||len(q.logCalls)!=0||len(q.logPeers)!=0||len(q.keptRowTypes)!=0{return false}
    forward:="erf_with_exp"
    if q.erfInverseOperation=="erfcinv"{forward="erfc_with_exp"}else if q.erfInverseOperation!="erfinv"{return false}
    outside,inside:=0,0
    for n,op:=range q.erfs{
        if n==nil||op!=forward||len(n.Args)!=1{return false}
        if inner,ok:=ast.Unparen(n.Args[0]).(*ast.CallExpr);ok&&q.erfInverses[inner]!=nil{outside++}
    }
    for n,f:=range q.erfInverses{
        if n==nil||len(n.Args)!=1||nativeStockErfinvOperation(q.stock,f)!=q.erfInverseOperation{return false}
        if inner,ok:=ast.Unparen(n.Args[0]).(*ast.CallExpr);ok&&q.erfs[inner]==forward{inside++}
    }
    return outside==1&&inside==1
}
func(c *Compiler) prepareStockExternalErfinv(){
    p:=c.stockExternalMath
    if p==nil||len(p.erfInverses)==0{return}
    if p.pkg==nil||c.pkgs[p.pkg.ImportPath]!=p.pkg||!c.testOnly[p.pkg.ImportPath]||!p.completeStockExternalErfinv()||
        !pinnedNativeStockMathLeaves(c.heapGoRoot,stockExternalMathErfinvPins){
        fail(stockExternalUnitMode,"selected inverse erf lost exact authentic root or provider")
    }
    exp:=c.nativeStockExpExample
    if exp==nil||exp.pkg!=p.pkg||exp.root!=p.pkg.Info.Defs[p.root.Name]{
        fail(stockExternalUnitMode,"selected inverse erf requires the same actual forward Erf/Erfc startup")
    }
    for n,op:=range p.erfs{if exp.calls[n]!=op{fail(stockExternalUnitMode,"lost original forward Erf/Erfc operation")}}
    scalar:=c.nativeStockIEEE
    if scalar==nil{scalar=c.prepareNativeStockIEEE(p.stock)}
    log,_:=p.stock.Scope().Lookup("Log").(*types.Func)
    if scalar==nil||scalar.stock!=p.stock||scalar.operation(c,log)!="log_amd64"{
        fail(stockExternalUnitMode,"selected inverse erf requires exact stock native Log")
    }
    c.nativeStockIEEE=scalar
    p.erfinv=&stockExternalMathErfinv{scalar:scalar,log:log,exp:exp,used:make(map[*ast.CallExpr]bool)}
}
func(e Emitter) externalMathErfinv(n *ast.CallExpr,f *types.Func)string{
    p:=e.c.stockExternalMath
    if p==nil||p.erfInverses[n]!=f{return ""}
    r:=p.erfinv;op:=nativeStockErfinvOperation(p.stock,f)
    if !e.test||e.p!=p.pkg||r==nil||r.scalar!=e.c.nativeStockIEEE||r.exp!=e.c.nativeStockExpExample||
        r.scalar.operation(e.c,r.log)!="log_amd64"||op!=p.erfInverseOperation||
        externalCanonicalMathCall(e.p,p.stock,n)!=f{e.reject(n,"lost actual selected inverse erf/Log/forward provider")}
    e.checkSiblingTrapOrder(n.Args,"selected original inverse erf mixes calls and traps")
    log:=r.scalar.renderProvedFunction(e,r.log,"log_amd64")
    if log!="crate::go_native_log::log_amd64"{e.reject(n,"lost native stock Log expression")}
    r.used[n]=true;e.c.exactFloatMath[f.Name()]=true
    return "{ let _g_native_erfinv_x: f64 = "+e.eval(n.Args[0],types.Typ[types.Float64])+
        "; crate::go_native_erfinv::"+op+"(_g_native_erfinv_x, "+log+") }"
}

//go:embed runtime/go_native_erfinv.rs
var stockExternalMathErfinvRuntime []byte
//go:embed runtime/go_native_erfinv.LICENSE
var stockExternalMathErfinvNotice []byte

func(c *Compiler) emitExternalMathErfinvRuntime(out *strings.Builder){
    p:=c.stockExternalMath
    if p==nil||len(p.erfInverses)==0{return}
    r:=p.erfinv
    if r==nil||r.scalar!=c.nativeStockIEEE||r.exp!=c.nativeStockExpExample||len(r.used)!=len(p.erfInverses)||
        !bytes.Equal(c.files["src/go_native_log.rs"],nativeStockLogRuntime)||
        !bytes.Equal(c.files["src/go_native_erf.rs"],nativeStockErfRuntime)||
        !bytes.Equal(c.files["src/go_native_exponential.rs"],nativeStockExponentialRuntime){
        fail(stockExternalUnitMode,"lost real selected inverse erf runtime dependencies")
    }
    for call:=range p.erfInverses{if !r.used[call]{fail(stockExternalUnitMode,"lost original inverse erf site")}}
    c.files["src/go_native_erfinv.rs"]=stockExternalMathErfinvRuntime
    c.files["licenses/GO-STOCK-ERFINV.txt"]=stockExternalMathErfinvNotice
    out.WriteString("#[cfg(test)] mod go_native_erfinv;\n")
}
