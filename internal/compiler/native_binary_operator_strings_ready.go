package compiler

import (
    "go/ast"
    "go/types"
    "slices"
    "strconv"
    "strings"
)

// Final attachment of the already checked operator.go physical binding.
// The same actual E binary callable graph and original init are required;
// no duplicate Repeat matcher or independent Split runtime is installed.
type nativeBinaryOperatorStringsReady struct {
    c *Compiler
    init *closedPackageInitPlan
    source *preparedBinaryOperatorStrings
    binary *ordinaryBinaryAnyPlan
    guardUsed,repeatUsed bool
    splitsUsed map[*ast.CallExpr]bool
}

func(q *preparedBinaryOperatorStrings) owns(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec)bool{
    return q!=nil&&c!=nil&&p!=nil&&f!=nil&&im!=nil&&p.Info!=nil&&q.compiler==c&&q.root==c.heapGoRoot&&
        c.heapProfileName==heapMode&&c.heapClasses!=""&&c.stockStringByte&&c.pkgs["strings"]==nil&&
        q.pkg==p&&q.file==f&&q.spec==im&&q.binding==checkedInitImport(p,im)&&
        slices.Contains(p.Files,f)&&slices.Contains(f.Imports,im)&&q.repeat!=nil&&len(q.splits)!=0
}
func(q *preparedBinaryOperatorStrings) withBinary(c *Compiler,init *closedPackageInitPlan,binary *ordinaryBinaryAnyPlan)*nativeBinaryOperatorStringsReady{
    if q==nil||c==nil||init==nil||init.stockTestOnly||binary==nil||binary!=q.binary||binary.pkg!=q.pkg||
        !q.owns(c,q.pkg,q.file,q.spec)||q.repeat.builder!=nil||q.repeat.guard==nil||q.repeat.count==nil{
        return nil
    }
    units:=0
    for _,unit:=range init.units{if unit.pkg==q.pkg{units++}}
    if units!=1{return nil}
    e:=Emitter{c:c,p:q.pkg}
    parents:=parentNodes(q.file)
    again:=e.proveBoundedFloatStringRepeat(startupBuilderFrame(q.repeat.call,parents),q.repeat.call,q.binding)
    if again==nil||again.call!=q.repeat.call||again.callee!=q.repeat.callee||again.bytes!=q.repeat.bytes||
        again.guard!=q.repeat.guard||again.count!=q.repeat.count||e.floatPredicate(q.repeat.guard)!="IsNaN"||
        c.standardImportedFunc(q.pkg,q.repeat.call)!=q.repeat.callee{return nil}
    for call,lit:=range q.splits{
        if lit==nil||originalBinarySplitLiteral(q.pkg,call,parents,binary)!=lit||
            stringPartitionFor(c.standardImportedFunc(q.pkg,call))!=stringSplit{return nil}
    }
    return &nativeBinaryOperatorStringsReady{c:c,init:init,source:q,binary:binary,splitsUsed:make(map[*ast.CallExpr]bool)}
}
func(q *nativeBinaryOperatorStringsReady) owns(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec)bool{
    return q!=nil&&q.c==c&&q.init!=nil&&q.binary==q.source.binary&&q.source.owns(c,p,f,im)
}
func(q *nativeBinaryOperatorStringsReady) matchesInstalled(c *Compiler)bool{
    return q!=nil&&c!=nil&&q.c==c&&q.init==c.closedPackageInit&&q.source.binary==q.binary&&
        c.ordinaryBinaryAnyPlans[q.source.pkg.Type]==q.binary
}
func(q *nativeBinaryOperatorStringsReady) ready(e Emitter)bool{
    return q!=nil&&q.source.pkg==e.p&&q.matchesInstalled(e.c)&&e.production()&&e.genericName==""&&
        e.ordinaryBinaryAnySitePlan()==q.binary
}

