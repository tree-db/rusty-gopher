package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRItoaUnitLibrary=`package parts
import decimal "strconv"
func pair(a,b int)string{
 x:=decimal.Itoa(a)
 y:=decimal.Itoa(b)
 decimal.Itoa(a)
 return x+":"+y
}
func decimalText(n int)string{return decimal.Itoa(n)}
`
const typedIRItoaUnitTests=`package parts
import("testing";"strconv")
func TestSignedLimits(t *testing.T){
 if pair(-9223372036854775808,9223372036854775807)!="-9223372036854775808:9223372036854775807"{t.Error("limits")}
 if decimalText(0)!="0"||decimalText(-42)!="-42"{t.Error("sign")}
}
func TestDirect(t *testing.T){
 if strconv.Itoa(123)!="123"||pair(10,-9)!="10:-9"{t.Error("direct")}
}
`

func typedIRItoaUnitTestOwner(t *testing.T,p *IRProgram,b *typedIRInstanceBindings)(*typedIRNumErrorOwner,error){
    t.Helper()
    q:=newTypedIRInterfacePlanner(p)
    if q==nil{t.Fatal("missing actual unit source planner")}
    q.familyBindings=b
    s:=&preparedTypedIRStock{program:p,owner:q,bindings:b,profile:p.StockProfile}
    o,err:=s.prepareNumErrors()
    if err==nil{q.stock=s;q.nativeNumError=o}
    return o,err
}
func TestTypedIRStockItoaOriginalUnitSource(t *testing.T){
    dir,p,b:=typedIRStringDirectUnitLoad(t,typedIRItoaUnitLibrary,typedIRItoaUnitTests)
    o,err:=typedIRItoaUnitTestOwner(t,p,b)
    if err!=nil||o==nil||o.unitItoa==nil||len(o.unitItoa.sites)!=5||len(p.TestRoots)!=2||o.revalidate()!=nil{
        t.Fatal("different actual ordinary unit Itoa receipt",err)
    }
    r:=o.unitItoa
    discarded:=0
    var first,second *typedIRCheckedExternalFunctionSite
    for point,site:=range r.sites{
        if !o.owns(p,site.source.Type,o.stock)||o.checkItoa(point.f,site.instruction)!=nil{t.Fatal("missing final actual unit Itoa owner")}
        if len(site.instruction.Results)==0{discarded++}
        if site.caller.Decl!=nil&&site.caller.Decl.Name.Name=="pair"&&len(site.instruction.Results)!=0{
            if first==nil{first=site}else{second=site}
        }
    }
    if discarded!=1||first==nil||second==nil||first.block!=second.block{t.Fatal("different actual paired samples")}
    if first.index>second.index{first,second=second,first}
    t.Run("copied-earlier-int",func(t *testing.T){
        f:=second.caller
        prior:=f.Blocks[second.block].Instrs[second.index]
        changed:=prior
        changed.Inputs=append([]IRValueID(nil),prior.Inputs...)
        changed.Inputs[0]=first.instruction.Inputs[0]
        f.Blocks[second.block].Instrs[second.index]=changed
        ordinary:=verifyTypedIR(p)
        _,freshErr:=r.checkedSite(f,second.block,second.index)
        stale:=o.revalidate()
        f.Blocks[second.block].Instrs[second.index]=prior
        if ordinary!=nil||freshErr==nil||stale==nil||verifyTypedIR(p)!=nil||o.revalidate()!=nil{t.Fatal("copied earlier same-type operand",ordinary,freshErr,stale)}
    })
    t.Run("copied-testing-profile",func(t *testing.T){
        old:=p.TestingProfile
        p.TestingProfile=append([]byte(nil),old...);p.TestingProfile[0]^=1
        _,freshErr:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        p.TestingProfile=old
        if freshErr==nil||stale==nil||o.revalidate()!=nil{t.Fatal("damaged profile acquired unit owner",freshErr,stale)}
    })
    t.Run("copied-test-root",func(t *testing.T){
        old:=p.TestRoots[0].Name;p.TestRoots[0].Name="TestDifferent"
        _,freshErr:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        p.TestRoots[0].Name=old
        if freshErr==nil||stale==nil||o.revalidate()!=nil{t.Fatal("damaged root acquired unit owner",freshErr,stale)}
    })
    t.Run("detached-use",func(t *testing.T){
        id:=ast.NewIdent("Itoa");r.source.Info.Uses[id]=o.itoa
        _,freshErr:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        delete(r.source.Info.Uses,id)
        if freshErr==nil||stale==nil||o.revalidate()!=nil{t.Fatal("detached stock use acquired unit owner",freshErr,stale)}
    })
    t.Run("copied-file-row",func(t *testing.T){
        old:=p.Packages[1].Files
        p.Packages[1].Files=append(append([]IRFileID(nil),old...),old[0])
        _,e:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        p.Packages[1].Files=old
        if e==nil||stale==nil||o.revalidate()!=nil{t.Fatal("detached source file row",e,stale)}
    })
    t.Run("copied-unused-alias-import",func(t *testing.T){
        file:=r.source.Files[0]
        alias:=ast.NewIdent("unusedDecimal")
        spec:=&ast.ImportSpec{Name:alias,Path:&ast.BasicLit{Kind:token.STRING,Value:`"strconv"`}}
        r.source.Info.Defs[alias]=types.NewPkgName(token.NoPos,r.source.Type,alias.Name,o.stock)
        old:=file.Imports
        file.Imports=append(append([]*ast.ImportSpec(nil),old...),spec)
        _,e:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        file.Imports=old;delete(r.source.Info.Defs,alias)
        if e==nil||stale==nil||o.revalidate()!=nil{t.Fatal("unused detached canonical import",e,stale)}
    })
    t.Run("copied-nil-import",func(t *testing.T){
        file:=r.source.Files[0];old:=file.Imports
        file.Imports=append(append([]*ast.ImportSpec(nil),old...),nil)
        _,e:=prepareTypedIRItoaUnitReceipt(o);stale:=o.revalidate()
        file.Imports=old
        if e==nil||stale==nil||o.revalidate()!=nil{t.Fatal("nil copied import",e,stale)}
    })
    out:=filepath.Join(t.TempDir(),"emitted")
    if status:=runTypedIR(dir,".",out,"none","","unit");status!=0{t.Fatal("actual ordinary Itoa unit source translation",status)}
    var code []byte
    if err:=filepath.WalkDir(filepath.Join(out,"src"),func(path string,d os.DirEntry,e error)error{
        if e!=nil{return e}
        if !d.IsDir()&&strings.HasSuffix(path,".rs"){raw,e:=os.ReadFile(path);if e!=nil{return e};code=append(code,raw...)}
        return nil
    });err!=nil{t.Fatal(err)}
    if strings.Count(string(code),`format!("{}", `)<4||!strings.Contains(string(code),"TestSignedLimits")||!strings.Contains(string(code),"TestDirect"){
        t.Fatal("different actual emitted source decimal/test roster")
    }
}
func TestTypedIRStockItoaOriginalUnitAdjacentRefusals(t *testing.T){
    for _,row:=range []struct{name,lib,tests string}{
        {"startup",typedIRItoaUnitLibrary+`var early=decimalText(1)
`,typedIRItoaUnitTests},
        {"startup-unknown",typedIRItoaUnitLibrary+`func init(){f:=decimalText;println(f(5))}
`,typedIRItoaUnitTests},
        {"startup-async",typedIRItoaUnitLibrary+`func init(){go decimalText(1)}
`,typedIRItoaUnitTests},
        {"test-spawn",typedIRItoaUnitLibrary,strings.Replace(typedIRItoaUnitTests,"func TestDirect(t *testing.T){","func TestDirect(t *testing.T){go decimalText(1);",1)},
        {"dormant",typedIRItoaUnitLibrary+`func dormant(a int)string{return decimal.Itoa(a)}
`,typedIRItoaUnitTests},
        {"retained",typedIRItoaUnitLibrary+`func retained(a int)string{f:=decimal.Itoa;return f(a)}
`,strings.Replace(typedIRItoaUnitTests,"func TestDirect(t *testing.T){","func TestDirect(t *testing.T){println(retained(1));",1)},
        {"other-stock",typedIRItoaUnitLibrary+`func other(a int64)string{return decimal.FormatInt(a,10)}
`,strings.Replace(typedIRItoaUnitTests,"func TestDirect(t *testing.T){","func TestDirect(t *testing.T){println(other(1));",1)},
        {"dot-stock",strings.ReplaceAll(strings.Replace(typedIRItoaUnitLibrary,"decimal \"strconv\""," . \"strconv\"",1),"decimal.Itoa","Itoa"),typedIRItoaUnitTests},
    }{
        t.Run(row.name,func(t *testing.T){
            _,p,b:=typedIRStringDirectUnitLoad(t,row.lib,row.tests)
            got,e:=typedIRItoaUnitTestOwner(t,p,b)
            if e==nil||got!=nil{t.Fatal("different broader unit source acquired Itoa owner",row.name,e)}
        })
    }
}

