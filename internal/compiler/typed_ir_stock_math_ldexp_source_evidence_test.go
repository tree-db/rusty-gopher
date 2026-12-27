package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "math"
    "path/filepath"
    "strings"
    "testing"
)

// Prove the selected bit-word data flow by actual checker identity,
// not just the presence of a final conversion or a similarly named x.
// This is a source-test predicate, not a provider or native proof.
func typedIRLdexpCheckedBitWord(pkg *types.Package,info *types.Info,fn *types.Func,decl *ast.FuncDecl)(*types.Var,*types.Var,bool){
    bad:=func()(*types.Var,*types.Var,bool){return nil,nil,false}
    if pkg==nil||info==nil||fn==nil||decl==nil||decl.Body==nil||info.Defs[decl.Name]!=fn||fn.Pkg()!=pkg{return bad()}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Params().Len()!=2||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Float64])||
        !types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int]){return bad()}
    fraction,exponent:=sig.Params().At(0),sig.Params().At(1)
    uses:=func(expr ast.Expr,obj types.Object)bool{id,ok:=expr.(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
    callee:=func(expr ast.Expr,obj types.Object,arity int)(*ast.CallExpr,bool){
        call,ok:=expr.(*ast.CallExpr)
        return call,ok&&uses(call.Fun,obj)&&len(call.Args)==arity&&!call.Ellipsis.IsValid()
    }
    var normalExp,word *types.Var
    var wordDef *ast.AssignStmt
    normalIndex,wordIndex:=-1,-1
    for index,stmt:=range decl.Body.List{
        a,ok:=stmt.(*ast.AssignStmt)
        if !ok||a.Tok!=token.DEFINE||len(a.Rhs)!=1{continue}
        if call,ok:=callee(a.Rhs[0],pkg.Scope().Lookup("normalize"),1);ok{
            if normalExp!=nil||word!=nil||len(a.Lhs)!=2||!uses(a.Lhs[0],fraction)||!uses(call.Args[0],fraction){return bad()}
            id,ok:=a.Lhs[1].(*ast.Ident);if !ok{return bad()}
            normalExp,ok=info.Defs[id].(*types.Var)
            if !ok||normalExp.Pkg()!=pkg||normalExp.Parent()==pkg.Scope()||!types.Identical(normalExp.Type(),types.Typ[types.Int]){return bad()}
            normalIndex=index
        }
        if call,ok:=callee(a.Rhs[0],pkg.Scope().Lookup("Float64bits"),1);ok{
            if word!=nil||normalExp==nil||len(a.Lhs)!=1||!uses(call.Args[0],fraction){return bad()}
            id,ok:=a.Lhs[0].(*ast.Ident);if !ok{return bad()}
            word,ok=info.Defs[id].(*types.Var)
            if !ok||word.Pkg()!=pkg||word.Parent()==pkg.Scope()||!types.Identical(word.Type(),types.Typ[types.Uint64]){return bad()}
            wordDef=a
            wordIndex=index
        }
    }
    if normalExp==nil||word==nil||wordDef==nil||normalIndex<0||wordIndex!=normalIndex+2||len(decl.Body.List)<3{return bad()}
    list:=decl.Body.List
    // The normalized fraction reaches Float64bits directly: the only
    // intervening statement is the checked signed exponent adjustment.
    adjust,ok:=list[normalIndex+1].(*ast.AssignStmt)
    if !ok||adjust.Tok!=token.ADD_ASSIGN||len(adjust.Lhs)!=1||len(adjust.Rhs)!=1||!uses(adjust.Lhs[0],exponent)||!uses(adjust.Rhs[0],normalExp){return bad()}
    assignment:=func(stmt ast.Stmt,op token.Token)(*ast.AssignStmt,bool){
        a,ok:=stmt.(*ast.AssignStmt)
        return a,ok&&a.Tok==op&&len(a.Lhs)==1&&len(a.Rhs)==1&&uses(a.Lhs[0],word)
    }
    clear,ok:=assignment(list[len(list)-3],token.AND_NOT_ASSIGN)
    if !ok{return bad()}
    set,ok:=assignment(list[len(list)-2],token.OR_ASSIGN)
    if !ok||wordDef.Pos()>=clear.Pos(){return bad()}
    cleared,ok:=clear.Rhs[0].(*ast.BinaryExpr)
    if !ok||cleared.Op!=token.SHL||!uses(cleared.X,pkg.Scope().Lookup("mask"))||!uses(cleared.Y,pkg.Scope().Lookup("shift")){return bad()}
    inserted,ok:=set.Rhs[0].(*ast.BinaryExpr)
    if !ok||inserted.Op!=token.SHL||!uses(inserted.Y,pkg.Scope().Lookup("shift")){return bad()}
    conv,ok:=callee(inserted.X,types.Universe.Lookup("uint64"),1)
    if !ok{return bad()}
    biased,ok:=conv.Args[0].(*ast.BinaryExpr)
    if !ok||biased.Op!=token.ADD||!uses(biased.X,exponent)||!uses(biased.Y,pkg.Scope().Lookup("bias")){return bad()}
    ret,ok:=list[len(list)-1].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return bad()}
    mul,ok:=ret.Results[0].(*ast.BinaryExpr)
    if !ok||mul.Op!=token.MUL{return bad()}
    final,ok:=callee(mul.Y,pkg.Scope().Lookup("Float64frombits"),1)
    if !ok||!uses(final.Args[0],word){return bad()}
    // No other assignment, increment or address-taking of this word
    // can replace the checked clear/insert path.
    good:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !good{return false}
        switch x:=n.(type){
        case *ast.AssignStmt:
            for _,lhs:=range x.Lhs{
                id,ok:=lhs.(*ast.Ident)
                if ok&&(info.Uses[id]==word||info.Defs[id]==word)&&x!=wordDef&&x!=clear&&x!=set{good=false}
            }
        case *ast.IncDecStmt:
            if uses(x.X,word){good=false}
        case *ast.UnaryExpr:
            if x.Op==token.AND&&uses(x.X,word){good=false}
        }
        return good
    })
    if !good{return bad()}
    return normalExp,word,true
}

