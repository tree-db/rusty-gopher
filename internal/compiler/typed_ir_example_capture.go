package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "sort"
    "strings"
)

// A private, single-use render capability for the already checked source
// Example root. It cannot enter through the public CLI. It owns only
// the capture routing for actual canonical direct scalar Println calls;
// all stock/import/startup decisions remain the ordinary planner's.
type typedIRExampleCapturePlan struct {
    p *IRProgram
    q *typedIRInterfacePlanner
    b *typedIRInstanceBindings
    root *typedIRExampleSourceRoot
    stock *preparedTypedIRStock
    graph *typedIRInstanceGraph
    iter *typedIRIterStartup
    iterDue, initOrder []IRPackageID
    startupWritten bool
    bodies []*IRFunction
    snapshots []IRFunction
    sites map[typedIRFmtSite]IRInstr
    emitted map[typedIRFmtSite]bool
    started, finished bool
}

func typedIRExamplePrintSite(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,fmtPkg *types.Package) error {
    if i.Op!=IRCall || i.Callee!=0 || i.Symbol==0 || int(i.Symbol)>=len(p.Symbols) ||
        len(i.Inputs)!=1 || len(i.Results)!=0 || i.Ellipsis || i.Spread ||
        i.Receiver!=IRReceiverNone || i.Closure!=0 || len(i.Places)!=0 ||
        len(i.SelectCases)!=0 || i.SelectDefault || len(i.FieldPath)!=0 {
        return fmt.Errorf("private Example requires direct discarded scalar Println")
    }
    actual,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
    if !ok || actual.Origin()!=actual || actual.Pkg()!=fmtPkg ||
        fmtPkg.Scope().Lookup("Println")!=actual || checkTypedIRStockExternalInstance(p,b,i)!=nil {
        return fmt.Errorf("private Example requires actual canonical fmt.Println")
    }
    sig,ok:=actual.Type().(*types.Signature)
    if !ok || !irStdSignature(sig,true,[]types.Type{types.NewSlice(types.Universe.Lookup("any").Type())},
        []types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}) {
        return fmt.Errorf("private Example Println signature differs")
    }
    expr,_,_,found:=typedIRWorkerLocalSource(b,f,i.Span,func(expr ast.Expr)bool {
        call,ok:=ast.Unparen(expr).(*ast.CallExpr)
        if !ok || call.Ellipsis.IsValid(){return false}
        ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
        return ok && ref.Kind==typedIRDirectFunction && ref.Instance==i.Instance &&
            ref.Origin==actual && ref.Signature!=nil && types.Identical(ref.Signature,sig)
    })
    if !found || expr==nil{return fmt.Errorf("private Example missing actual Println call source")}
    call,_:=ast.Unparen(expr).(*ast.CallExpr)
    if call==nil{return fmt.Errorf("private Example missing actual Println source call")}
    plan,err:=q.standardInterfaceCall(i.Symbol)
    if err!=nil || plan==nil || plan.kind!=typedIRStdPrintln{
        return fmt.Errorf("private Example missing existing Println plan")
    }
    site:=typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}
    if _,ok:=q.fmtPieces[site];!ok{return fmt.Errorf("private Example missing existing checked formatter domain")}
    d,err:=q.nativeFmtDomainCensus(f)
    if err!=nil{return err}
    d.plan=plan
    values,boxes,err:=d.directStringPrintBoxes(i,"fmt.Println")
    if err!=nil{return err}
    if len(values)!=len(call.Args) || len(values)==0{return fmt.Errorf("private Example requires explicit scalar output arguments")}
    for j,v:=range values{
        actual,err:=irInterfaceValueType(p,f,boxes[j].Inputs[0])
        if err!=nil{return err}
        if actual!=types.Typ[types.Int] && actual!=types.Typ[types.String]{
            return fmt.Errorf("private Example output capture requires predeclared int/string")
        }
        if err:=d.value(v);err!=nil{return err}
    }
    return nil
}