func TestTypedIRStockItoaOriginalUnitUninvokedReference(t *testing.T){
    // Retaining an ordinary local function value selects the checked
    // body and IRFuncRef, but does not invoke that body from a Test.
    library:=typedIRItoaUnitLibrary+`func uninvoked(n int)string{return decimal.Itoa(n)}
`
    tests:=strings.Replace(typedIRItoaUnitTests,"func TestDirect(t *testing.T){",
        "func TestDirect(t *testing.T){saved:=uninvoked;if saved==nil{t.Error(\"retained\")};",1)
    _,p,b:=typedIRStringDirectUnitLoad(t,library,tests)
    possible,err:=typedIRMathPureUnitReach(p,p.StockProfile)
    if err!=nil{t.Fatal("actual broad Test reach",err)}
    direct,err:=typedIRItoaUnitInvocationReach(p,b,possible)
    if err!=nil{t.Fatal("actual direct Test invocation reach",err)}
    var dormant *IRFunction
    var refCount int
    for _,f:=range p.Functions{
        if f.Decl!=nil&&f.Decl.Name.Name=="uninvoked"{dormant=f;break}
    }
    if dormant==nil||!possible[dormant.Symbol]||direct[dormant.Symbol]{t.Fatal("uninvoked function did not distinguish the two actual root graphs")}
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Symbol==dormant.Symbol{
            if i.Op!=IRFuncRef{t.Fatal("unexpected actual invocation of retained-only function",i)}
            refCount++
        }
    }}}
    if refCount!=1{t.Fatal("missing actual retained ordinary IRFuncRef",refCount)}
    got,e:=typedIRItoaUnitTestOwner(t,p,b)
    if e==nil||got!=nil{t.Fatal("uninvoked local reference acquired direct Itoa unit owner",e)}

    // A copied valid local invocation spelling the other function in
    // source cannot convert its existing reference into entry authority.
    count:=0
    for _,f:=range p.Functions{for j:=1;j<len(f.Blocks);j++{for k,i:=range f.Blocks[j].Instrs{
        target:=p.Function(i.Symbol)
        if i.Op!=IRCall||target==nil||target.Decl==nil||target.Decl.Name.Name!="decimalText"{continue}
        changed:=i
        changed.Symbol,changed.Instance=dormant.Symbol,dormant.Instance
        f.Blocks[j].Instrs[k]=changed
        ordinary:=verifyTypedIR(p)
        _,freshErr:=typedIRItoaUnitInvocationReach(p,b,possible)
        f.Blocks[j].Instrs[k]=i
        if ordinary!=nil||freshErr==nil||verifyTypedIR(p)!=nil{t.Fatal("copied local direct invocation origin",ordinary,freshErr)}
        count++
    }}}
    if count==0{t.Fatal("missing ordinary direct local invocation control")}
}