// The selected source's complete branch conditions and guarded returns
// are part of the source test, not inferred from a callee/comparison
// census. The actual local multiplier must reach the final product.
func typedIRLdexpCheckedBranches(pkg *types.Package,info *types.Info,fn *types.Func,decl *ast.FuncDecl)(*types.Var,bool){
    bad:=func()(*types.Var,bool){return nil,false}
    if pkg==nil||info==nil||fn==nil||decl==nil||decl.Body==nil||info.Defs[decl.Name]!=fn||fn.Pkg()!=pkg||len(decl.Body.List)!=12{return bad()}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Params().Len()!=2||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Float64])||!types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int]){return bad()}
    frac,exp:=sig.Params().At(0),sig.Params().At(1)
    list:=decl.Body.List
    uses:=func(e ast.Expr,obj types.Object)bool{id,ok:=e.(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
    literal:=func(e ast.Expr,want string)bool{v:=info.Types[e].Value;return v!=nil&&v.ExactString()==want}
    comparison:=func(e ast.Expr,op token.Token,obj types.Object,want string)bool{
        b,ok:=e.(*ast.BinaryExpr)
        return ok&&b.Op==op&&uses(b.X,obj)&&literal(b.Y,want)
    }
    call:=func(e ast.Expr,name string,n int)(*ast.CallExpr,bool){
        c,ok:=e.(*ast.CallExpr)
        return c,ok&&uses(c.Fun,pkg.Scope().Lookup(name))&&len(c.Args)==n&&!c.Ellipsis.IsValid()
    }
    returned:=func(stmt ast.Stmt)(ast.Expr,bool){
        r,ok:=stmt.(*ast.ReturnStmt)
        if !ok||len(r.Results)!=1{return nil,false}
        return r.Results[0],true
    }
    guard:=func(stmt ast.Stmt,op token.Token,obj types.Object,want string,n int)(*ast.IfStmt,bool){
        q,ok:=stmt.(*ast.IfStmt)
        return q,ok&&q.Init==nil&&q.Else==nil&&len(q.Body.List)==n&&comparison(q.Cond,op,obj,want)
    }

    special,ok:=list[0].(*ast.SwitchStmt)
    if !ok||special.Init!=nil||special.Tag!=nil||len(special.Body.List)!=2{return bad()}
    zero,ok:=special.Body.List[0].(*ast.CaseClause)
    nonfinite,okOther:=special.Body.List[1].(*ast.CaseClause)
    if !ok||!okOther||len(zero.List)!=1||len(nonfinite.List)!=1||len(zero.Body)!=1||len(nonfinite.Body)!=1||
        !comparison(zero.List[0],token.EQL,frac,"0"){return bad()}
    either,ok:=nonfinite.List[0].(*ast.BinaryExpr)
    if !ok||either.Op!=token.LOR{return bad()}
    inf,ok:=call(either.X,"IsInf",2)
    nan,okNan:=call(either.Y,"IsNaN",1)
    if !ok||!okNan||!uses(inf.Args[0],frac)||!literal(inf.Args[1],"0")||!uses(nan.Args[0],frac){return bad()}
    for _,clause:=range []*ast.CaseClause{zero,nonfinite}{
        value,ok:=returned(clause.Body[0])
        if !ok||!uses(value,frac){return bad()}
    }

    under,ok:=guard(list[5],token.LSS,exp,"-1075",1)
    if !ok{return bad()}
    value,ok:=returned(under.Body.List[0])
    if !ok{return bad()}
    signedZero,ok:=call(value,"Copysign",2)
    if !ok||!literal(signedZero.Args[0],"0")||!uses(signedZero.Args[1],frac){return bad()}
    over,ok:=guard(list[6],token.GTR,exp,"1023",2)
    if !ok{return bad()}
    negative,ok:=guard(over.Body.List[0],token.LSS,frac,"0",1)
    if !ok{return bad()}
    infinity:=func(stmt ast.Stmt,sign string)bool{
        value,ok:=returned(stmt);if !ok{return false}
        c,ok:=call(value,"Inf",1)
        return ok&&literal(c.Args[0],sign)
    }
    if !infinity(negative.Body.List[0],"-1")||!infinity(over.Body.List[1],"1"){return bad()}

    declaration,ok:=list[7].(*ast.DeclStmt)
    if !ok{return bad()}
    g,ok:=declaration.Decl.(*ast.GenDecl)
    if !ok||g.Tok!=token.VAR||len(g.Specs)!=1{return bad()}
    v,ok:=g.Specs[0].(*ast.ValueSpec)
    if !ok||len(v.Names)!=1||len(v.Values)!=1||!literal(v.Values[0],"1"){return bad()}
    multiplier,ok:=info.Defs[v.Names[0]].(*types.Var)
    if !ok||multiplier.Pkg()!=pkg||multiplier.Parent()==pkg.Scope()||!types.Identical(multiplier.Type(),types.Typ[types.Float64]){return bad()}
    sub,ok:=guard(list[8],token.LSS,exp,"-1022",2)
    if !ok{return bad()}
    adjust,ok:=sub.Body.List[0].(*ast.AssignStmt)
    if !ok||adjust.Tok!=token.ADD_ASSIGN||len(adjust.Lhs)!=1||len(adjust.Rhs)!=1||!uses(adjust.Lhs[0],exp)||!literal(adjust.Rhs[0],"53"){return bad()}
    scale,ok:=sub.Body.List[1].(*ast.AssignStmt)
    if !ok||scale.Tok!=token.ASSIGN||len(scale.Lhs)!=1||len(scale.Rhs)!=1||!uses(scale.Lhs[0],multiplier){return bad()}
    ratio,ok:=ast.Unparen(scale.Rhs[0]).(*ast.BinaryExpr)
    if !ok||ratio.Op!=token.QUO||!literal(ratio.X,"1"){return bad()}
    denominator,ok:=ast.Unparen(ratio.Y).(*ast.BinaryExpr)
    if !ok||denominator.Op!=token.SHL||!literal(denominator.X,"1")||!literal(denominator.Y,"53"){return bad()}
    scaleValue:=info.Types[scale.Rhs[0]].Value
    if scaleValue==nil{return bad()}
    rounded,exact:=constant.Float64Val(scaleValue)
    if !exact||rounded!=1.0/(1<<53){return bad()}
    final,ok:=returned(list[11])
    if !ok{return bad()}
    product,ok:=final.(*ast.BinaryExpr)
    if !ok||product.Op!=token.MUL||!uses(product.X,multiplier){return bad()}

    good:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !good{return false}
        switch a:=n.(type){
        case *ast.AssignStmt:
            for _,lhs:=range a.Lhs{if uses(lhs,multiplier)&&a!=scale{good=false}}
        case *ast.IncDecStmt:
            if uses(a.X,multiplier){good=false}
        case *ast.UnaryExpr:
            if a.Op==token.AND&&uses(a.X,multiplier){good=false}
        }
        return good
    })
    if !good{return bad()}
    return multiplier,true
}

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

    normalExp,bitWord,ok:=typedIRLdexpCheckedBitWord(pkg,info,selected,body)
    if !ok{t.Fatal("different selected Ldexp normalized bit-word data flow")}
    checkedMultiplier,ok:=typedIRLdexpCheckedBranches(pkg,info,selected,body)
    if !ok{t.Fatal("different selected Ldexp special/overflow/underflow/subnormal branches")}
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
    if !ok||info.Uses[e]!=normalExp||!types.Identical(info.TypeOf(e),types.Typ[types.Int]){t.Fatal("different first signed normalization adjustment")}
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
    wordID,wordOK:=shift.X.(*ast.Ident)
    if !ok||info.Uses[shiftID]!=pkg.Scope().Lookup("shift")||!wordOK||info.Uses[wordID]!=bitWord{t.Fatal("different checked exponent shift/bit word")}
    for name,want:=range map[string]string{"shift":"52","mask":"2047","bias":"1023"}{
        c,ok:=pkg.Scope().Lookup(name).(*types.Const)
        if !ok||c.Val().ExactString()!=want{t.Fatal("different actual exponent constant",name)}
    }
    if value:=info.Types[adds[2]].Value;value==nil||value.ExactString()!="53"{t.Fatal("different subnormal exponent addition")}
    if multiplier==nil||multiplierVar!=checkedMultiplier||info.Types[multiplier].Value==nil{t.Fatal("missing actual selected subnormal scale constant")}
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
    finalWord,wordOK:=rounded.Args[0].(*ast.Ident)
    if !ok||info.Uses[bits]!=pkg.Scope().Lookup("Float64frombits")||!wordOK||info.Uses[finalWord]!=bitWord{t.Fatal("different checked final bit construction")}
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

