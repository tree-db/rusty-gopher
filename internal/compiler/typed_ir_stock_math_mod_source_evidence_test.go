package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "testing"
)

// Selected source characterization only. Mod's Frexp and Ldexp calls
// are transitive source dependencies, not newly admitted APIs. None of
// the three operations or their architecture stubs is executed here.
func TestTypedIRMathModSelectedSourceEvidence(t *testing.T){
    typedIRMathPureTestProfile(t)
    p,_,actual:=typedIRMathPureTestProgram(t,`package main
import "math"
type value float64
func residual[T ~float64](x,y T)float64{return math.Mod(float64(x),float64(y))}
func row(x,y float64){println(math.Mod(x,y));math.Mod(x,y);println(residual(value(x),value(y)))}
func main(){row(-13.75,2.25)}
`)
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    if !typedIRMathPureOrdinaryCommand(p,p.StockProfile)||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8{
        t.Fatal("different actual selected ordinary profile")
    }
    public,ok:=actual.Scope().Lookup("Mod").(*types.Func)
    if !ok||public.Pkg()!=actual||!irStdSignature(typedIRSignatureWithoutReceiver(public.Type()),false,
        []types.Type{types.Typ[types.Float64],types.Typ[types.Float64]},[]types.Type{types.Typ[types.Float64]}){
        t.Fatal("different actual checked Mod signature")
    }
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil{t.Fatal("missing actual ordinary source package")}
    rowFn,rowOK:=source.Type.Scope().Lookup("row").(*types.Func)
    residualFn,residualOK:=source.Type.Scope().Lookup("residual").(*types.Func)
    named,namedOK:=source.Type.Scope().Lookup("value").(*types.TypeName)
    if !rowOK||!residualOK||!namedOK||rowFn.Pkg()!=source.Type||residualFn.Pkg()!=source.Type||named.Pkg()!=source.Type{t.Fatal("different actual source declaration identities")}
    rowResult,rowDiscard,residualResult:=0,0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=public{continue}
        if i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||len(i.Inputs)!=2||len(i.Results)>1||i.Type==0||int(i.Type)>=len(p.Types){
            t.Fatal("different actual direct Mod call")
        }
        if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{t.Fatal(err)}
        declared,callable:=typedIRStockFunctionSignatures(public,p.Types[i.Type].Go)
        if declared==nil||callable==nil||!types.Identical(declared,callable){t.Fatal("different actual Mod callable signature")}
        values:=append(append([]IRValueID(nil),i.Inputs...),i.Results...)
        for _,id:=range values{
            if id==0||int(id)>=len(f.Values){t.Fatal("invalid actual Mod value")}
            ty:=f.Values[id].Type
            if ty==0||int(ty)>=len(p.Types)||!types.Identical(p.Types[ty].Go,types.Typ[types.Float64]){t.Fatal("different actual Mod float carrier")}
        }
        if f.Instance==0||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f{t.Fatal("missing actual bound Mod caller frame")}
        instance:=b.Graph.Instance(f.Instance)
        if instance==nil||instance.External||instance.Package!=source||b.functions[f.Instance]!=f.Symbol||
            f.Signature==0||int(f.Signature)>=len(p.Types)||instance.Signature==nil||p.Types[f.Signature].Go==nil||!types.Identical(instance.Signature,p.Types[f.Signature].Go){
            t.Fatal("different actual concrete Mod caller frame")
        }
        switch instance.Origin{
        case rowFn:
            if len(instance.Args)!=0{t.Fatal("ordinary row acquired unexpected concrete type arguments")}
            if len(i.Results)==0{rowDiscard++}else{rowResult++}
        case residualFn:
            if len(instance.Args)!=1||instance.Args[0]==nil||!types.Identical(instance.Args[0],named.Type())||len(i.Results)!=1{t.Fatal("different actual residual[value] Mod result site",instance.Args)}
            residualResult++
        default:t.Fatal("unexpected actual Mod caller instance",instance.Origin)
        }
    }}}
    if rowResult!=1||rowDiscard!=1||residualResult!=1{t.Fatal("different actual per-instance direct/generic/discard Mod census",rowResult,rowDiscard,residualResult)}

    // Existing pure Math source proof establishes the already-owned
    // leaf roots and normalize source. It is used only for physical
    // source/effect custody here, never to admit Mod or Frexp.
    prior,err:=authenticateTypedIRMathPureSource(p,actual)
    if err!=nil||prior==nil||prior.program!=p||prior.stock!=actual||prior.profile!=p.StockProfile{t.Fatal("different existing pure Math source custody",err)}
    fs:=token.NewFileSet()
    checked:=map[string]*types.Package{"unsafe":types.Unsafe}
    pins:=typedIRMathPurePins()
    var mathFiles []*ast.File
    var info *types.Info
    for _,path:=range []string{"internal/cpu","math/bits","math"}{
        files,_,err:=typedIRMathPureSelected(p.StockProfile,path,pins[path],fs)
        if err!=nil{t.Fatal(err)}
        sourceInfo:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
            if pkg:=checked[dep];pkg!=nil{return pkg,nil}
            return nil,fmt.Errorf("unexpected selected Math source dependency %s",dep)
        })}
        pkg,err:=conf.Check(path,fs,files,sourceInfo)
        if err!=nil{t.Fatal(err)}
        checked[path]=pkg
        if path=="math"{mathFiles,info=files,sourceInfo}
    }
    pkg:=checked["math"]
    lookup:=func(name string)(*types.Func,*ast.FuncDecl){
        fn,ok:=pkg.Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=pkg||fn.Parent()!=pkg.Scope()||fn.Origin()!=fn{t.Fatal("missing checked selected source function",name)}
        for _,file:=range mathFiles{for _,d:=range file.Decls{
            if f,ok:=d.(*ast.FuncDecl);ok&&info.Defs[f.Name]==fn{return fn,f}
        }}
        t.Fatal("missing selected source declaration",name);return nil,nil
    }
    use:=func(e ast.Expr,obj types.Object)bool{id,ok:=e.(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
    constant:=func(e ast.Expr,want string)bool{v:=info.Types[e].Value;return v!=nil&&v.ExactString()==want}
    called:=func(e ast.Expr,target types.Object,n int)(*ast.CallExpr,bool){
        c,ok:=e.(*ast.CallExpr)
        return c,ok&&use(c.Fun,target)&&len(c.Args)==n&&!c.Ellipsis.IsValid()
    }

    // All three selected wrappers have a checked constant-false
    // architecture branch. Check the unentered target object's
    // signature, not its body or any executable authority.
    bodies:=map[string]*ast.FuncDecl{}
    roots:=map[string]*types.Func{}
    for _,op:=range []struct{public,entered,arch,flag,file string;params,results []types.Type}{
        {"Mod","mod","archMod","haveArchMod","mod.go",[]types.Type{types.Typ[types.Float64],types.Typ[types.Float64]},[]types.Type{types.Typ[types.Float64]}},
        {"Frexp","frexp","archFrexp","haveArchFrexp","frexp.go",[]types.Type{types.Typ[types.Float64]},[]types.Type{types.Typ[types.Float64],types.Typ[types.Int]}},
        {"Ldexp","ldexp","archLdexp","haveArchLdexp","ldexp.go",[]types.Type{types.Typ[types.Float64],types.Typ[types.Int]},[]types.Type{types.Typ[types.Float64]}},
    }{
        wrapper,d:=lookup(op.public)
        entered,body:=lookup(op.entered)
        arch,ok:=pkg.Scope().Lookup(op.arch).(*types.Func)
        flag,flagOK:=pkg.Scope().Lookup(op.flag).(*types.Const)
        exported,exportOK:=actual.Scope().Lookup(op.public).(*types.Func)
        if !ok||!flagOK||!exportOK||arch.Pkg()!=pkg||exported.Pkg()!=actual||flag.Pkg()!=pkg||flag.Val().ExactString()!="false"||
            filepath.Base(fs.Position(flag.Pos()).Filename)!="stubs.go"||filepath.Base(fs.Position(d.Pos()).Filename)!=op.file||
            filepath.Base(fs.Position(body.Pos()).Filename)!=op.file||!types.Identical(wrapper.Type(),entered.Type())||
            !types.Identical(wrapper.Type(),arch.Type())||!types.Identical(wrapper.Type(),exported.Type())||
            !irStdSignature(wrapper.Type().(*types.Signature),false,op.params,op.results)||d.Body==nil||len(d.Body.List)!=2||body.Body==nil{
            t.Fatal("different selected wrapper/dependency source or signature",op.public)
        }
        branch,ok:=d.Body.List[0].(*ast.IfStmt)
        if !ok||branch.Init!=nil||branch.Else!=nil||len(branch.Body.List)!=1||!use(branch.Cond,flag)||!constant(branch.Cond,"false"){
            t.Fatal("different checked false architecture branch",op.public)
        }
        sig:=wrapper.Type().(*types.Signature)
        forward:=func(stmt ast.Stmt,target *types.Func)bool{
            r,ok:=stmt.(*ast.ReturnStmt)
            if !ok||len(r.Results)!=1{return false}
            c,ok:=called(r.Results[0],target,sig.Params().Len())
            if !ok{return false}
            for i,arg:=range c.Args{if !use(arg,sig.Params().At(i)){return false}}
            return true
        }
        if !forward(branch.Body.List[0],arch)||!forward(d.Body.List[1],entered){t.Fatal("different checked forwarding targets",op.public)}
        roots[op.entered]=entered;bodies[op.entered]=body
    }
    normalize,nbody:=lookup("normalize")
    roots["normalize"]=normalize;bodies["normalize"]=nbody

    // Closed source callee census for the entered bodies. Existing
    // pure leaf operations are already checked above; any new edge or
    // package state is an explicit source-only refusal.
    dependencies:=map[string]map[string]int{
        "mod":{"IsInf":1,"IsNaN":2,"NaN":1,"Abs":1,"Frexp":2,"Ldexp":1},
        "frexp":{"IsInf":1,"IsNaN":1,"normalize":1,"Float64bits":1,"Float64frombits":1},
        "ldexp":{"IsInf":1,"IsNaN":1,"normalize":1,"Float64bits":1,"Copysign":1,"Inf":2,"Float64frombits":1},
        "normalize":{"Abs":1},
    }
    for name,want:=range dependencies{
        d:=bodies[name]
        if d==nil||info.Defs[d.Name]!=roots[name]{t.Fatal("different checked entered source root",name)}
        ast.Inspect(d.Body,func(n ast.Node)bool{
            id,ok:=n.(*ast.Ident);if !ok{return true}
            obj:=info.Uses[id];if obj==nil||obj.Pkg()==nil{return true}
            if obj.Pkg()!=pkg{t.Fatal("unowned external source dependency",name,obj)}
            if v,ok:=obj.(*types.Var);ok&&v.Parent()==pkg.Scope(){t.Fatal("unowned package state",name,v)}
            if callee,ok:=obj.(*types.Func);ok{
                if pkg.Scope().Lookup(callee.Name())!=callee||want[callee.Name()]<=0{t.Fatal("unowned selected source callee",name,callee)}
                if callee.Name()!="Frexp"&&callee.Name()!="Ldexp"&&callee.Name()!="normalize"&&!typedIRMathPureRootNames()[callee.Name()]{
                    t.Fatal("missing independent existing pure leaf source owner",callee)
                }
                want[callee.Name()]--
            }
            return true
        })
        for callee,n:=range want{if n!=0{t.Fatal("different actual root callee census",name,callee,n)}}
    }

    // Verify the selected Mod source value/control geometry that a
    // future scalar remainder mapping must preserve.
    d,fn:=bodies["mod"],roots["mod"]
    sig:=fn.Type().(*types.Signature)
    x,y:=sig.Params().At(0),sig.Params().At(1)
    list:=d.Body.List
    if len(list)!=8{t.Fatal("different selected Mod body geometry")}
    branch,ok:=list[0].(*ast.IfStmt)
    if !ok||branch.Init!=nil||branch.Else!=nil||len(branch.Body.List)!=1{t.Fatal("different selected Mod special case")}
    var terms []ast.Expr
    var flatten func(ast.Expr)
    flatten=func(e ast.Expr){
        if q,ok:=e.(*ast.BinaryExpr);ok&&q.Op==token.LOR{flatten(q.X);flatten(q.Y);return}
        terms=append(terms,e)
    }
    flatten(branch.Cond)
    if len(terms)!=4{t.Fatal("different special case condition census")}
    eq,ok:=terms[0].(*ast.BinaryExpr)
    if !ok||eq.Op!=token.EQL||!use(eq.X,y)||!constant(eq.Y,"0"){t.Fatal("different selected zero-divisor condition")}
    inf,ok:=called(terms[1],pkg.Scope().Lookup("IsInf"),2)
    if !ok||!use(inf.Args[0],x)||!constant(inf.Args[1],"0"){t.Fatal("different selected infinite-dividend condition")}
    nx,ok:=called(terms[2],pkg.Scope().Lookup("IsNaN"),1)
    ny,okY:=called(terms[3],pkg.Scope().Lookup("IsNaN"),1)
    if !ok||!okY||!use(nx.Args[0],x)||!use(ny.Args[0],y){t.Fatal("different selected NaN conditions")}
    ret,ok:=branch.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("different selected special return")}
    if _,ok:=called(ret.Results[0],pkg.Scope().Lookup("NaN"),0);!ok{t.Fatal("different selected canonical NaN return")}
    assign:=func(stmt ast.Stmt,op token.Token,lhs,rhs int)*ast.AssignStmt{
        a,ok:=stmt.(*ast.AssignStmt)
        if !ok||a.Tok!=op||len(a.Lhs)!=lhs||len(a.Rhs)!=rhs{t.Fatal("different checked selected Mod assignment")}
        return a
    }
    local:=func(e ast.Expr,kind types.BasicKind)*types.Var{
        id,ok:=e.(*ast.Ident);if !ok{t.Fatal("different selected local declaration")}
        v,ok:=info.Defs[id].(*types.Var)
        if !ok||v.Pkg()!=pkg||v.Parent()==pkg.Scope()||!types.Identical(v.Type(),types.Typ[kind]){t.Fatal("different actual selected local",id.Name)}
        return v
    }
    abs:=assign(list[1],token.ASSIGN,1,1)
    absCall,ok:=called(abs.Rhs[0],pkg.Scope().Lookup("Abs"),1)
    if !ok||!use(abs.Lhs[0],y)||!use(absCall.Args[0],y){t.Fatal("different selected divisor magnitude")}
    dy:=assign(list[2],token.DEFINE,2,1)
    dc,ok:=called(dy.Rhs[0],pkg.Scope().Lookup("Frexp"),1)
    if !ok||!use(dc.Args[0],y){t.Fatal("different selected divisor decomposition")}
    yfr,yexp:=local(dy.Lhs[0],types.Float64),local(dy.Lhs[1],types.Int)
    init:=assign(list[3],token.DEFINE,1,1)
    if !use(init.Rhs[0],x){t.Fatal("different selected initial remainder")}
    r:=local(init.Lhs[0],types.Float64)
    sign:=func(stmt ast.Stmt,source *types.Var){
        q,ok:=stmt.(*ast.IfStmt)
        if !ok||q.Init!=nil||q.Else!=nil||len(q.Body.List)!=1{t.Fatal("different selected sign guard")}
        cond,ok:=q.Cond.(*ast.BinaryExpr)
        if !ok||cond.Op!=token.LSS||!use(cond.X,x)||!constant(cond.Y,"0"){t.Fatal("different selected signed comparison")}
        a:=assign(q.Body.List[0],token.ASSIGN,1,1)
        neg,ok:=a.Rhs[0].(*ast.UnaryExpr)
        if !ok||neg.Op!=token.SUB||!use(a.Lhs[0],r)||!use(neg.X,source){t.Fatal("different selected remainder sign")}
    }
    sign(list[4],x)
    loop,ok:=list[5].(*ast.ForStmt)
    if !ok||loop.Init!=nil||loop.Post!=nil||len(loop.Body.List)!=3{t.Fatal("different selected remainder loop")}
    cond,ok:=loop.Cond.(*ast.BinaryExpr)
    if !ok||cond.Op!=token.GEQ||!use(cond.X,r)||!use(cond.Y,y){t.Fatal("different selected loop comparison")}
    dr:=assign(loop.Body.List[0],token.DEFINE,2,1)
    rc,ok:=called(dr.Rhs[0],pkg.Scope().Lookup("Frexp"),1)
    if !ok||!use(rc.Args[0],r){t.Fatal("different selected remainder decomposition")}
    rfr,rexp:=local(dr.Lhs[0],types.Float64),local(dr.Lhs[1],types.Int)
    adjust,ok:=loop.Body.List[1].(*ast.IfStmt)
    if !ok||adjust.Init!=nil||adjust.Else!=nil||len(adjust.Body.List)!=1{t.Fatal("different selected remainder exponent branch")}
    less,ok:=adjust.Cond.(*ast.BinaryExpr)
    if !ok||less.Op!=token.LSS||!use(less.X,rfr)||!use(less.Y,yfr){t.Fatal("different selected fraction comparison")}
    dec:=assign(adjust.Body.List[0],token.ASSIGN,1,1)
    minus,ok:=dec.Rhs[0].(*ast.BinaryExpr)
    if !ok||minus.Op!=token.SUB||!use(dec.Lhs[0],rexp)||!use(minus.X,rexp)||!constant(minus.Y,"1"){t.Fatal("different selected exponent adjustment")}
    step:=assign(loop.Body.List[2],token.ASSIGN,1,1)
    subtract,ok:=step.Rhs[0].(*ast.BinaryExpr)
    if !ok||subtract.Op!=token.SUB||!use(step.Lhs[0],r)||!use(subtract.X,r){t.Fatal("different selected remainder update")}
    lc,ok:=called(subtract.Y,pkg.Scope().Lookup("Ldexp"),2)
    if !ok||!use(lc.Args[0],y){t.Fatal("different selected aligned divisor")}
    difference,ok:=lc.Args[1].(*ast.BinaryExpr)
    if !ok||difference.Op!=token.SUB||!use(difference.X,rexp)||!use(difference.Y,yexp)||!types.Identical(info.TypeOf(difference),types.Typ[types.Int]){
        t.Fatal("different selected signed exponent difference")
    }
    sign(list[6],r)
    final,ok:=list[7].(*ast.ReturnStmt)
    if !ok||len(final.Results)!=1||!use(final.Results[0],r){t.Fatal("different selected final remainder")}
    t.Log("actual Mod selected false wrapper and checked Frexp/Ldexp/normalize dependency custody; exact special-case and finite remainder source geometry")
}