// Rejoin the exact ordinary dependency-first, import-path-ordered
// source schedule. Do not infer it from the generated file ordering.
func typedIRExampleInitOrder(p *IRProgram)([]IRPackageID,error){
    if p==nil||len(p.InitPackages)!=len(p.Packages)-1{return nil,fmt.Errorf("different private Example source initialization order")}
    candidates:=make([]IRPackageID,0,len(p.Packages)-1)
    for i:=1;i<len(p.Packages);i++{
        pkg:=p.Packages[i]
        if pkg.ID!=IRPackageID(i)||pkg.Source==nil||pkg.Source.Type==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID{
            return nil,fmt.Errorf("different private Example source initialization package")
        }
        candidates=append(candidates,pkg.ID)
    }
    sort.Slice(candidates,func(i,j int)bool{return p.Packages[candidates[i]].Path<p.Packages[candidates[j]].Path})
    seen:=map[IRPackageID]bool{}
    var order []IRPackageID
    for len(order)<len(candidates){
        found:=false
        for _,id:=range candidates{
            if seen[id]{continue}
            ready:=true
            for _,dep:=range p.Packages[id].Source.Type.Imports(){
                if dep==nil{return nil,fmt.Errorf("different private Example source initialization import")}
                if child:=p.packageIDs[dep];child!=0&&!seen[child]{ready=false;break}
            }
            if ready{seen[id]=true;order=append(order,id);found=true;break}
        }
        if !found{return nil,fmt.Errorf("different private Example source initialization order")}
    }
    if !reflect.DeepEqual(order,p.InitPackages){return nil,fmt.Errorf("different private Example source initialization order")}
    return order,nil
}

// The genuine fmt closure includes the existing independently
// prepared iter allocation (fmt -> internal/fmtsort -> slices -> iter).
// Accept that one already issued stock action, never a generic action
// list, a missing action, a direct iterator provider, or an unowned effect.
func typedIRExampleIterAction(p *IRProgram,q *typedIRInterfacePlanner,actions []typedIRStockStartupAction)(*typedIRIterStartup,[]IRPackageID,error){
    if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q){
        return nil,nil,fmt.Errorf("different private Example stock startup owner")
    }
    if _,err:=typedIRExampleInitOrder(p);err!=nil{return nil,nil,err}
    due,err:=typedIRIterDuePackages(p)
    if err!=nil{return nil,nil,err}
    if len(due)==0{
        if len(actions)!=0||q.stock.iterStartup!=nil{return nil,nil,fmt.Errorf("unexpected private Example stock startup action")}
        return nil,nil,nil
    }
    if len(actions)!=1||q.stock.iterStartup==nil{return nil,nil,fmt.Errorf("missing exact private Example iter startup action")}
    action,ok:=actions[0].(*typedIRIterStartup)
    if !ok||action==nil||action!=q.stock.iterStartup||action.stock!=q.stock||action.facts==nil{
        return nil,nil,fmt.Errorf("different private Example iter startup action owner")
    }
    if len(action.dependencies)!=0||len(action.facts.typeUses)!=0{
        return nil,nil,fmt.Errorf("private Example iter startup cannot own direct iterator operations")
    }
    if !reflect.DeepEqual(due,action.due){return nil,nil,fmt.Errorf("different private Example iter startup due order")}
    owner,err:=action.startupOwner(p,q)
    if err!=nil{return nil,nil,err}
    if owner==nil||owner!=action.facts.stock||owner.Path()!="iter"||p.packageIDs[owner]!=0{
        return nil,nil,fmt.Errorf("different private Example canonical iter startup owner")
    }
    if err:=action.revalidate();err!=nil{return nil,nil,err}
    return action,append([]IRPackageID(nil),due...),nil
}

