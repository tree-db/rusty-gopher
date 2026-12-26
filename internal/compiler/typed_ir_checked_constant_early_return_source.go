package compiler

// Source-only proof of a constant-true early return from an actual checked
// no-result function. The remaining lexical statements are unreachable
// because the first statement has no initializer, its condition is a
// checked pure compile-time constant, and its only true action is return.
// This token is not graph traversal, IR omission, provider or execution
// authority. Any later graph/IR use must independently rejoin this source
// and the complete actual function instance, and account for the omitted
// tail as unreachable rather than treating its effects as implemented.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRCheckedConstantEarlyReturnUse struct {
    node ast.Expr
    object *types.Const
}

type typedIRCheckedConstantEarlyReturnSource struct {
    Status string
    ConditionTrue bool
    TailStatements int
    TailNodes int
    ConstantUses int
    SourceAuthority bool
    info *types.Info
    declaration *ast.FuncDecl
    origin *types.Func
    guard *ast.IfStmt
    returned *ast.ReturnStmt
    tail []ast.Stmt
    uses []typedIRCheckedConstantEarlyReturnUse
}

// Admit only checker-recorded compile-time basic constants. A constant
// CallExpr (e.g. len, unsafe.Sizeof or a conversion) is intentionally not
// included: this proof never needs to infer argument nonexecution or a
// foreign operation. Named constant types are likewise a bounded refusal.
func typedIRCheckedConstantEarlyReturnBasic(info *types.Info,e ast.Expr)(types.TypeAndValue,bool) {
    if info==nil||e==nil{return types.TypeAndValue{},false}
    tv,ok:=info.Types[e]
    if !ok||tv.Type==nil||tv.Value==nil||tv.Value.Kind()==constant.Unknown{return tv,false}
    b,ok:=types.Unalias(tv.Type).(*types.Basic)
    if !ok||b==nil{return tv,false}
    return tv,b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)!=0
}

func typedIRCheckedConstantEarlyReturnObject(tv types.TypeAndValue,obj types.Object) (*types.Const,bool) {
    c,ok:=obj.(*types.Const)
    if !ok||c==nil||c.Val()==nil||tv.Value==nil||c.Val().Kind()!=tv.Value.Kind()||
        c.Val().Kind()==constant.Unknown{return nil,false}
    if !constant.Compare(c.Val(),token.EQL,tv.Value){return nil,false}
    return c,true
}

type typedIRCheckedConstantEarlyReturnExpression struct{
    info *types.Info
    seen map[ast.Expr]bool
    uses []typedIRCheckedConstantEarlyReturnUse
}

// This inspection is deliberately narrower than the language's entire
// constant-expression grammar. Each actual subexpression must already
// have a checked constant value, with no call, dereference, address,
// receive, composite allocation, runtime variable or method selection.
func(c *typedIRCheckedConstantEarlyReturnExpression)check(e ast.Expr,depth int)bool{
    if c==nil||c.info==nil||e==nil||depth>64||len(c.seen)>=4096||c.seen[e]{return false}
    tv,ok:=typedIRCheckedConstantEarlyReturnBasic(c.info,e)
    if !ok{return false}
    c.seen[e]=true
    switch x:=e.(type){
    case *ast.BasicLit:
        switch x.Kind{case token.INT,token.FLOAT,token.IMAG,token.CHAR,token.STRING:return true}
        return false
    case *ast.Ident:
        obj,ok:=typedIRCheckedConstantEarlyReturnObject(tv,c.info.Uses[x])
        if !ok{return false}
        c.uses=append(c.uses,typedIRCheckedConstantEarlyReturnUse{x,obj})
        return true
    case *ast.SelectorExpr:
        packageName,ok:=x.X.(*ast.Ident)
        if !ok||x.Sel==nil||c.info.Selections[x]!=nil{return false}
        pkg,ok:=c.info.Uses[packageName].(*types.PkgName)
        if !ok||pkg==nil||pkg.Imported()==nil{return false}
        obj,ok:=typedIRCheckedConstantEarlyReturnObject(tv,c.info.Uses[x.Sel])
        if !ok||obj.Pkg()!=pkg.Imported(){return false}
        c.uses=append(c.uses,typedIRCheckedConstantEarlyReturnUse{x,obj})
        return true
    case *ast.ParenExpr:
        return c.check(x.X,depth+1)
    case *ast.UnaryExpr:
        switch x.Op{
        case token.ADD,token.SUB,token.XOR,token.NOT:return c.check(x.X,depth+1)
        }
        return false
    case *ast.BinaryExpr:
        switch x.Op{
        case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.OR,token.XOR,token.SHL,token.SHR,token.AND_NOT,
            token.LAND,token.LOR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
            return c.check(x.X,depth+1)&&c.check(x.Y,depth+1)
        }
        return false
    }
    return false
}

