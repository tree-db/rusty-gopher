package compiler

import (
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

func TestTypedIRMathConstantImportActualOwners(t *testing.T){
    typedIRMathPureTestProfile(t)
    for _,tc:=range []struct{name,source string}{
        {"qualified",`package main
import "math"
func bound(x int) int { return math.MaxInt - x }
func main(){ println(bound(7),math.Pi) }
`},
        {"alias",`package main
import m "math"
func main(){ println(m.MaxUint32,m.SmallestNonzeroFloat64) }
`},
        {"dot",`package main
import . "math"
func main(){ println(MinInt,MaxInt) }
`},
        {"untyped-promotion",`package main
import "math"
const x=math.MaxInt32+0.5
const y=0.5+math.MaxInt16
func main(){println(float64(x),float64(y))}
`},
        {"contextual",`package main
import "math"
func main(){
 var p float32=math.Pi
 var n uint64=math.MaxUint64
 println(p,n)
}
`},

    }{t.Run(tc.name,func(t *testing.T){
        p,dir,actual:=typedIRMathPureTestProgram(t,tc.source)
        typedIRMathPureTestLower(t,p)
        q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
        src:=p.SourcePackage(1)
        if err!=nil||q==nil||q.stock!=actual||q.receipt!=nil||len(q.owners)!=0||
            len(q.constantOwners)!=1||q.constantReceipt==nil||q.constantOwners[src.Type]==nil||
            len(q.constantOwners[src.Type].uses)!=2||q.ownsStandardImport(src.Type,actual)||
            !q.ownsConstantStandardImport(src.Type,actual)||q.revalidate()!=nil{
            t.Fatal("different independent actual math source-only role",err)
        }
        if tc.name=="qualified"{
            owner:=q.constantOwners[src.Type]
            reject:=func(label string){
                t.Helper()
                if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied math source-only receipt admitted",label)}
            }
            for id,use:=range owner.uses{
                if use.object.Name()!="MaxInt"{continue}
                old:=src.Info.Uses[id]
                src.Info.Uses[id]=types.NewConst(id.Pos(),actual,use.object.Name(),use.object.Type(),use.object.Val())
                reject("copied const identity")
                src.Info.Uses[id]=old
                tv:=src.Info.Types[use.expr];wrong:=tv;wrong.Value=constant.MakeInt64(1)
                src.Info.Types[use.expr]=wrong
                reject("copied checked constant value")
                src.Info.Types[use.expr]=tv
                delete(src.Info.Uses,id)
                reject("removed actual source use")
                src.Info.Uses[id]=old
            }
            for spec:=range owner.imports{
                old:=spec.Path.Value;spec.Path.Value="\"different\""
                reject("copied import source")
                spec.Path.Value=old
            }
            delete(q.constantOwners,src.Type)
            reject("missing source-only owner")
            q.constantOwners[src.Type]=owner
            if q.revalidate()!=nil||!q.ownsConstantStandardImport(src.Type,actual){t.Fatal("restored exact constant source not admitted")}
        }
        if tc.name=="untyped-promotion"{
            owner:=q.constantOwners[src.Type]
            for _,use:=range owner.uses{
                tv:=src.Info.Types[use.expr]
                if !types.Identical(tv.Type,types.Typ[types.UntypedFloat])||
                    tv.Value.Kind()!=constant.Int||
                    tv.Value.ExactString()!=use.object.Val().ExactString(){
                    t.Fatal("missing actual exact untyped promotion",tv.Type,tv.Value)
                }
                wrong:=tv
                wrong.Value=constant.BinaryOp(tv.Value,token.ADD,constant.MakeInt64(1))
                src.Info.Types[use.expr]=wrong
                if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied unequal untyped promotion admitted")}
                src.Info.Types[use.expr]=tv
                wrong=tv;wrong.Value=constant.ToFloat(tv.Value)
                src.Info.Types[use.expr]=wrong
                if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied equal numeric but wrong kind admitted")}
                src.Info.Types[use.expr]=tv
                wrong=tv;wrong.Type=use.object.Type();wrong.Value=use.object.Val()
                src.Info.Types[use.expr]=wrong
                if _,e:=q.checkedConstantExpression(q.constantReceipt,src.Info,use.expr,use.object);e!=nil{t.Fatal("copied original context not independently valid",e)}
                if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied stale original contextual receipt admitted")}
                src.Info.Types[use.expr]=tv
            }
            if q.revalidate()!=nil||!q.ownsConstantStandardImport(src.Type,actual){t.Fatal("restored exact untyped promotion")}
        }
        if tc.name=="contextual"{
            owner:=q.constantOwners[src.Type]
            seen:=map[string]bool{}
            for _,use:=range owner.uses{
                tv:=src.Info.Types[use.expr]
                wrong:=tv
                switch use.object.Name(){
                case "Pi":
                    if !types.Identical(tv.Type,types.Typ[types.Float32]){t.Fatal("missing actual checked binary32 contextual constant",tv.Type)}
                    wrong.Value=constant.MakeFloat64(3)
                case "MaxUint64":
                    if !types.Identical(tv.Type,types.Typ[types.Uint64]){t.Fatal("missing actual checked uint64 contextual constant",tv.Type)}
                    wrong.Value=constant.MakeUint64(^uint64(0)-1)
                default:t.Fatal("unexpected actual contextual constant",use.object)
                }
                seen[use.object.Name()]=true
                src.Info.Types[use.expr]=wrong
                if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied contextual constant admitted",use.object)}
                src.Info.Types[use.expr]=tv
                if use.object.Name()=="Pi"{
                    // This is a different *representable* contextual
                    // type/value, not a failed representation check.
                    // Fresh value proof alone can admit it; the prior
                    // exact per-source receipt must still refuse.
                    wrong=tv;wrong.Type=types.Typ[types.Float64];wrong.Value=use.object.Val()
                    src.Info.Types[use.expr]=wrong
                    if _,e:=q.checkedConstantExpression(q.constantReceipt,src.Info,use.expr,use.object);e!=nil{t.Fatal("copied alternate context not independently representable",e)}
                    if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied representable alternate contextual receipt admitted")}
                    src.Info.Types[use.expr]=tv
                }
                if use.object.Name()=="MaxUint64"{
                    wrong=tv;wrong.Type=types.Typ[types.Uint32]
                    src.Info.Types[use.expr]=wrong
                    if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied unrepresentable contextual width admitted")}
                    src.Info.Types[use.expr]=tv
                }
            }
            if len(seen)!=2||q.revalidate()!=nil||!q.ownsConstantStandardImport(src.Type,actual){t.Fatal("restored actual contextual source proof")}
        }
        out:=filepath.Join(t.TempDir(),"source")
        if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual ordinary constant-only production source emission",status)}
    })}
}
func TestTypedIRMathConstantImportAdjacentRefusals(t *testing.T){
    typedIRMathPureTestProfile(t)
    for _,tc:=range []struct{name,source string}{
        {"blank",`package main
import _ "math"
func main(){}
`},
        {"dormant-operation",`package main
import "math"
func dormant(x float64){println(math.Abs(x))}
func main(){println(math.Pi)}
`},
        {"dormant-retained",`package main
import "math"
func dormant(){ _=math.Abs }
func main(){println(math.Pi)}
`},
        {"unknown-active",`package main
import "math"
func main(){println(math.Floor(1.0),math.Pi)}
`},
    }{t.Run(tc.name,func(t *testing.T){
        p,_,_:=typedIRMathPureTestProgram(t,tc.source)
        typedIRMathPureTestLower(t,p)
        if q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile);err==nil||q!=nil{t.Fatal("unproved math operation/source-only import admitted",err)}
    })}
    p,_,actual:=typedIRMathPureTestProgram(t,`package main
import "math"
func main(){println(math.MaxInt)}
`)
    typedIRMathPureTestLower(t,p)
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q==nil{t.Fatal(err)}
    src:=p.SourcePackage(1)
    owner:=q.constantOwners[src.Type]
    for id,use:=range owner.uses{
        original:=src.Info.Uses[id]
        src.Info.Uses[id]=types.NewVar(id.Pos(),actual,use.object.Name(),use.object.Type())
        if q.revalidate()==nil||q.ownsConstantStandardImport(src.Type,actual){t.Fatal("copied math state observation admitted")}
        src.Info.Uses[id]=original
    }
    if q.revalidate()!=nil{t.Fatal("restored actual source")}
}
func TestTypedIRMathConstantImportDistinctActiveAndSourceRoles(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,text:=range map[string]string{
        "go.mod":"module example.test/math-constant-owner\n\ngo 1.23\n",
        "main.go":`package main
import("math";"example.test/math-constant-owner/limit")
func main(){x:=-2.0;println(math.Abs(x),limit.Value(x))}
`,
        "limit/limit.go":`package limit
import "math"
func Value(x float64)float64{return x+math.Pi}
`,
    }{
        dst:=filepath.Join(dir,name)
        if err:=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(dst,[]byte(text),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    typedIRMathPureTestLower(t,p)
    var main,limit *Package
    for _,row:=range p.Packages[1:]{
        if row.Source.Type.Path()=="example.test/math-constant-owner"{main=row.Source}
        if row.Source.Type.Path()=="example.test/math-constant-owner/limit"{limit=row.Source}
    }
    q,err:=prepareTypedIRMathPureProvider(p,p.StockProfile)
    if err!=nil||q==nil||main==nil||limit==nil||q.stock==nil||q.receipt==nil||
        len(q.owners)!=1||len(q.constantOwners)!=1||!q.ownsStandardImport(main.Type,q.stock)||
        q.ownsConstantStandardImport(main.Type,q.stock)||q.ownsStandardImport(limit.Type,q.stock)||
        !q.ownsConstantStandardImport(limit.Type,q.stock){t.Fatal("distinct actual math operation/source-only owners",err)}
    var active IRInstr
    var other *IRFunction
    bi,bj:=-1,-1
    for _,f:=range p.Functions{
        src:=p.SourcePackage(f.Package)
        for b:=range f.Blocks{for j,i:=range f.Blocks[b].Instrs{
            if src==main&&i.Op==IRCall&&q.symbol(i.Symbol)!=nil&&q.symbol(i.Symbol).Pkg()==q.stock{
                if active.Symbol!=0||q.symbol(i.Symbol).Name()!="Abs"{t.Fatal("different exact actual math call")}
                active=i
            }
            if src==limit&&i.Op==IRBinary&&i.Token==token.ADD{
                if other!=nil||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("different physical constant-bound source row")}
                other=f;bi,bj=b,j
            }
        }}
    }
    if active.Symbol==0||other==nil{t.Fatal("missing actual active and source-only physical witness")}
    old:=other.Blocks[bi].Instrs[bj]
    copied:=active;copied.Span=old.Span
    copied.Inputs=[]IRValueID{old.Inputs[0]}
    copied.Results=append([]IRValueID(nil),old.Results...)
    other.Blocks[bi].Instrs[bj]=copied
    // Independently witness copied demand even if a stricter ordinary
    // verifier also refuses this cross-frame control.
    ordinary:=verifyTypedIR(p)
    t.Logf("copied actual Abs call ordinary verifier: %v",ordinary)
    if q.revalidate()==nil||q.ownsConstantStandardImport(limit.Type,q.stock){t.Fatal("copied physical math demand under constant source-only role admitted")}
    e:=irRustEmitter{p:p,fn:other}
    if _,handled,err:=q.instruction(e,copied);!handled||err==nil{t.Fatal("constant role acquired direct math dispatch",err)}
    other.Blocks[bi].Instrs[bj]=old
    if verifyTypedIR(p)!=nil||q.revalidate()!=nil||!q.ownsConstantStandardImport(limit.Type,q.stock){t.Fatal("restored actual mixed math proof")}
    out:=filepath.Join(t.TempDir(),"source")
    if status:=runTypedIR(dir,".",out,"none","","omit");status!=0{t.Fatal("actual distinct math roles production emission",status)}
}

