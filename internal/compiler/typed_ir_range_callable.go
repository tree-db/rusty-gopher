package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
)

// Range over a Go function is a synchronous invocation of the
// iterator, with a real callback whose result controls continuation.
// The lexical range body is its own invocation frame even though it
// is not spelled as a FuncLit. Do not collect values before executing
// the actual loop body (that changes effects and early termination).
func(q *typedIRInstanceGraph) RangeClosure(id IRInstanceID,n *ast.RangeStmt)*typedIRClosure {
	if q==nil || n==nil{return nil}
	return q.Closure(q.rangeIDs[id][n])
}

func typedIRRangeYield(inst *typedIRInstance,n *ast.RangeStmt)(*types.Signature,bool,error) {
	if inst==nil||inst.Package==nil||n==nil{return nil,false,fmt.Errorf("missing typed range")}
	raw:=inst.Package.Info.TypeOf(n.X)
	if raw==nil{return nil,false,fmt.Errorf("range expression lacks checked type")}
	// Do not alter the ownership/type work of ordinary range sources.
	// A type parameter needs its actual argument before deciding.
	if _,param:=types.Unalias(raw).(*types.TypeParam);!param{
		if _,callable:=raw.Underlying().(*types.Signature);!callable{return nil,false,nil}
	}
	actual,err:=inst.sub.Type(raw)
	if err!=nil{return nil,false,err}
	iter,ok:=actual.Underlying().(*types.Signature)
	if !ok{return nil,false,nil}
	if err:=typedIRRangeFunctionVersion(inst.Package,n);err!=nil{return nil,true,err}
	if iter.Variadic()||iter.Params().Len()!=1||iter.Results().Len()!=0 {
		return nil,true,fmt.Errorf("range function has invalid checked iterator signature")
	}
	yield,ok:=iter.Params().At(0).Type().Underlying().(*types.Signature)
	if !ok||yield.Variadic()||yield.Params().Len()>2||yield.Results().Len()!=1||
		!types.Identical(yield.Results().At(0).Type(),types.Typ[types.Bool]) {
		return nil,true,fmt.Errorf("range function has invalid checked yield signature")
	}
	return yield,true,nil
}

// A checked function range requires Go 1.23 or later, including the
// actual effective version of its physical file, not the driver version.
func typedIRRangeFunctionVersion(p *Package,n *ast.RangeStmt)error {
	if p==nil||p.Info==nil||n==nil{return fmt.Errorf("missing checked range function source")}
	for _,file:=range p.Files{
		if file.Pos()<=n.Pos()&&n.End()<=file.End(){
			v:=p.Info.FileVersions[file]
			if !version.IsValid(v)||version.Compare(v,"go1.23")<0{return fmt.Errorf("function range requires checked Go 1.23 or later")}
			return nil
		}
	}
	return fmt.Errorf("function range has no checked physical file")
}

// The first generic range callback backend has one local continuation
// result. A return/defer originating in the original enclosing
// function, or a goto/labeled transfer across callback frames, needs
// the shared nonlocal control/unwind lowering. Refuse those transfers
// rather than turning them into an ordinary callback return.
func typedIRRangeLocalControl(n *ast.RangeStmt)error {
	var failure error
	ast.Inspect(n.Body,func(raw ast.Node)bool {
		if failure!=nil{return false}
		switch x:=raw.(type) {
		case *ast.FuncLit:
			return false // original nested function owns its own effects
		case *ast.ReturnStmt,*ast.DeferStmt:
			failure=fmt.Errorf("range function body needs nonlocal return/defer lowering")
			return false
		case *ast.BranchStmt:
			if x.Tok==token.GOTO||x.Label!=nil {
				failure=fmt.Errorf("range function body needs nonlocal label lowering")
				return false
			}
		}
		return true
	})
	return failure
}

func typedIRInside(n,outer ast.Node)bool {
	return n!=nil&&outer!=nil&&outer.Pos()<=n.Pos()&&n.End()<=outer.End()
}
func typedIRRangeOwnsNode(r *ast.RangeStmt,n ast.Node)bool {
	return r!=nil&&(typedIRInside(n,r.Key)||typedIRInside(n,r.Value)||typedIRInside(n,r.Body))
}

