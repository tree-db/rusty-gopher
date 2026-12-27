package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "math"
    "path/filepath"
    "testing"
)

// Source characterization only. This test does not add Ldexp to the
// provider, emit a target, execute the native function, or grant the
// unentered architecture-stub body any authority.
func TestTypedIRMathLdexpSelectedSourceEvidence(t *testing.T){
    typedIRMathPureTestProfile(t)
    p,_,actual:=typedIRMathPureTestProgram(t,`package main
import "math"
type sample float64
func scale[T ~float64](x T,n int)float64{return math.Ldexp(float64(x),n)}
func row(x float64,n int){println(math.Ldexp(x,n));math.Ldexp(x,n);println(scale(sample(x),n))}
func main(){row(0.375,-14)}
`)
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{
        t.Fatal("different actual ordinary selected signed int width")
    }
    exported,ok:=actual.Scope().Lookup("Ldexp").(*types.Func)
    if !ok||exported.Pkg()!=actual||!irStdSignature(typedIRSignatureWithoutReceiver(exported.Type()),false,
        []types.Type{types.Typ[types.Float64],types.Typ[types.Int]},[]types.Type{types.Typ[types.Float64]}){
        t.Fatal("different actual checked Ldexp signature")
    }
    calls,discarded:=0,0
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=exported{continue}
                if i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||len(i.Inputs)!=2||len(i.Results)>1||
                    i.Type==0||int(i.Type)>=len(p.Types){t.Fatal("different actual direct Ldexp site")}
                if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
                a,c:=typedIRStockFunctionSignatures(exported,p.Types[i.Type].Go)
                if a==nil||c==nil||!types.Identical(a,c){t.Fatal("different concrete Ldexp callable signature")}
                for index,kind:=range []types.BasicKind{types.Float64,types.Int}{
                    id:=i.Inputs[index]
                    if id==0||int(id)>=len(f.Values){t.Fatal("invalid actual Ldexp operand")}
                    ty:=f.Values[id].Type
                    if ty==0||int(ty)>=len(p.Types)||!types.Identical(p.Types[ty].Go,types.Typ[kind]){t.Fatal("different actual Ldexp operand type",index)}
                }
                if len(i.Results)==1{
                    id:=i.Results[0]
                    if id==0||int(id)>=len(f.Values){t.Fatal("invalid actual Ldexp result")}
                    ty:=f.Values[id].Type
                    if ty==0||int(ty)>=len(p.Types)||!types.Identical(p.Types[ty].Go,types.Typ[types.Float64]){t.Fatal("different actual Ldexp result type")}
                }else{discarded++}
                calls++
            }
        }
    }
    if calls!=3||discarded!=1{t.Fatal("different actual Ldexp direct/generic/discard census",calls,discarded)}

    // Independently type-check the exact selected, pinned dependency
    // files. Use the generic inventory helper for source custody only.
    fs:=token.NewFileSet()
    pins:=typedIRMathPurePins()
    checked:=map[string]*types.Package{"unsafe":types.Unsafe}
    var mathFiles []*ast.File
    var info *types.Info
    for _,path:=range []string{"internal/cpu","math/bits","math"}{
        files,selection,err:=typedIRMathPureSelected(p.StockProfile,path,pins[path],fs)
        if err!=nil{t.Fatal(err)}
        sourceInfo:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
            if pkg:=checked[dep];pkg!=nil{return pkg,nil}
            return nil,fmt.Errorf("unexpected selected math dependency %s",dep)
        })}
        pkg,err:=conf.Check(path,fs,files,sourceInfo)
        if err!=nil{t.Fatal(err)}
        checked[path]=pkg
        if path=="math"{mathFiles,info=files,sourceInfo;t.Logf("selected math source custody: %s",selection.dir)}
    }
    pkg:=checked["math"]
    lookup:=func(name string)(*types.Func,*ast.FuncDecl){
        fn,ok:=pkg.Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=pkg||fn.Parent()!=pkg.Scope()||fn.Origin()!=fn{t.Fatal("missing actual selected math function",name)}
        for _,file:=range mathFiles{
            for _,d:=range file.Decls{
                if f,ok:=d.(*ast.FuncDecl);ok&&info.Defs[f.Name]==fn{return fn,f}
            }
        }
        t.Fatal("missing actual selected source declaration",name)
        return nil,nil
    }
    public,wrapper:=lookup("Ldexp")
    selected,body:=lookup("ldexp")
    if !types.Identical(public.Type(),exported.Type())||!types.Identical(public.Type(),selected.Type())||
        filepath.Base(fs.Position(wrapper.Pos()).Filename)!="ldexp.go"||filepath.Base(fs.Position(body.Pos()).Filename)!="ldexp.go"{
        t.Fatal("different checked public/private Ldexp signatures or selected source")
    }
    flag,ok:=pkg.Scope().Lookup("haveArchLdexp").(*types.Const)
    if !ok||flag.Val().ExactString()!="false"||filepath.Base(fs.Position(flag.Pos()).Filename)!="stubs.go"{t.Fatal("different selected Ldexp architecture flag")}
    if wrapper.Body==nil||len(wrapper.Body.List)!=2||body.Body==nil||len(body.Body.List)==0{t.Fatal("different selected Ldexp source shape")}
    branch,ok:=wrapper.Body.List[0].(*ast.IfStmt)
    if !ok||branch.Init!=nil||branch.Else!=nil||len(branch.Body.List)!=1{t.Fatal("different selected architecture guard")}
    cond,ok:=branch.Cond.(*ast.Ident)
    if !ok||info.Uses[cond]!=flag||info.Types[cond].Value==nil||info.Types[cond].Value.ExactString()!="false"{t.Fatal("different actual checked false architecture guard")}
    wrapperSig:=public.Type().(*types.Signature)
    returns:=func(stmt ast.Stmt,target *types.Func)bool{
        ret,ok:=stmt.(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return false}
        call,ok:=ret.Results[0].(*ast.CallExpr);if !ok||len(call.Args)!=2||call.Ellipsis.IsValid(){return false}
        fn,ok:=call.Fun.(*ast.Ident);if !ok||info.Uses[fn]!=target{return false}
        for j,arg:=range call.Args{
            id,ok:=arg.(*ast.Ident);if !ok||info.Uses[id]!=wrapperSig.Params().At(j){return false}
        }
        return true
    }
    // Only the unentered call object is checked; its body is not a
    // projected dependency or executable/provider authority.
    arch,ok:=pkg.Scope().Lookup("archLdexp").(*types.Func)
    if !ok||!types.Identical(arch.Type(),public.Type())||!returns(branch.Body.List[0],arch)||!returns(wrapper.Body.List[1],selected){
        t.Fatal("different checked selected Ldexp forwarding targets")
    }

    expected:=map[string]bool{"normalize":true,"IsInf":true,"IsNaN":true,"Float64bits":true,"Copysign":true,"Inf":true,"Float64frombits":true}
    sig:=selected.Type().(*types.Signature)
    exp:=sig.Params().At(1)
    var adds []ast.Expr
    thresholds:=map[string]int{}
    var multiplier ast.Expr
    var multiplierVar *types.Var
    ast.Inspect(body.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.Ident:
            obj:=info.Uses[x]
            if obj==nil||obj.Pkg()==nil{return true}
            if obj.Pkg()!=pkg{t.Fatal("unprojected external Ldexp source reference",obj)}
            if v,ok:=obj.(*types.Var);ok&&v.Parent()==pkg.Scope(){t.Fatal("Ldexp reaches package state",v)}
            if fn,ok:=obj.(*types.Func);ok{
                switch fn.Name(){
                case "normalize","IsInf","IsNaN","Float64bits","Copysign","Inf","Float64frombits":
                    if pkg.Scope().Lookup(fn.Name())!=fn{t.Fatal("different Ldexp function identity",fn)}
                    delete(expected,fn.Name())
                default:t.Fatal("unprojected Ldexp source callee",fn)
                }
            }
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            id,ok:=x.Lhs[0].(*ast.Ident);if !ok{return true}
            if info.Uses[id]==exp{
                rhsType:=info.TypeOf(x.Rhs[0])
                if x.Tok!=token.ADD_ASSIGN||(!types.Identical(rhsType,types.Typ[types.Int])&&!(info.Types[x.Rhs[0]].Value!=nil&&types.Identical(rhsType,types.Typ[types.UntypedInt]))){
                    t.Fatal("different actual signed exponent addition",x.Tok,info.TypeOf(x.Rhs[0]))
                }
                adds=append(adds,x.Rhs[0])
            }else if id.Name=="m"&&x.Tok==token.ASSIGN{
                obj,ok:=info.Uses[id].(*types.Var)
                if !ok||obj.Parent()==pkg.Scope()||!types.Identical(obj.Type(),types.Typ[types.Float64])||multiplier!=nil{
                    t.Fatal("different local subnormal scaling value")
                }
                multiplier=x.Rhs[0]
                multiplierVar=obj
            }
        case *ast.BinaryExpr:
            id,ok:=x.X.(*ast.Ident);if !ok||info.Uses[id]!=exp{return true}
            value:=info.Types[x.Y].Value
            if value!=nil&&(x.Op==token.LSS||x.Op==token.GTR){thresholds[x.Op.String()+value.ExactString()]++}
        }
        return true
    })
    if len(expected)!=0||len(adds)!=3||len(thresholds)!=3||thresholds["<-1075"]!=1||thresholds[">1023"]!=1||thresholds["<-1022"]!=1{
        t.Fatal("different Ldexp source closure/addition/threshold census",expected,len(adds),thresholds)
    }
    e,ok:=adds[0].(*ast.Ident)
    if !ok||e.Name!="e"||!types.Identical(info.TypeOf(e),types.Typ[types.Int]){t.Fatal("different first signed normalization adjustment")}
    subtract,ok:=adds[1].(*ast.BinaryExpr)
    if !ok||subtract.Op!=token.SUB{t.Fatal("different exponent field adjustment")}
    mask,ok:=subtract.X.(*ast.BinaryExpr)
    bias,okBias:=subtract.Y.(*ast.Ident)
    if !ok||mask.Op!=token.AND||!okBias||info.Uses[bias]!=pkg.Scope().Lookup("bias"){t.Fatal("different exponent field mask/bias")}
    maskID,ok:=mask.Y.(*ast.Ident)
    call,okCall:=mask.X.(*ast.CallExpr)
    if !ok||info.Uses[maskID]!=pkg.Scope().Lookup("mask")||!okCall||len(call.Args)!=1{t.Fatal("different checked exponent extraction")}
    conversion,ok:=call.Fun.(*ast.Ident)
    shift,okShift:=call.Args[0].(*ast.BinaryExpr)
    if !ok||info.Uses[conversion]!=types.Universe.Lookup("int")||!okShift||shift.Op!=token.SHR{t.Fatal("different checked signed exponent extraction")}
    shiftID,ok:=shift.Y.(*ast.Ident)
    if !ok||info.Uses[shiftID]!=pkg.Scope().Lookup("shift"){t.Fatal("different checked exponent shift")}
    for name,want:=range map[string]string{"shift":"52","mask":"2047","bias":"1023"}{
        c,ok:=pkg.Scope().Lookup(name).(*types.Const)
        if !ok||c.Val().ExactString()!=want{t.Fatal("different actual exponent constant",name)}
    }
    if value:=info.Types[adds[2]].Value;value==nil||value.ExactString()!="53"{t.Fatal("different subnormal exponent addition")}
    if multiplier==nil||info.Types[multiplier].Value==nil{t.Fatal("missing actual selected subnormal scale constant")}
    value,_:=constant.Float64Val(info.Types[multiplier].Value)
    if value!=1.0/(1<<53){t.Fatal("different selected subnormal scale value",value)}
    last,ok:=body.Body.List[len(body.Body.List)-1].(*ast.ReturnStmt)
    if !ok||len(last.Results)!=1{t.Fatal("different selected final Ldexp return")}
    product,ok:=last.Results[0].(*ast.BinaryExpr)
    if !ok||product.Op!=token.MUL||!types.Identical(info.TypeOf(product),types.Typ[types.Float64]){t.Fatal("different selected final floating multiplication")}
    m,ok:=product.X.(*ast.Ident)
    rounded,okCall:=product.Y.(*ast.CallExpr)
    if !ok||info.Uses[m]!=multiplierVar||!okCall||len(rounded.Args)!=1{t.Fatal("different exact final subnormal multiplication operands")}
    bits,ok:=rounded.Fun.(*ast.Ident)
    if !ok||info.Uses[bits]!=pkg.Scope().Lookup("Float64frombits"){t.Fatal("different checked final bit construction")}
    special,ok:=body.Body.List[0].(*ast.SwitchStmt)
    if !ok||special.Init!=nil||special.Tag!=nil||len(special.Body.List)!=2{t.Fatal("different selected special-value switch")}
    for _,stmt:=range special.Body.List{
        clause,ok:=stmt.(*ast.CaseClause)
        if !ok||len(clause.Body)!=1{t.Fatal("different special-value case")}
        ret,ok:=clause.Body[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1{t.Fatal("different special-value return")}
        id,ok:=ret.Results[0].(*ast.Ident)
        if !ok||info.Uses[id]!=sig.Params().At(0){t.Fatal("selected special-value return no longer preserves original input")}
    }

    normalize,decl:=lookup("normalize")
    nsig,ok:=normalize.Type().(*types.Signature)
    if !ok||nsig.Params().Len()!=1||nsig.Results().Len()!=2||!types.Identical(nsig.Params().At(0).Type(),types.Typ[types.Float64])||
        !types.Identical(nsig.Results().At(0).Type(),types.Typ[types.Float64])||!types.Identical(nsig.Results().At(1).Type(),types.Typ[types.Int])||
        decl.Body==nil||len(decl.Body.List)!=3||filepath.Base(fs.Position(decl.Pos()).Filename)!="bits.go"{t.Fatal("different selected normalization signature/body")}
    normalBranch,ok:=decl.Body.List[1].(*ast.IfStmt)
    if !ok||len(normalBranch.Body.List)!=1{t.Fatal("different selected normalization branch")}
    less,ok:=normalBranch.Cond.(*ast.BinaryExpr)
    if !ok||less.Op!=token.LSS{t.Fatal("different selected normal threshold")}
    abs,ok:=less.X.(*ast.CallExpr)
    if !ok||len(abs.Args)!=1{t.Fatal("different selected normalization input magnitude")}
    absName,ok:=abs.Fun.(*ast.Ident)
    arg,okArg:=abs.Args[0].(*ast.Ident)
    if !ok||info.Uses[absName]!=pkg.Scope().Lookup("Abs")||!okArg||info.Uses[arg]!=nsig.Params().At(0){t.Fatal("different actual selected normalization parameter")}
    threshold:=info.Types[less.Y].Value
    if threshold==nil{t.Fatal("missing checked smallest normal constant")}
    normalValue,_:=constant.Float64Val(threshold)
    if math.Float64bits(normalValue)!=0x0010000000000000{t.Fatal("different checked smallest normal bits")}
    ret,ok:=normalBranch.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=2{t.Fatal("different selected normalization return")}
    multiply,ok:=ret.Results[0].(*ast.BinaryExpr)
    if !ok||multiply.Op!=token.MUL||!types.Identical(info.TypeOf(multiply),types.Typ[types.Float64]){t.Fatal("different selected normalization multiply")}
    x,ok:=multiply.X.(*ast.Ident)
    if !ok||info.Uses[x]!=nsig.Params().At(0){t.Fatal("different selected normalization multiply input")}
    scale:=info.Types[multiply.Y].Value
    if scale==nil{t.Fatal("missing checked normalization scale")}
    scaleValue,exact:=constant.Float64Val(scale)
    if !exact||scaleValue!=float64(1<<52){t.Fatal("different checked normalization scale",scaleValue)}
    if v:=info.Types[ret.Results[1]].Value;v==nil||v.ExactString()!="-52"{t.Fatal("different normalization exponent correction")}
    unchanged,ok:=decl.Body.List[2].(*ast.ReturnStmt)
    if !ok||len(unchanged.Results)!=2{t.Fatal("different unchanged normalization return")}
    id,ok:=unchanged.Results[0].(*ast.Ident)
    zero:=info.Types[unchanged.Results[1]].Value
    if !ok||info.Uses[id]!=nsig.Params().At(0)||zero==nil||zero.ExactString()!="0"{t.Fatal("different selected unchanged normalization value")}
    t.Log("selected Ldexp source: false architecture branch; exact pure-source roots; signed 64-bit exponent additions, IEEE exponent constants and subnormal scaling checked")
}
