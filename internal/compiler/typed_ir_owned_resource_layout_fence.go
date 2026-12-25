package compiler

// Independent original-source opacity fence for the future persistent
// resource binder. It is not a complete use/escape/CFG proof: copying
// pointer handles, storing them, dynamic boxing and effects need their
// own checked graph before any hand implementation is admitted.
import (
	"fmt"
	"go/ast"
	"go/types"
)

func typedIROwnedLifecycleLayoutFence(p *IRProgram, owner, child *types.Named,
	contracts []*typedIROwnedLifecycleContract)error{
	fail:=func(reason string)error{return fmt.Errorf("unproved owned-resource original layout observer: %s",reason)}
	if p==nil||p.Compiler==nil||p.Compiler.fs==nil||owner==nil||child==owner||len(contracts)==0{return fail("actual source owner and selected contracts")}
	if _,ok:=typedIROwnedLifecycleNominal(owner);!ok{return fail("canonical owner nominal")}
	if child!=nil{if _,ok:=typedIROwnedLifecycleNominal(child);!ok{return fail("canonical derived nominal")}}
	isValue:=func(t types.Type)bool{
		if t==nil{return false}
		return types.Identical(t,owner)||child!=nil&&types.Identical(t,child)
	}
	isHandle:=func(t types.Type)bool{
		if t==nil{return false}
		ptr,ok:=types.Unalias(t).(*types.Pointer)
		return ok&&isValue(ptr.Elem())
	}
	// Walk layout-bearing types, treating only an exact resource pointer
	// as an opaque terminal. A container/record of by-value resources
	// cannot become a generated layout through an unrelated nominal.
	cache:=map[types.Type]bool{}
	containsLayout:=func(t types.Type)bool{
		seen:=map[types.Type]bool{}
		var visit func(types.Type)bool
		visit=func(t types.Type)bool{
			if t==nil{return false}
			switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
			t=types.Unalias(t)
			if isValue(t){return true}
			if isHandle(t)||seen[t]{return false};seen[t]=true
			switch x:=t.(type){
			case *types.Named:
				for j:=0;j<x.TypeArgs().Len();j++{if visit(x.TypeArgs().At(j)){return true}}
				return visit(x.Underlying())
			case *types.Pointer:return visit(x.Elem())
			case *types.Array:return visit(x.Elem())
			case *types.Slice:return visit(x.Elem())
			case *types.Map:return visit(x.Key())||visit(x.Elem())
			case *types.Chan:return visit(x.Elem())
			case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
			case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
			case *types.Signature:
				return visit(x.Params())||visit(x.Results())
			case *types.Interface:
				x.Complete();for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
				for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
			case *types.TypeParam:return visit(x.Constraint())
			case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
			}
			return false
		}
		if known,ok:=cache[t];ok{return known}
		got:=visit(t);cache[t]=got;return got
	}
	fields:=map[*types.Var]bool{}
	for _,n:=range []*types.Named{owner,child}{
		if n==nil{continue}
		st,ok:=n.Underlying().(*types.Struct);if !ok{return fail("actual opaque resource record")}
		for j:=0;j<st.NumFields();j++{fields[st.Field(j)]=true}
	}
	selected:=map[*types.Func]*typedIROwnedLifecycleContract{}
	handBodies:=map[*ast.BlockStmt]bool{}
	for _,c:=range contracts{
		if c==nil||c.Origin==nil||c.Owner!=owner&&c.Owner!=child||selected[c.Origin]!=nil{return fail("distinct checked operation owners")}
		actual,err:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
		if err!=nil||actual.ABI!=c.ABI||actual.Declaration.ID!=c.Declaration.ID||
			actual.Declaration.DeclarationSHA256!=c.Declaration.DeclarationSHA256||
			actual.Declaration.BodySHA256!=c.Declaration.BodySHA256||actual.Declaration.decl!=c.Declaration.decl{
			return fail("different current checked operation contract")
		}
		selected[c.Origin]=c
		if c.Mode!="generated_method"{
			body:=actual.Declaration.decl.Body
			if body==nil||handBodies[body]{return fail("different selected body")}
			handBodies[body]=true
		}
	}
	typeRows:=map[*types.Named]int{}
	observedHand:=map[*ast.BlockStmt]bool{}
	for _,file:=range p.Files[1:]{
		pkg:=p.SourcePackage(file.Package)
		if file.AST==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||file.Source==nil||
			p.fileIDs[file.AST]!=file.ID{return fail("actual physical checked source roster")}
		var violation ast.Node
		ast.Inspect(file.AST,func(n ast.Node)bool{
			if n==nil||violation!=nil{return false}
			switch x:=n.(type){
			case *ast.TypeSpec:
				obj,_:=pkg.Info.Defs[x.Name].(*types.TypeName)
				if obj!=nil&&(obj==owner.Obj()||child!=nil&&obj==child.Obj()){
					named,_:=obj.Type().(*types.Named)
					if named==nil||typeRows[named]!=0{violation=n;return false}
					typeRows[named]++
					// The canonical layout is retained as checked source.
					// Only its direct independent observers are fenced here.
					return false
				}
			case *ast.BlockStmt:
				if handBodies[x]{
					if observedHand[x]{violation=n;return false}
					observedHand[x]=true;return false
				}
			case *ast.SelectorExpr:
				if sel:=pkg.Info.Selections[x];sel!=nil{
					if field,ok:=sel.Obj().(*types.Var);ok&&fields[field]{violation=n;return false}
					direct:=isValue(sel.Recv())||isHandle(sel.Recv())
					fn,ok:=sel.Obj().(*types.Func)
					originReceiver:=false
					if ok{
						sig,_:=fn.Type().(*types.Signature)
						if sig!=nil&&sig.Recv()!=nil{originReceiver=isValue(sig.Recv().Type())||isHandle(sig.Recv().Type())}
					}
					if direct||originReceiver{
						if !ok||selected[fn.Origin()]==nil||len(sel.Index())!=1{violation=n;return false}
					}
				}
			case *ast.CallExpr:
				if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[id]==types.Universe.Lookup("new")&&isHandle(pkg.Info.TypeOf(x)){
					violation=n;return false
				}
			case *ast.Ident:
				if v,ok:=pkg.Info.Defs[x].(*types.Var);ok&&containsLayout(v.Type()){
					violation=n;return false
				}
			}
			// Reject direct by-value observations including a dereference
			// or composite literal of the opaque original type. Type
			// expressions themselves remain checked Go metadata.
			if e,ok:=n.(ast.Expr);ok{
				if tv,ok:=pkg.Info.Types[e];ok&&!tv.IsType()&&containsLayout(tv.Type){
					violation=n;return false
				}
			}
			return true
		})
		if violation!=nil{
			pos:=p.Compiler.fs.PositionFor(violation.Pos(),false)
			return fail(fmt.Sprintf("%s",pos))
		}
	}
	if typeRows[owner]!=1||child!=nil&&typeRows[child]!=1||len(observedHand)!=len(handBodies){
		return fail("missing exact original type or selected body")
	}
	return nil
}
