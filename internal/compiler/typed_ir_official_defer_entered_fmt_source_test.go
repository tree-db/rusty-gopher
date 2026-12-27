package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// The shared official source reader binds the exact Git blob, while
// this stricter original witness also preserves its physical file proof.
func typedIRPinnedOfficialDeferSource(t *testing.T)(string,[]byte){
    t.Helper()
    root,err:=filepath.EvalSymlinks(runtime.GOROOT())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("actual physical official SDK root",err)}
    filename:=filepath.Join(root,"test","defer.go")
    info,err:=os.Lstat(filename)
    if os.IsNotExist(err){t.Skip("optional upstream official defer.go fixture absent")}
    if err!=nil||!info.Mode().IsRegular(){t.Fatal("actual regular official source",err)}
    physical,err:=filepath.EvalSymlinks(filename)
    if err!=nil||physical!=filename{t.Fatal("actual canonical official source",err)}
    source,err:=typedIRReadableOfficialSourceRead(filename,"6731ab7ee8b0123a2a2fc64027cfebb115d49d45")
    if err!=nil{t.Fatal("could not authenticate pinned official defer.go",err)}
    if len(source)!=875||!bytes.HasPrefix(source,[]byte("// run\n\n")){t.Fatal("different actual Go1.26.3 official defer.go bytes")}
    return filename,source
}