func typedIRCheckedConstantEarlyReturnSourceFor(info *types.Info,decl *ast.FuncDecl,origin *types.Func)(*typedIRCheckedConstantEarlyReturnSource,error){
    fail:=func(detail string)(*typedIRCheckedConstantEarlyReturnSource,error){
        return nil,fmt.Errorf("unproved checked constant early return source: %s",detail)
    }
    if info==nil||decl==nil||decl.Name==nil||decl.Type==nil||decl.Body==nil||origin==nil||
        origin.Origin()!=origin||info.Defs[decl.Name]!=origin{return fail("same actual checked function declaration")}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig==nil||(sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0)||(sig.RecvTypeParams()!=nil&&sig.RecvTypeParams().Len()!=0)||
        sig.Results().Len()!=0||(decl.Recv==nil)!=(sig.Recv()==nil){
        return fail("actual nongeneric no-result source function")
    }
    if len(decl.Body.List)<2{return fail("actual first statement followed by a nonempty original tail")}
    guard,ok:=decl.Body.List[0].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Cond==nil||guard.Body==nil||len(guard.Body.List)!=1{
        return fail("exact first if without init or else and sole return body")
    }
    returned,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(returned.Results)!=0{return fail("actual explicit no-result return")}
    tv,ok:=typedIRCheckedConstantEarlyReturnBasic(info,guard.Cond)
    if !ok||tv.Value.Kind()!=constant.Bool||!constant.BoolVal(tv.Value){
        return fail("actual checked constant true condition")
    }
    basic:=types.Unalias(tv.Type).(*types.Basic)
    if basic.Kind()!=types.Bool&&basic.Kind()!=types.UntypedBool{return fail("actual checked predeclared or untyped boolean condition")}
    expression:=&typedIRCheckedConstantEarlyReturnExpression{info:info,seen:map[ast.Expr]bool{}}
    if !expression.check(guard.Cond,0){return fail("actual pure constant-only expression without source calls")}
    // No source statement precedes the guaranteed return. Do not claim a
    // general control-flow theorem for source labels, goto or synthetic
    // AST aliases. Effects inside this exact lexical tail are deliberately
    // unproved and need not be executed or discovered as live calls.
    tail:=append([]ast.Stmt(nil),decl.Body.List[1:]...)
    seen:=map[ast.Node]bool{}
    invalid:=false
    for _,stmt:=range tail{
        if stmt==nil{return fail("actual original tail statement")}
        ast.Inspect(stmt,func(n ast.Node)bool{
            if n==nil||invalid{return false}
            if seen[n]||len(seen)>=100000{invalid=true;return false}
            seen[n]=true
            switch x:=n.(type){
            case *ast.LabeledStmt:invalid=true;return false
            case *ast.BranchStmt:if x.Tok==token.GOTO{invalid=true;return false}
            }
            return true
        })
        if invalid{return fail("original tail source labels, goto or ambiguous source nodes outside bounded proof")}
    }
    return &typedIRCheckedConstantEarlyReturnSource{
        Status:"checked_original_constant_true_early_return_source_only_no_graph_ir_authority",
        ConditionTrue:true,TailStatements:len(tail),TailNodes:len(seen),ConstantUses:len(expression.uses),
        info:info,declaration:decl,origin:origin,guard:guard,returned:returned,tail:tail,uses:expression.uses,
    },nil
}

// A later consumer cannot substitute another declaration, source checker
// or previously checked expression. Recompute the same source-only proof
// and compare its original AST/object identities, including all tail rows.
func(x *typedIRCheckedConstantEarlyReturnSource)matchesCheckedSource(info *types.Info,decl *ast.FuncDecl,origin *types.Func)bool{
    if x==nil||x.info!=info||x.declaration!=decl||x.origin!=origin||x.SourceAuthority{return false}
    y,e:=typedIRCheckedConstantEarlyReturnSourceFor(info,decl,origin)
    if e!=nil||y==nil||x.Status!=y.Status||x.ConditionTrue!=y.ConditionTrue||
        x.TailStatements!=y.TailStatements||x.TailNodes!=y.TailNodes||x.ConstantUses!=y.ConstantUses||
        x.guard!=y.guard||x.returned!=y.returned||len(x.tail)!=len(y.tail)||len(x.uses)!=len(y.uses){return false}
    for i,s:=range x.tail{if s!=y.tail[i]{return false}}
    for i,u:=range x.uses{if u!=y.uses[i]{return false}}
    return true
}