func buildTypedIRExampleCapture(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRExampleCapturePlan,error){
    if p==nil || !p.exampleSourceProofMode || p.exampleSourceRoot==nil || !typedIRExampleRootScope(p) {
        return nil,fmt.Errorf("private Example capture requires same finalized ordinary source root")
    }
    if q==nil || q.program!=p || q.stock==nil || !q.stock.matches(p,q) {
        return nil,fmt.Errorf("private Example capture requires same finalized ordinary stock transaction")
    }
    if q.familyBindings!=p.exampleSourceRoot.bindings || q.familyBindings==nil || q.inventoryPending {
        return nil,fmt.Errorf("private Example capture requires same finalized ordinary bound inventory")
    }
    iter,due,err:=typedIRExampleIterAction(p,q,q.stock.initializationActions())
    if err!=nil{return nil,err}
    order,err:=typedIRExampleInitOrder(p)
    if err!=nil{return nil,err}
    r:=p.exampleSourceRoot
    if err:=r.rejoinConcrete(p);err!=nil{return nil,err}
    b:=q.familyBindings
    if b.Graph.expanded!=len(b.Graph.instances) || b.Graph.archiveCutObservation!=nil{
        return nil,fmt.Errorf("private Example capture requires the complete actual concrete graph")
    }
    roots,err:=q.dynamicMethodRoots()
    if err!=nil || len(roots)!=0{return nil,fmt.Errorf("private Example capture requires no dynamic formatter/method callback demand")}
    fmtPkg,err:=q.actualStockPackage("fmt")
    if err!=nil || fmtPkg==nil || !fmtPkg.Complete() || !p.StockPaths["fmt"] || p.packageIDs[fmtPkg]!=0{
        return nil,fmt.Errorf("private Example missing actual stock fmt owner")
    }
    for _,pkg:=range p.Packages[1:]{
        if len(pkg.InitOrder)!=0 || len(pkg.InitFuncs)!=0 || pkg.InitFunction!=0{
            return nil,fmt.Errorf("private Example capture does not represent a source initializer")
        }
        for _,dep:=range pkg.Source.Type.Imports(){
            if p.packageIDs[dep]!=0{continue}
            if dep!=fmtPkg || !q.ownsStandardImport(pkg.Source.Type,dep){
                return nil,fmt.Errorf("private Example capture has unowned/non-fmt actual stock edge")
            }
        }
        for _,obj:=range pkg.Source.Info.Uses{
            if obj!=nil && obj.Pkg()==fmtPkg && obj!=fmtPkg.Scope().Lookup("Println"){
                return nil,fmt.Errorf("private Example capture has non-Println stock source use")
            }
        }
    }
    if err:=verifyTypedIR(p);err!=nil{return nil,err}
    t:=&typedIRExampleCapturePlan{p:p,q:q,b:b,root:r,stock:q.stock,graph:b.Graph,
        iter:iter,iterDue:due,initOrder:append([]IRPackageID(nil),order...),
        sites:map[typedIRFmtSite]IRInstr{},emitted:map[typedIRFmtSite]bool{}}
    for _,f:=range p.Functions{
        if f==nil || f.InitOwner || f.ManualAdapter!=0 || f.localResource!=nil{
            return nil,fmt.Errorf("private Example capture has nonordinary source body")
        }
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                // First envelope is synchronous local value/record/map/
                // closure/receiver calls. No range (including randomized
                // map range), deferred, native, interface, goroutine or
                // channel operation enters the captured execution.
                switch i.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRFuncRef,IRUnary,IRBinary,IRConvert,
                    IRCall,IRTuple,IRExtract,IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,
                    IRMake,IRNew,IRBox,IRMethodRef,IRComposite,IRMakeClosure,IRMapLookup,IRDelete,IRClear,IRIsNil:
                default:return nil,fmt.Errorf("private Example capture unsupported actual operation %v",i.Op)
                }
                if len(i.SelectCases)!=0 || i.SelectDefault{return nil,fmt.Errorf("private Example capture has alternate communication operands")}
                if i.Symbol==0{continue}
                if int(i.Symbol)>=len(p.Symbols){return nil,fmt.Errorf("private Example capture has invalid symbol")}
                row:=p.Symbols[i.Symbol]
                if row.Kind==IRSymbolBuiltin{
                    // The ordinary lowerer retains the actual builtin symbol
                    // even on dedicated pure/local value operations. Join
                    // that exact builtin, never generic builtin IRCall.
                    builtin,ok:=row.Object.(*types.Builtin)
                    known:=map[IROp]string{IRLen:"len",IRCap:"cap",IRMake:"make",IRNew:"new",IRAppend:"append",IRCopy:"copy",IRDelete:"delete",IRClear:"clear"}
                    if !ok||known[i.Op]==""||builtin.Name()!=known[i.Op]||types.Universe.Lookup(builtin.Name())!=builtin{
                        return nil,fmt.Errorf("private Example capture cannot route builtin call/output")
                    }
                    continue
                }
                if !row.External{continue}
                if err:=typedIRExamplePrintSite(p,b,q,f,i,fmtPkg);err!=nil{return nil,err}
                site:=typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}
                if _,dup:=t.sites[site];dup{return nil,fmt.Errorf("private Example duplicate capture site")}
                t.sites[site]=typedIRInterfaceInventoryCloneInstruction(i)
            }
        }
        t.bodies=append(t.bodies,f)
        t.snapshots=append(t.snapshots,typedIRInterfaceInventoryCloneBody(f))
    }
    if len(t.sites)==0{return nil,fmt.Errorf("private Example capture lacks actual scalar output")}
    return t,nil
}