// Untouched official Go source qualification only. This test does not
// build or execute the original native command or the generated Rust.
func TestTypedIRUntouchedOfficialDeferEnteredFmtSource(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    _,source:=typedIRPinnedOfficialDeferSource(t)
    fixture:=t.TempDir()
    const module="example.test/official-defer-entered-fmt"
    if err:=os.WriteFile(filepath.Join(fixture,"go.mod"),[]byte("module "+module+"\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(fixture,"main.go"),source,0600);err!=nil{t.Fatal(err)}
    p,err:=loadTypedIR(fixture,".","omit")
    if err!=nil||p==nil{t.Fatal("actual checked untouched source",err)}
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||q.familyBindings==nil{t.Fatal("actual ordinary formatter preparation",err)}
    b:=q.familyBindings
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    if pkg==nil||pkg.Info==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual official package import roster")}
    imported:=pkg.Type.Imports()[0]
    if imported.Path()!="fmt"||typedIRPlainPanicFmtLeaf(p,q,pkg.Type,imported){t.Fatal("actual mixed formatter import differs")}

    frames:=map[string]*IRFunction{}
    fmtSites:=map[typedIRPanicFmtSiteKey]IRInstr{}
    panicSites:=map[typedIRPanicFmtSiteKey]IRInstr{}
    deferSites:=map[typedIRPanicFmtSiteKey]IRInstr{}
    for _,f:=range p.Functions{
        if f.Decl!=nil&&f.Decl.Name!=nil{
            if frames[f.Decl.Name.Name]!=nil{t.Fatal("duplicate actual official function")}
            frames[f.Decl.Name.Name]=f
        }
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            key:=typedIRPanicFmtSiteKey{f,block.ID,j}
            row:=p.Symbols[i.Symbol]
            if i.Op==IRDefer{deferSites[key]=i}
            if row.Object==types.Universe.Lookup("panic"){panicSites[key]=i}
            if fn,ok:=row.Object.(*types.Func);ok&&fn.Pkg()==imported{fmtSites[key]=i}
        }}
    }
    if len(frames)!=7||len(fmtSites)!=4||len(panicSites)!=2||len(deferSites)!=2{t.Fatal("different actual official function/site census",len(frames),len(fmtSites),len(panicSites),len(deferSites))}
    proof,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,b,q)
    if !ok||proof==nil||proof.fmtReceipt==nil||len(proof.fmtReceipt.calls)!=4||!proof.fmtReceipt.ownsImport(p,q,b,pkg.Type,imported){t.Fatal("untouched source still lacks exact entered formatter receipt")}
    formatOwners:=map[*IRFunction]int{}
    for key,i:=range fmtSites{
        f:=key.f
        name:=p.Symbols[i.Symbol].Object.Name()
        want:="";spread:=false
        switch f{case frames["addInt"]:want="Sprint";case frames["addDotDotDot"]:want="Sprint";spread=true;case frames["test1"],frames["test2"]:want="Printf"}
        if i.Op!=IRCall||name!=want||i.Ellipsis!=spread||!proof.fmtReceipt.allows(p,q,b,f,key.block,key.index,i){t.Fatal("different exact actual official formatter call",name)}
        formatOwners[f]++;if formatOwners[f]!=1{t.Fatal("duplicate actual formatter owner")}
    }
    deferOwners:=map[*IRFunction]int{}
    for key,i:=range deferSites{
        deferOwners[key.f]++;if deferOwners[key.f]!=1{t.Fatal("duplicate actual defer owner")}
        want:=frames["addInt"];if key.f==frames["test2helper"]{want=frames["addDotDotDot"]}else if key.f!=frames["test1helper"]{t.Fatal("different actual defer owner")}
        if want==nil||i.Symbol!=want.Symbol||i.Instance!=want.Instance||len(i.Results)!=0||!proof.active[key.f]||!proof.active[want]{t.Fatal("different exact deferred registration/target")}
        // Bind the physical registration to the actual original checked
        // DeferStmt call, including the checked local loop argument.
        matched:=0
        ast.Inspect(key.f.Body,func(n ast.Node)bool{
            d,ok:=n.(*ast.DeferStmt);if !ok{return true}
            if p.Span(key.f.File,d.Call)!=i.Span&&p.Span(key.f.File,d)!=i.Span{return true}
            r,ok:=b.Graph.Resolve(key.f.Instance,d.Call.Fun)
            if !ok||r.Origin!=p.Symbols[i.Symbol].Object||r.Instance!=i.Instance||len(d.Call.Args)!=1{t.Fatal("different actual checked deferred call")}
            arg,ok:=ast.Unparen(d.Call.Args[0]).(*ast.Ident)
            if !ok||pkg.Info.Uses[arg]==nil||pkg.Info.TypeOf(arg)==nil||!types.Identical(pkg.Info.TypeOf(arg),types.Typ[types.Int]){t.Fatal("different actual checked loop argument")}
            matched++;return true
        })
        if matched!=1{t.Fatal("missing unique actual deferred source registration",matched)}
    }
    tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b,planner:q}
    if tx.get(p,b)==nil{t.Fatal("actual emission context transaction refused")}
    panicOwners:=map[*IRFunction]int{}
    for key,i:=range panicSites{
        panicOwners[key.f]++;if panicOwners[key.f]!=1{t.Fatal("duplicate actual panic owner")}
        if i.Op!=IRCall||(key.f!=frames["test1"]&&key.f!=frames["test2"])||proof.active[key.f]||typedIRPlainStringPanicScopeWithTransaction(p,q,tx,key.f)!=nil{t.Fatal("different completed-defer assertion branch context")}
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual untouched official source-only emitter",err)}
    raw:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(raw,"std::process::exit(2)")!=2||strings.Count(raw,"crate::go_interface_std::print_bytes(")!=2||
        strings.Count(raw,"crate::go_fmt_scalar::print_discard(")!=2||!strings.Contains(raw,"crate::typed_ir_goexit::with_defers"){t.Fatal("different actual emitted official fmt/defer/assertion source")}
    // Check the physical registrations, not just the presence of a
    // defer region wrapper. The target comes from the actual already
    // checked direct registration above, never an arbitrary text match.
    naming:=irRustEmitter{p:p}
    for key,op:=range deferSites{
        frame,target:=key.f,p.Function(op.Symbol)
        marker:="pub fn "+naming.unqualified(frame.Symbol)+"("
        if strings.Count(raw,marker)!=1{t.Fatal("actual unique emitted defer helper missing")}
        body:=raw[strings.Index(raw,marker):]
        if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
        const push="go_deferred.push(Box::new(move || {\n"
        if strings.Count(body,"crate::typed_ir_goexit::with_defers")!=1||strings.Count(body,push)!=1{
            t.Fatal("actual helper must own exactly one emitted defer registration",frame.Symbol)
        }
        tail:=body[strings.Index(body,push)+len(push):]
        end:=strings.Index(tail,"\n}));")
        if end<0{t.Fatal("actual defer queue closure termination missing",frame.Symbol)}
        queued:=tail[:end]
        targetCall:="let _ = "+naming.symbol(target.Symbol)+"("
        if strings.Count(queued,targetCall)!=1||strings.Count(body,targetCall)!=1{
            t.Fatal("actual emitted queue target differs from checked registration",frame.Symbol,target.Symbol)
        }
        other:=frames["addInt"];if other==target{other=frames["addDotDotDot"]}
        if strings.Contains(queued,naming.symbol(other.Symbol)+"("){t.Fatal("actual queue invokes another helper target")}
    }
    var manifest struct{Schema,Backend string; Files []Entry}
    if data:=p.Compiler.files["go2rust-manifest.json"];len(data)==0||json.Unmarshal(data,&manifest)!=nil||
        manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{t.Fatal("different actual source manifest")}
    entry:=manifest.Files[0]
    if filepath.Base(entry.Go)!="main.go"||entry.Rust!="src/go/main.rs"||entry.Package!=module||entry.Role!="production"||
        entry.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source)){t.Fatal("different exact original source mapping",entry)}
    got,err:=os.ReadFile(filepath.Join(fixture,"main.go"))
    if err!=nil||!bytes.Equal(got,source){t.Fatal("untouched original source bytes changed",err)}
}
