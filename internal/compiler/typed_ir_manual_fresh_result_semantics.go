package compiler

// Checked semantics metadata for the first explicit fresh-owned
// byte/error return mode. The source ownership proof and independently
// checked argument/result ABI remain authoritative. This witness only
// guards maintenance against a changed actual constant/type meaning
// in the same original body. It does not admit a new source operation.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
)

// The explicit source grammar defines byte/scalar locals, but contains
// no local type or constant declarations. The checked type/constant
// binding must therefore be the actual package-scope or universe
// object, not a guessed name or a whole-file-position identity.
func typedIRManualFreshResultSemanticBinding(obj types.Object)([]any,error){
	if obj==nil{return nil,fmt.Errorf("missing actual fresh-result semantic binding")}
	if obj.Pkg()==nil{
		if types.Universe.Lookup(obj.Name())!=obj{return nil,fmt.Errorf("different actual fresh-result universe object")}
		return []any{"universe",obj.Name()},nil
	}
	pkg:=obj.Pkg()
	if pkg.Path()==""||obj.Parent()!=pkg.Scope()||pkg.Scope().Lookup(obj.Name())!=obj{
		return nil,fmt.Errorf("unproved actual fresh-result semantic package binding")
	}
	return []any{"package",pkg.Path(),obj.Name()},nil
}

func typedIRManualFreshResultCheckedSemanticsSHA(r *typedIRManualFreshResultSourceProof)(string,error){
	if r==nil||r.pkg==nil||r.pkg.Type==nil||r.pkg.Info==nil||r.origin==nil||r.decl==nil||r.decl.Name==nil||
		r.origin.Pkg()!=r.pkg.Type||r.pkg.Info.Defs[r.decl.Name]!=r.origin||r.decl.Body==nil||
		!r.decl.Body.Pos().IsValid()||!r.decl.Body.End().IsValid()||r.decl.Body.End()<=r.decl.Body.Pos(){
		return "",fmt.Errorf("missing actual checked fresh-result semantic source")
	}
	root,info:=r.decl.Body,r.pkg.Info
	witness:=[]any{}
	var failure error
	// Same deep checked nominal/layout/constant encoder as the
	// existing initializer witness. This grammar cannot declare a
	// local type, so no initializer-specific lexical position is
	// supplied; non-package/universe nominal identities fail closed.
	shape:=func(t types.Type)([]any,error){
		builder:=typedIRManualInitializerSemanticTypes{active:map[types.Type]int{}}
		return builder.typeShape(t)
	}
	ast.Inspect(root,func(n ast.Node)bool{
		if n==nil||failure!=nil{return false}
		expr,ok:=n.(ast.Expr)
		if !ok{return true}
		tv,typed:=info.Types[expr]
		var binding types.Object
		if id,ok:=expr.(*ast.Ident);ok{
			switch obj:=info.Uses[id].(type){
			case *types.TypeName,*types.Const:binding=obj
			}
		}
		if (!typed||tv.Value==nil&&!tv.IsType())&&binding==nil{return true}
		if !expr.Pos().IsValid()||!expr.End().IsValid()||expr.Pos()<root.Pos()||
			expr.End()>root.End()||expr.End()<=expr.Pos(){
			failure=fmt.Errorf("different actual fresh-result semantic expression region")
			return false
		}
		// No whole-file offset or declaration ordinal. The original
		// pinned body hash is a separate comparison; these positions
		// are relative to its original checked AST.
		start,end:=int(expr.Pos()-root.Pos()),int(expr.End()-root.Pos())
		if typed&&(tv.Value!=nil||tv.IsType()){
			t,err:=shape(tv.Type)
			if err!=nil{failure=err;return false}
			row:=[]any{start,end,t}
			if tv.Value!=nil{
				if tv.Value.Kind()==constant.Unknown{failure=fmt.Errorf("unknown actual fresh-result constant occurrence");return false}
				row=append(row,"constant",typedIRManualInitializerSemanticConstant(tv.Value))
			}else{row=append(row,"type")}
			witness=append(witness,row)
		}
		if binding!=nil{
			obj,err:=typedIRManualFreshResultSemanticBinding(binding)
			if err!=nil{failure=err;return false}
			t,err:=shape(binding.Type())
			if err!=nil{failure=err;return false}
			row:=[]any{start,end,t,obj}
			if c,ok:=binding.(*types.Const);ok{
				if c==types.Universe.Lookup("iota"){
					if !typed||tv.Value==nil||tv.Value.Kind()==constant.Unknown{failure=fmt.Errorf("missing actual fresh-result iota value");return false}
					row=append(row,"iota",typedIRManualInitializerSemanticConstant(tv.Value))
				}else{
					if c.Val()==nil||c.Val().Kind()==constant.Unknown{failure=fmt.Errorf("unknown actual fresh-result constant binding");return false}
					row=append(row,"constant_binding",typedIRManualInitializerSemanticConstant(c.Val()))
				}
			}else{row=append(row,"type_binding")}
			witness=append(witness,row)
		}
		return true
	})
	if failure!=nil{return "",failure}
	// Nil-only vs the one actual canonical source constructor. This
	// is source-family identity/type evidence only, not authorization
	// of an error provider, arbitrary external functions, or effects.
	var errorFamily []any
	if r.newOrigin!=nil{
		obj,err:=typedIRManualFreshResultSemanticBinding(r.newOrigin)
		if err!=nil{return "",err}
		t,err:=shape(r.newOrigin.Type())
		if err!=nil{return "",err}
		errorFamily=[]any{obj,t}
	}
	raw,err:=json.Marshal([]any{"go2rust.manual-fresh-result-checked-semantics/v1",witness,errorFamily})
	if err!=nil{return "",err}
	return typedIRManualDigest(raw),nil
}