func TestTypedIRStockItoaOriginalUnitCFGInvocation(t *testing.T){
    library:=typedIRItoaUnitLibrary+`func cfgOnly(n int)string{return decimal.Itoa(n)}
`
    for _,row:=range []struct{name,body string;reachable bool}{
        // The lowerer retains a real physical disconnected block after
        // an unconditional return. Mere source presence is insufficient.
        {"disconnected",`return
 cfgOnly(7)`,false},
        // This initial proof is static CFG reachability, not abstract
        // interpretation of dynamic branch values or runtime behavior.
        {"conditional",`flag:=false
 if flag{cfgOnly(7)}`,true},
    }{
        t.Run(row.name,func(t *testing.T){
            tests:=typedIRItoaUnitTests+"\nfunc TestCFG(t *testing.T){"+row.body+"\n}\n"
            _,p,b:=typedIRStringDirectUnitLoad(t,library,tests)
            possible,err:=typedIRMathPureUnitReach(p,p.StockProfile)
            if err!=nil{t.Fatal("actual broad Test reach",err)}
            var target,testRoot *IRFunction
            for _,f:=range p.Functions{
                if f.Decl==nil{continue}
                switch f.Decl.Name.Name{case "cfgOnly":target=f;case "TestCFG":testRoot=f}
            }
            if target==nil||testRoot==nil||!possible[target.Symbol]{t.Fatal("missing actual source-selected possible target")}
            cfg,ok:=typedIRStaticCallableReach(testRoot,0)
            if !ok{t.Fatal("invalid actual Test CFG")}
            edges:=0
            for _,block:=range testRoot.Blocks[1:]{for _,i:=range block.Instrs{
                if i.Op==IRCall&&i.Symbol==target.Symbol{
                    if cfg[block.ID]!=row.reachable||i.Instance!=target.Instance{t.Fatal("different actual entry CFG invocation block",block.ID)}
                    edges++
                    t.Logf("actual Test direct invocation block %d entry-reachable=%t (target %s)",block.ID,cfg[block.ID],target.Decl.Name.Name)
                }
            }}
            if edges!=1{t.Fatal("missing retained actual direct local invocation",edges)}
            direct,e:=typedIRItoaUnitInvocationReach(p,b,possible)
            if e!=nil{t.Fatal("actual direct Test invocation graph",e)}
            got,e:=typedIRItoaUnitTestOwner(t,p,b)
            if row.reachable{
                if !direct[target.Symbol]||e!=nil||got==nil||got.unitItoa==nil||got.revalidate()!=nil{t.Fatal("reachable static branch lost actual Itoa unit owner",e)}
            }else{
                t.Logf("actual disconnected invocation strict reach=%t, provider admitted=%t, error=%v",direct[target.Symbol],e==nil&&got!=nil,e)
                if direct[target.Symbol]||e==nil||got!=nil{
                    t.Fatal("disconnected local invocation acquired actual direct Itoa Test owner",e)
                }
            }
        })
    }
}