func(t *typedIRExampleCapturePlan) recheck(p *IRProgram,q *typedIRInterfacePlanner)error{
    if t==nil||p==nil||q==nil||t.p!=p||t.q!=q||p.exampleCapture!=t||q.stock!=t.stock||
        q.familyBindings!=t.b||t.b.Graph!=t.graph||p.exampleSourceRoot!=t.root{
        return fmt.Errorf("different private Example capture transaction")
    }
    if !reflect.DeepEqual(p.InitPackages,t.initOrder){return fmt.Errorf("different finalized private Example initialization order")}
    now,err:=buildTypedIRExampleCapture(p,q)
    if err!=nil{return err}
    if now.iter!=t.iter||!reflect.DeepEqual(now.iterDue,t.iterDue)||!reflect.DeepEqual(now.initOrder,t.initOrder){
        return fmt.Errorf("different finalized private Example iter startup transaction")
    }
    if len(now.bodies)!=len(t.bodies){return fmt.Errorf("different actual private Example body roster")}
    for j,f:=range now.bodies{if f!=t.bodies[j]{return fmt.Errorf("different actual private Example body identity")}}
    if !reflect.DeepEqual(now.snapshots,t.snapshots)||
        !reflect.DeepEqual(now.sites,t.sites){return fmt.Errorf("different actual private Example capture body/site set")}
    return nil
}

func(t *typedIRExampleCapturePlan) start(p *IRProgram,q *typedIRInterfacePlanner)error{
    if t==nil||t.started{return fmt.Errorf("private Example capture requires one render")}
    if err:=t.recheck(p,q);err!=nil{return err}
    t.started=true
    return nil
}

func(t *typedIRExampleCapturePlan) reserve(e irRustEmitter,i IRInstr)error{
    if t==nil||!t.started||t.finished||e.p!=t.p||e.interfaces!=t.q||e.fn==nil||
        len(i.Inputs)!=1{return fmt.Errorf("different private Example capture renderer")}
    site:=typedIRFmtSite{fn:e.fn,format:0,pack:i.Inputs[0],symbol:i.Symbol}
    original,ok:=t.sites[site]
    if !ok || !reflect.DeepEqual(original,i) || t.emitted[site]{
        return fmt.Errorf("different or duplicate actual private Example capture site")
    }
    if _,ok:=t.q.fmtPieces[site];!ok{return fmt.Errorf("missing live Example formatter plan")}
    if err:=t.recheck(e.p,e.interfaces);err!=nil{return err}
    t.emitted[site]=true
    return nil
}

func(t *typedIRExampleCapturePlan) writeMain(e irRustEmitter,root *strings.Builder)error{
    if !t.started || t.finished || len(t.emitted)!=len(t.sites){return fmt.Errorf("missing complete private Example capture render")}
    if err:=t.recheck(e.p,e.interfaces);err!=nil{return err}
    if t.startupWritten{return fmt.Errorf("duplicate private Example startup schedule")}
    root.WriteString("fn main() {\n")
    start:=root.Len()
    if err:=e.writePackageInitializers(root);err!=nil{return err}
    want:=""
    if t.iter!=nil{
        var err error
        want,err=t.iter.startupCode(e)
        if err!=nil{return err}
    }
    if root.String()[start:]!=want{return fmt.Errorf("different actual private Example startup schedule")}
    t.startupWritten=true
    fmt.Fprintf(root,"    crate::go_typed_example::run(|| %s(), %s, %s, %s, %d, %s);\n}\n",
        e.symbol(t.root.symbol),rustByteLiteral(strings.TrimSpace(t.root.expected)),
        quote(t.p.Packages[t.root.pkg].Path),quote(t.p.Files[t.root.file].Path),
        t.root.symbol,quote(t.root.name))
    return nil
}