// The physical range body uses enclosing locals through the same
// actual Place cells as a literal closure. Declarations within its
// fresh frame are not captured from the enclosing function. Transitive
// nested closure uses still require an outer handle in this frame.
func(q *typedIRInstanceGraph) rangeCaptures(inst *typedIRInstance,r *ast.RangeStmt,lexical ast.Node)([]typedIRCapture,error) {
	p:=inst.Package
	seen:=map[*types.Var]bool{}
	var out []typedIRCapture
	for _,root:=range []ast.Node{r.Key,r.Value,r.Body} {
		if root==nil{continue}
		for n:=range ast.Preorder(root) {
			id,ok:=n.(*ast.Ident);if !ok{continue}
			v,_:=p.Info.Uses[id].(*types.Var)
			if v==nil||v.IsField()||seen[v]{continue}
			owner,known:=q.owners[v]
			if !known {
				if v.Pkg()==nil||v.Parent()==v.Pkg().Scope()||v.Pkg()!=p.Type{continue}
				return nil,fmt.Errorf("range function: unknown lexical owner for %s",v.Name())
			}
			if owner.owner==nil {continue}
			// Variables local to this range, including those observed
			// only by nested literals, get a fresh invocation slot.
			if typedIRRangeOwnsNode(r,owner.decl){continue}
			if owner.owner!=lexical&&!q.ancestor(owner.owner,lexical){continue}
			t,err:=inst.sub.Type(v.Type());if err!=nil{return nil,err}
			seen[v]=true
			out=append(out,typedIRCapture{Var:v,Type:t,Owner:owner.owner,
				Declaration:owner.decl,Iteration:owner.iteration,SharedCell:true})
			q.captured[inst.ID][v]=true
		}
	}
	return out,nil
}

func(q *typedIRInstanceGraph) addRangeClosure(inst *typedIRInstance,r *ast.RangeStmt,parent IRClosureID,yield *types.Signature)(*typedIRClosure,error) {
	if existing:=q.RangeClosure(inst.ID,r);existing!=nil{return existing,nil}
	if r==nil||r.Body==nil||yield==nil{return nil,fmt.Errorf("range function body/signature missing")}
	if err:=typedIRRangeLocalControl(r);err!=nil{return nil,err}
	var lexical ast.Node
	if inst.Decl!=nil{lexical=inst.Decl}
	if parent!=0 {
		owner:=q.Closure(parent)
		if owner==nil{return nil,fmt.Errorf("range function lacks enclosing callback")}
		if owner.Range!=nil{lexical=owner.LexicalOwner}else{lexical=owner.Literal}
	}
	if lexical==nil{return nil,fmt.Errorf("range function has no enclosing source function")}
	held,err:=q.rangeCaptures(inst,r,lexical);if err!=nil{return nil,err}
	// The source yield signature may use parameter objects declared
	// by another package. Create actual fresh synthetic argument
	// objects in this callback's own package. The original Key/Value
	// assignments remain explicit typed IR operations in its body.
	args:=make([]*types.Var,yield.Params().Len())
	for j:=range args {
		args[j]=types.NewVar(r.Pos(),inst.Package.Type,fmt.Sprintf("range_arg_%d",j),yield.Params().At(j).Type())
	}
	cont:=types.NewVar(r.Pos(),inst.Package.Type,"",types.Typ[types.Bool])
	sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(args...),types.NewTuple(cont),false)
	id:=IRClosureID(len(q.closures)+1)
	c:=&typedIRClosure{ID:id,Instance:inst.ID,Parent:parent,Package:inst.Package,
		Range:r,LexicalOwner:lexical,Signature:sig,Captures:held}
	q.closures=append(q.closures,c)
	q.rangeIDs[inst.ID][r]=id
	return c,nil
}

// Some original AST declarations belong to the synthetic range
// callback rather than the enclosing original FuncDecl/FuncLit.
// This matters when an escaping literal in the range body captures
// a per-yield variable. The innermost range frame owns its fresh cell.
func(q *typedIRInstanceGraph) captureFrame(id IRInstanceID,c typedIRCapture)ast.Node {
	var best *ast.RangeStmt
	for _,closure:=range q.closures {
		r:=closure.Range
		if closure.Instance!=id||r==nil||closure.LexicalOwner!=c.Owner||
			!typedIRRangeOwnsNode(r,c.Declaration){continue}
		if best==nil||typedIRInside(r,best){best=r}
	}
	if best!=nil{return best}
	return c.Owner
}