func TestTypedIRMathLdexpBitWordSourceBoundaries(t *testing.T){
    // Synthetic checked source for the structural predicate only.
    // No math implementation is assembled, emitted or executed.
    const source=`package evidence
const mask=2047
const shift=52
const bias=1023
func normalize(f float64)(float64,int){return f,0}
func Float64bits(f float64)uint64{return 0}
func Float64frombits(b uint64)float64{return 0}
func IsInf(x float64,sign int)bool{return false}
func IsNaN(x float64)bool{return false}
func Copysign(x,y float64)float64{return x}
func Inf(sign int)float64{return 0}
func ldexp(frac float64,exp int)float64{
    switch {
    case frac == 0: return frac
    case IsInf(frac,0) || IsNaN(frac): return frac
    }
    frac,e:=normalize(frac)
    exp+=e
    x:=Float64bits(frac)
    exp+=int(x>>shift)&mask-bias
    if exp < -1075 {return Copysign(0,frac)}
    if exp > 1023 {if frac < 0 {return Inf(-1)};return Inf(1)}
    var m float64=1
    if exp < -1022 {exp+=53; m=1.0/(1<<53)}
    x &^= mask << shift
    x |= uint64(exp+bias) << shift
    return m*Float64frombits(x)
}
`
    for _,tc:=range []struct{name,from,to string;want bool}{
        {"connected_word","","",true},
        {"constant_return","Float64frombits(x)","Float64frombits(0)",false},
        {"counterfeit_word","x &^= mask << shift","other:=x; x &^= mask << shift",false},
        {"different_exponent","uint64(exp+bias)","uint64(e+bias)",false},
        {"different_clear","x &^= mask << shift","x &^= mask",false},
        {"intervening_write","return m*Float64frombits(x)","x=0; return m*Float64frombits(x)",false},
        {"different_normalized_input","Float64bits(frac)","Float64bits(0)",false},
        {"normalized_overwrite","x:=Float64bits(frac)","frac=0; x:=Float64bits(frac)",false},
        {"disabled_subnormal","exp < -1022","exp < -1022 && false",false},
        {"different_subnormal_multiplier","m=1.0/(1<<53)","m=1",false},
        {"broadened_zero","case frac == 0","case true || frac == 0",false},
        {"broadened_nonfinite","case IsInf(frac,0) || IsNaN(frac)","case true || IsInf(frac,0) || IsNaN(frac)",false},
        {"wrong_underflow_zero","Copysign(0,frac)","Copysign(1,frac)",false},
        {"wrong_negative_infinity","return Inf(-1)","return Inf(1)",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            code:=source
            if tc.from!=""{
                if strings.Count(code,tc.from)!=1{t.Fatal("different source mutation target")}
                code=strings.Replace(code,tc.from,tc.to,1)
            }
            if tc.name=="counterfeit_word"{code=strings.Replace(code,"Float64frombits(x)","Float64frombits(other)",1)}
            fs:=token.NewFileSet()
            file,err:=parser.ParseFile(fs,"source.go",code,parser.SkipObjectResolution)
            if err!=nil{t.Fatal(err)}
            info:=typedIRMathPureInfo()
            conf:=types.Config{}
            pkg,err:=conf.Check("example.invalid/ldexp-word-evidence",fs,[]*ast.File{file},info)
            if err!=nil{t.Fatal(err)}
            fn,ok:=pkg.Scope().Lookup("ldexp").(*types.Func)
            if !ok{t.Fatal("missing synthetic checked function")}
            var decl *ast.FuncDecl
            for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok&&info.Defs[f.Name]==fn{decl=f}}
            _,_,wordOK:=typedIRLdexpCheckedBitWord(pkg,info,fn,decl)
            _,branchesOK:=typedIRLdexpCheckedBranches(pkg,info,fn,decl)
            got:=wordOK&&branchesOK
            if got!=tc.want{t.Fatal("different checked bit-word source proof",got,tc.want)}
        })
    }
}