func TestTypedIRStockItoaOriginalUnitUniqueInvocation(t *testing.T){
    // Distinct lexical calls to the same zero-result local function
    // must remain valid; a second physical row claiming one of those
    // exact source calls must not inherit its entry authority.
    library:=typedIRItoaUnitLibrary+`func side(n int){decimal.Itoa(n)}
`
    tests:=typedIRItoaUnitTests+`
func TestDistinctInvocations(t *testing.T){side(8);side(9)}
`
    _,p,b:=typedIRStringDirectUnitLoad(t,library,tests)
    o,err:=typedIRItoaUnitTestOwner(t,p,b)
    if err!=nil||o==nil||o.unitItoa==nil||o.revalidate()!=nil{t.Fatal("actual distinct lexical invocation owner",err)}
    possible,err:=typedIRMathPureUnitReach(p,p.StockProfile)
    if err!=nil{t.Fatal("actual broad Test reach",err)}
    var target,caller *IRFunction
    for _,f:=range p.Functions{
        if f.Decl==nil{continue}
        switch f.Decl.Name.Name{case "side":target=f;case "TestDistinctInvocations":caller=f}
    }
    if target==nil||caller==nil||!possible[target.Symbol]{t.Fatal("missing actual local caller and callee")}
    var block IRBlockID
    index:=-1
    count:=0
    var first IRInstr
    for _,bb:=range caller.Blocks[1:]{for j,i:=range bb.Instrs{
        if i.Op!=IRCall||i.Symbol!=target.Symbol{continue}
        if i.Instance!=target.Instance||len(i.Results)!=0{t.Fatal("different actual zero-result local invocation",i)}
        count++
        if index<0{block,index,first=bb.ID,j,i}else if i.Span==first.Span{t.Fatal("distinct source calls share an unexpected span")}
    }}
    if count!=2||index<0{t.Fatal("missing exact two distinct original calls",count)}
    old:=caller.Blocks[block].Instrs
    copied:=append(append([]IRInstr(nil),old[:index+1]...),typedIRMethodSiteCloneInstruction(first))
    copied=append(copied,old[index+1:]...)
    caller.Blocks[block].Instrs=copied
    ordinary:=verifyTypedIR(p)
    _,freshErr:=typedIRItoaUnitInvocationReach(p,b,possible)
    stale:=o.revalidate()
    caller.Blocks[block].Instrs=old
    if ordinary!=nil{t.Fatal("copied resultless local call was not ordinary verifier-valid",ordinary)}
    if verifyTypedIR(p)!=nil||o.revalidate()!=nil{t.Fatal("restored distinct invocation lost exact source owner")}
    t.Logf("actual copied matching source/target local IRCall ordinary-valid=true, fresh reach admitted=%t, prepared owner admitted=%t",freshErr==nil,stale==nil)
    if freshErr==nil||stale==nil{t.Fatal("duplicate physical local call claimed one source invocation",freshErr,stale)}
}