// A shared byte-layout-independent rendering leaf. Only the owner of a
// checked repeat ticket may call it. The Builder pad sibling is not
// admitted by the binary operator role; its own final reflect/Builder
// owner may reuse this exact emitter after checking the same live span.
func renderNativeProvedBoundedRepeat(e Emitter,site *checkedBoundedStringRepeat)string{
    if site==nil||site.call==nil||site.callee==nil||site.bytes<1||site.bytes>1<<28{return ""}
    n:=site.call
    if n.Ellipsis.IsValid()||len(n.Args)!=2||e.c.standardImportedFunc(e.p,n)!=site.callee{return ""}
    e.checkSiblingTrapOrder(n.Args,"original bounded Repeat operands mix calls and traps")
    source:=e.eval(n.Args[0],types.Typ[types.String])
    count:=""
    if site.builder==nil{
        if site.guard==nil||site.count==nil||e.floatPredicate(site.guard)!="IsNaN"{return ""}
        input:=repeatConversion(e.p,n.Args[1],types.Typ[types.Int])
        if !repeatExactVar(e.p,input,site.count){return ""}
        // Original finite guard bounds this exact float-to-Go-int cast.
        count="("+e.eval(input,types.Typ[types.Float64])+" as i64)"
    }else{
        if site.guard!=nil||site.count!=nil{return ""}
        // Preserve the actual Builder.Len sample and original count
        // subtraction; its separate same-source span proves the product.
        count=e.eval(n.Args[1],types.Typ[types.Int])
    }
    return "{ let _g_bounded_repeat_s = "+source+"; let _g_bounded_repeat_n = "+count+
        "; crate::go_string::repeat_proved_bound(_g_bounded_repeat_s, _g_bounded_repeat_n, "+strconv.FormatInt(site.bytes,10)+"usize) }"
}

func(q *nativeBinaryOperatorStringsReady) renderCall(e Emitter,n *ast.CallExpr)string{
    if !q.ready(e){return ""}
    site:=q.source.repeat
    switch{
    case n==site.guard:
        if e.floatPredicate(n)!="IsNaN"{e.reject(n,"original Repeat lost its real NaN guard")}
        q.guardUsed=true
        return e.emitFloatPredicate(n,"IsNaN")
    case n==site.call:
        code:=renderNativeProvedBoundedRepeat(e,site)
        if code==""{e.reject(n,"original Repeat lost its exact proved cast/count")}
        q.repeatUsed=true
        return code
    case q.source.splits[n]!=nil:
        if stringPartitionFor(e.c.standardImportedFunc(e.p,n))!=stringSplit{
            e.reject(n,"original binary callback lost actual stock Split")
        }
        code:=e.stringPartitionCall(n)
        if code==""{e.reject(n,"original binary callback has no actual native Split renderer")}
        q.splitsUsed[n]=true
        return code
    }
    return ""
}

func(q *nativeBinaryOperatorStringsReady) emitRuntime(c *Compiler){
    if q==nil{return}
    if !q.matchesInstalled(c)||!q.guardUsed||!q.repeatUsed||len(c.files["src/go_string.rs"])==0||
        strings.Contains(string(c.files["src/go_string.rs"]),"fn repeat_proved_bound("){
        fail("codegen","original binary string provider lost real owner or guarded Repeat emission")
    }
    for n:=range q.source.splits{if !q.splitsUsed[n]{fail("codegen","lost original binary Split emission")}}
    c.files["src/go_string.rs"]=append(c.files["src/go_string.rs"],nativeBoundedStringRepeatRuntime...)
}

// Stock string contents are raw bytes under either native string storage
// layout. The selected source proof establishes the final count/product
// invariant; no unproved arbitrary Repeat or host-OOM parity is claimed.
const nativeBoundedStringRepeatRuntime = `
pub(crate) fn repeat_proved_bound(s: Str, count: i64, limit: usize) -> Str {
    let count = usize::try_from(count).expect("proved nonnegative bounded Repeat count");
    let size = s.bytes().len().checked_mul(count)
        .filter(|&size| size <= limit)
        .expect("proved bounded Repeat size");
    if count == 1 { return s; }
    if size == 0 { return Str::default(); }
    Str::new(&s.bytes().repeat(count))
}
`