func(t *typedIRExampleCapturePlan) finish(out map[string][]byte)error{
    if !t.started||t.finished||!t.startupWritten||len(t.emitted)!=len(t.sites){return fmt.Errorf("incomplete private Example capture")}
    if err:=t.recheck(t.p,t.q);err!=nil{return err}
    _,asset:=out["src/go_iter_startup.rs"]
    _,receipt:=out["go2rust-stock-iter-init.json"]
    if (t.iter!=nil)!=asset || asset!=receipt{return fmt.Errorf("different actual private Example stock startup assets")}
    r:=t.root
    row:=struct{
        Schema string `json:"schema"`
        Package string `json:"package"`
        Go string `json:"go"`
        Name string `json:"name"`
        ExpectedSHA256 string `json:"expected_output_sha256"`
        Symbol IRSymbolID `json:"symbol"`
        PrintSites int `json:"print_sites"`
    }{"go2rust-private-original-example/v1",t.p.Packages[r.pkg].Path,
        t.p.Files[r.file].Path,r.name,fmt.Sprintf("%x",sha256.Sum256([]byte(r.expected))),r.symbol,len(t.sites)}
    raw,err:=json.Marshal(row);if err!=nil{return err}
    out["go2rust-private-original-example.json"]=append(raw,'\n')
    t.finished=true
    return nil
}

const typedIRExampleCaptureRuntime = `
use std::cell::RefCell;
use crate::go_interface::{FormatFault,InterfaceValue};
use crate::go_interface_std::{FormatKeys,print_bytes};
std::thread_local! {
    static OUT: RefCell<Option<Vec<u8>>> = const { RefCell::new(None) };
}
struct Clear;
impl Drop for Clear {
    fn drop(&mut self) {OUT.with(|out| {out.borrow_mut().take();});}
}
// Only the exact checked direct scalar Println site can call this path.
// Same formatter bytes and argument evaluation as the ordinary adapter,
// but no host stdout write takes place during the documentation example.
pub(crate) fn print_discard(args:&[InterfaceValue], newline:bool, keys:FormatKeys)->Result<(),FormatFault>{
    assert!(newline,"private Example requires Println");
    let bytes=print_bytes(args,newline,keys)?;
    OUT.with(|slot| slot.borrow_mut().as_mut().expect("private Example capture not active").extend_from_slice(&bytes));
    Ok(())
}
` + orderedExampleTrimRuntime + `
fn receipt(path:&std::ffi::OsStr,raw:&[u8]) {
    use std::io::Write;
    let mut output=std::fs::OpenOptions::new().write(true).create_new(true)
        .open(path).expect("create separate private Example receipt");
    output.write_all(raw).expect("write private Example receipt");
}
fn hex(v:&[u8])->String{
    use std::fmt::Write;
    let mut s=String::new();for byte in v{write!(&mut s,"{:02x}",byte).unwrap();}s
}
pub(crate) fn run(body:impl FnOnce(), expected:&[u8], pkg:&str, source:&str, symbol:u32, name:&str){
    OUT.with(|out|{
        let mut out=out.borrow_mut();
        assert!(out.is_none(),"nested private Example capture");
        *out=Some(Vec::new());
    });
    let _guard=Clear;
    body();
    let bytes=OUT.with(|slot| slot.borrow_mut().take().unwrap());
    if let Some(path)=std::env::var_os("GO2RUST_PRIVATE_EXAMPLE_PRETRIM"){
        assert!(bytes.len()<=65536,"private Example pretrim receipt exceeds observation budget");
        receipt(&path,&bytes);
    }
    assert_eq!(trim_space(&bytes),expected,"Go Example stdout differs");
    if let Some(path)=std::env::var_os("GO2RUST_PRIVATE_EXAMPLE_COMPLETION"){
        let row=format!("{{\"schema\":\"go2rust-private-original-example-runtime/v1\",\"package_hex\":\"{}\",\"source_hex\":\"{}\",\"name_hex\":\"{}\",\"symbol\":{},\"raw_bytes\":{},\"completed\":true}}\n",
            hex(pkg.as_bytes()),hex(source.as_bytes()),hex(name.as_bytes()),symbol,bytes.len());
        receipt(&path,row.as_bytes());
    }
}
`
