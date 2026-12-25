package compiler

// An explicit source ownership proof for the first handwritten
// receiverless ([]byte,error) result boundary. This proof checks the
// original Go source, not a replacement body or generated Rust. It
// neither admits an error provider nor lowers a source expression.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRManualFreshResultReturn struct {
	statement *ast.ReturnStmt
	byteRole,errorRole string
	allocation ast.Expr
	local *types.Var
	view *ast.SliceExpr
	newCall *ast.CallExpr
}

type typedIRManualFreshResultSourceProof struct {
	program *IRProgram
	declaration *typedIRManualDecl
	pkg *Package
	origin *types.Func
	decl *ast.FuncDecl
	signature *types.Signature
	args []typedIRManualArgMode
	results []typedIRManualResultMode
	fresh map[*types.Var]ast.Expr
	returns []typedIRManualFreshResultReturn
	newOrigin *types.Func // nil-only error source when absent
	file IRFileID
	goFile,goSHA,declarationSHA,bodySHA string
	checkedSemanticsSHA string
}

type typedIRManualFreshResultReturnReceipt struct {
	Return IRSpan `json:"return"`
	Bytes IRSpan `json:"bytes"`
	BytesRole string `json:"bytes_role"`
	Allocation *IRSpan `json:"allocation,omitempty"`
	Error IRSpan `json:"error"`
	ErrorRole string `json:"error_role"`
}
type typedIRManualFreshResultReceipt struct {
	ID string `json:"id"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	BodySHA256 string `json:"body_sha256"`
	CheckedResultSemanticsSHA256 string `json:"checked_result_semantics_sha256"`
	ResultModes []typedIRManualResultMode `json:"result_modes"`
	FreshTextError bool `json:"fresh_text_error"`
	Returns []typedIRManualFreshResultReturnReceipt `json:"returns"`
}

// The first source scope may only originate an ordinary canonical
// []byte (including aliases), never a user-defined slice type.
func typedIRManualFreshResultByteType(t types.Type)bool{
	return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
func typedIRManualFreshResultScalar(t types.Type)bool{
	if t==nil{return false}
	t=types.Default(t)
	if t==nil{return false}
	_,ok:=t.Underlying().(*types.Basic)
	return ok&&typedIRManualValueType(t,map[types.Type]bool{})
}

type typedIRManualFreshResultChecker struct {
	proof *typedIRManualFreshResultSourceProof
	info *types.Info
	input map[*types.Var]bool
	scalar map[*types.Var]bool
}

func(c *typedIRManualFreshResultChecker) variable(e ast.Expr)*types.Var{
	if e==nil{return nil}
	id,_:=ast.Unparen(e).(*ast.Ident)
	if id==nil{return nil}
	v,_:=c.info.Uses[id].(*types.Var)
	return v
}
func(c *typedIRManualFreshResultChecker) byteVar(e ast.Expr,onlyFresh bool)*types.Var{
	v:=c.variable(e)
	if v==nil||!typedIRManualFreshResultByteType(v.Type())||
		(c.proof.fresh[v]==nil&&(onlyFresh||!c.input[v])){return nil}
	return v
}
func(c *typedIRManualFreshResultChecker) builtin(e ast.Expr,name string)bool{
	id,_:=ast.Unparen(e).(*ast.Ident)
	obj:=types.Universe.Lookup(name)
	_,ok:=obj.(*types.Builtin)
	return ok&&id!=nil&&c.info.Uses[id]==obj
}
func(c *typedIRManualFreshResultChecker) nilExpr(e ast.Expr)bool{
	if e==nil{return false}
	id,_:=ast.Unparen(e).(*ast.Ident)
	return id!=nil&&c.info.Uses[id]==types.Universe.Lookup("nil")&&c.info.Types[id].IsNil()
}
func(c *typedIRManualFreshResultChecker) zero(e ast.Expr)bool{
	if e==nil||!c.scalarExpr(e){return false}
	v:=c.info.Types[ast.Unparen(e)].Value
	return v!=nil&&v.Kind()==constant.Int&&constant.Sign(v)==0
}
func(c *typedIRManualFreshResultChecker) copyExpr(call *ast.CallExpr)bool{
	return call!=nil&&!call.Ellipsis.IsValid()&&c.builtin(call.Fun,"copy")&&len(call.Args)==2&&
		c.byteVar(call.Args[0],true)!=nil&&c.byteVar(call.Args[1],false)!=nil
}

// All read expressions in this source grammar are finite owned
// scalars, or bounded ordinary reads of one actual local byte slot.
// The readonly input mode has no capacity, address, method, pointer,
// unknown callable, or slice-header escape authority.
func(c *typedIRManualFreshResultChecker) scalarExpr(e ast.Expr)bool{
	if e==nil{return false}
	e=ast.Unparen(e)
	if !typedIRManualFreshResultScalar(c.info.TypeOf(e)){return false}
	switch x:=e.(type){
	case *ast.BasicLit:
		return c.info.Types[x].Value!=nil
	case *ast.Ident:
		switch v:=c.info.Uses[x].(type){
		case *types.Const:return v.Val()!=nil
		case *types.Var:return c.scalar[v]
		}
	case *ast.UnaryExpr:
		switch x.Op{case token.ADD,token.SUB,token.XOR,token.NOT:return c.scalarExpr(x.X)}
	case *ast.BinaryExpr:
		if x.Op==token.EQL||x.Op==token.NEQ{
			if c.nilExpr(x.X){return c.byteVar(x.Y,false)!=nil}
			if c.nilExpr(x.Y){return c.byteVar(x.X,false)!=nil}
		}
		switch x.Op{
		case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.OR,token.XOR,token.AND_NOT,
			token.SHL,token.SHR,token.LAND,token.LOR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
			return c.scalarExpr(x.X)&&c.scalarExpr(x.Y)
		}
	case *ast.IndexExpr:
		return c.byteVar(x.X,false)!=nil&&c.scalarExpr(x.Index)
	case *ast.CallExpr:
		if x.Ellipsis.IsValid(){return false}
		if c.copyExpr(x){return true}
		if len(x.Args)!=1{return false}
		if c.builtin(x.Fun,"len"){
			if c.byteVar(x.Args[0],false)!=nil{return true}
			t:=c.info.TypeOf(x.Args[0])
			basic,ok:=typedIRManualFreshResultBasic(t)
			return ok&&basic.Info()&types.IsString!=0&&c.scalarExpr(x.Args[0])
		}
		if c.builtin(x.Fun,"cap"){return c.byteVar(x.Args[0],true)!=nil}
		// Ordinary scalar conversions only (never a callable, a
		// pointer conversion, or a byte slice/string backing view).
		return c.info.Types[ast.Unparen(x.Fun)].IsType()&&c.scalarExpr(x.Args[0])
	}
	return false
}
func typedIRManualFreshResultBasic(t types.Type)(*types.Basic,bool){
	if t==nil{return nil,false}
	b,ok:=t.Underlying().(*types.Basic)
	return b,ok
}

// A direct make or slice literal creates fresh initialized backing.
// Its length/capacity/scalar elements are ordinary checked source
// expressions. No alias header, append, pool, unknown helper or
// return conversion can be treated as an allocation.
func(c *typedIRManualFreshResultChecker) allocation(e ast.Expr)ast.Expr{
	if e==nil||!typedIRManualFreshResultByteType(c.info.TypeOf(e)){return nil}
	switch x:=ast.Unparen(e).(type){
	case *ast.CallExpr:
		if !c.builtin(x.Fun,"make")||x.Ellipsis.IsValid()||len(x.Args)<2||len(x.Args)>3||
			!c.info.Types[ast.Unparen(x.Args[0])].IsType()||
			!typedIRManualFreshResultByteType(c.info.TypeOf(x.Args[0])){return nil}
		for _,arg:=range x.Args[1:]{if !c.scalarExpr(arg){return nil}}
		return x
	case *ast.CompositeLit:
		if x.Type==nil||!c.info.Types[x.Type].IsType(){return nil}
		for _,element:=range x.Elts{
			if kv,ok:=element.(*ast.KeyValueExpr);ok{
				if !c.scalarExpr(kv.Key)||!c.scalarExpr(kv.Value){return nil}
			}else if !c.scalarExpr(element){return nil}
		}
		return x
	}
	return nil
}

func(c *typedIRManualFreshResultChecker) writeScalar(e ast.Expr,blank bool)bool{
	if e==nil{return false}
	switch x:=ast.Unparen(e).(type){
	case *ast.Ident:
		if blank&&x.Name=="_"{return true}
		v,_:=c.info.Uses[x].(*types.Var)
		return v!=nil&&c.scalar[v]
	case *ast.IndexExpr:
		return c.byteVar(x.X,true)!=nil&&c.scalarExpr(x.Index)
	}
	return false
}

func(c *typedIRManualFreshResultChecker) assign(s *ast.AssignStmt)bool{
	if s==nil||len(s.Lhs)!=1||len(s.Rhs)!=1{return false}
	if s.Tok==token.DEFINE{
		id,_:=s.Lhs[0].(*ast.Ident)
		if id==nil||id.Name=="_"{return false}
		v,_:=c.info.Defs[id].(*types.Var)
		if v==nil||v.Pkg()!=c.proof.pkg.Type||v.Parent()==c.proof.pkg.Type.Scope()||
			c.input[v]||c.scalar[v]||c.proof.fresh[v]!=nil{return false}
		if typedIRManualFreshResultByteType(v.Type()){
			a:=c.allocation(s.Rhs[0])
			if a==nil{return false}
			c.proof.fresh[v]=a
			return true
		}
		if !typedIRManualFreshResultScalar(v.Type())||!c.scalarExpr(s.Rhs[0]){return false}
		c.scalar[v]=true
		return true
	}
	switch s.Tok{
	case token.ASSIGN,token.ADD_ASSIGN,token.SUB_ASSIGN,token.MUL_ASSIGN,token.QUO_ASSIGN,token.REM_ASSIGN,
		token.AND_ASSIGN,token.OR_ASSIGN,token.XOR_ASSIGN,token.AND_NOT_ASSIGN,token.SHL_ASSIGN,token.SHR_ASSIGN:
		// No whole byte header assignment, including a copy of
		// another fresh local. Only scalar/local element writes.
		return c.writeScalar(s.Lhs[0],s.Tok==token.ASSIGN)&&c.scalarExpr(s.Rhs[0])
	}
	return false
}

// Source only, exact actual canonical errors.New. Final selected
// stock source/capsule and dynamic error family must separately be
// authenticated by the caller. No artificial IRCall is inferred for
// an original manual-owned body which was not lowered.
func(c *typedIRManualFreshResultChecker) textError(e ast.Expr)*ast.CallExpr{
	if e==nil{return nil}
	call,_:=ast.Unparen(e).(*ast.CallExpr)
	if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return nil}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||sel.Sel==nil||c.info.Selections[sel]!=nil{return nil}
	name,_:=ast.Unparen(sel.X).(*ast.Ident)
	if name==nil{return nil}
	pn,_:=c.info.Uses[name].(*types.PkgName)
	if pn==nil||pn.Pkg()!=c.proof.pkg.Type||pn.Imported()==nil||pn.Imported().Path()!="errors"{return nil}
	owner:=pn.Imported()
	count:=0
	for _,dep:=range c.proof.pkg.Type.Imports(){if dep==owner{count++}}
	fn,_:=c.info.Uses[sel.Sel].(*types.Func)
	if count!=1||fn==nil||fn.Origin()!=fn||fn.Pkg()!=owner||fn.Name()!="New"||
		fn.Parent()!=owner.Scope()||owner.Scope().Lookup("New")!=fn{return nil}
	sig,_:=fn.Type().(*types.Signature)
	errorType:=types.Universe.Lookup("error").Type()
	if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
		sig.Params().Len()!=1||sig.Results().Len()!=1||
		!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
		!types.Identical(sig.Results().At(0).Type(),errorType)||
		!types.Identical(c.info.TypeOf(call),errorType)||!c.scalarExpr(call.Args[0])||
		(c.proof.newOrigin!=nil&&c.proof.newOrigin!=fn){return nil}
	c.proof.newOrigin=fn
	return call
}

func(c *typedIRManualFreshResultChecker) result(s *ast.ReturnStmt)bool{
	if s==nil||len(s.Results)!=2{return false}
	row:=typedIRManualFreshResultReturn{statement:s}
	bytesExpr:=s.Results[0]
	allocation:=c.allocation(bytesExpr)
	switch{
	case c.nilExpr(bytesExpr):row.byteRole="nil"
	case allocation!=nil:
		row.byteRole,row.allocation="fresh_allocation",allocation
	case c.byteVar(bytesExpr,true)!=nil:
		row.local=c.byteVar(bytesExpr,true)
		row.byteRole,row.allocation="fresh_local",c.proof.fresh[row.local]
	default:
		view,_:=ast.Unparen(bytesExpr).(*ast.SliceExpr)
		if view==nil||!typedIRManualFreshResultByteType(c.info.TypeOf(view))||
			(view.Low!=nil&&!c.zero(view.Low))||
			(view.High!=nil&&!c.scalarExpr(view.High))||
			(view.Slice3&&(view.High==nil||view.Max==nil||!c.scalarExpr(view.Max)))||
			(!view.Slice3&&view.Max!=nil){return false}
		row.local=c.byteVar(view.X,true)
		if row.local==nil{return false}
		row.byteRole,row.allocation,row.view="fresh_local_zero_start_view",c.proof.fresh[row.local],view
	}
	if c.nilExpr(s.Results[1]){
		row.errorRole="nil"
	}else{
		row.newCall=c.textError(s.Results[1])
		if row.newCall==nil{return false}
		row.errorRole="fresh_text"
	}
	c.proof.returns=append(c.proof.returns,row)
	return true
}

func(c *typedIRManualFreshResultChecker) block(b *ast.BlockStmt)bool{
	if b==nil{return false}
	for _,s:=range b.List{if !c.statement(s){return false}}
	return true
}
func(c *typedIRManualFreshResultChecker) increment(s *ast.IncDecStmt)bool{
	return s!=nil&&(s.Tok==token.INC||s.Tok==token.DEC)&&c.writeScalar(s.X,false)
}
func(c *typedIRManualFreshResultChecker) statement(s ast.Stmt)bool{
	switch x:=s.(type){
	case *ast.BlockStmt:return c.block(x)
	case *ast.AssignStmt:return c.assign(x)
	case *ast.IncDecStmt:return c.increment(x)
	case *ast.ExprStmt:
		call,_:=ast.Unparen(x.X).(*ast.CallExpr)
		return c.copyExpr(call)
	case *ast.IfStmt:
		return x.Init==nil&&c.scalarExpr(x.Cond)&&c.block(x.Body)&&
			(x.Else==nil||c.statement(x.Else))
	case *ast.ForStmt:
		// Simple ordinary indexed loops. This is an ownership
		// proof, not termination/bounds or functional parity.
		if x.Init!=nil{
			init,ok:=x.Init.(*ast.AssignStmt);if !ok||!c.assign(init){return false}
		}
		if x.Cond==nil||!c.scalarExpr(x.Cond){return false}
		if x.Post!=nil{
			switch post:=x.Post.(type){
			case *ast.AssignStmt:if post.Tok==token.DEFINE||!c.assign(post){return false}
			case *ast.IncDecStmt:if !c.increment(post){return false}
			default:return false
			}
		}
		return c.block(x.Body)
	case *ast.ReturnStmt:return c.result(x)
	case *ast.EmptyStmt:return true
	}
	// No arbitrary call, range/callback, goroutine/defer, label or
	// goto, address-taking, aggregate escape, global write, named
	// result slot, slice-header rebind, or hidden source operation.
	return false
}

func typedIRManualFreshResultCheckedBody(pkg *Package,origin *types.Func,decl *ast.FuncDecl,
	args []typedIRManualArgMode,results []typedIRManualResultMode)(*typedIRManualFreshResultSourceProof,error){
	fail:=func()(*typedIRManualFreshResultSourceProof,error){return nil,fmt.Errorf("unproved original fresh-owned bytes and checked error return source")}
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Info.Defs==nil||pkg.Info.Uses==nil||pkg.Info.Types==nil||
		origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type||origin.Parent()!=pkg.Type.Scope()||
		pkg.Type.Scope().Lookup(origin.Name())!=origin||origin.Name()=="main"||origin.Name()=="init"||
		origin.Name()=="_"||decl==nil||decl.Name==nil||decl.Name.Name!=origin.Name()||decl.Recv!=nil||
		decl.Body==nil||decl.Type==nil||pkg.Info.Defs[decl.Name]!=origin||
		len(results)!=2||results[0]!=typedIRManualOwnedFreshBytesResult||results[1]!=typedIRManualCheckedErrorResult{return fail()}
	matches:=0
	for _,file:=range pkg.Files{
		if file==nil{return fail()}
		for _,node:=range file.Decls{if node==decl{matches++}}
	}
	if matches!=1{return fail()}
	sig,_:=origin.Type().(*types.Signature)
	if err:=typedIRManualSignatureWithResultModes(sig,args,results);err!=nil{return nil,err}
	r:=&typedIRManualFreshResultSourceProof{pkg:pkg,origin:origin,decl:decl,signature:sig,
		args:append([]typedIRManualArgMode(nil),args...),results:append([]typedIRManualResultMode(nil),results...),
		fresh:map[*types.Var]ast.Expr{}}
	c:=&typedIRManualFreshResultChecker{proof:r,info:pkg.Info,input:map[*types.Var]bool{},scalar:map[*types.Var]bool{}}
	for j,mode:=range args{
		v:=sig.Params().At(j)
		if v==nil||v.Name()==""||v.Name()=="_"{return fail()}
		switch mode{
		case typedIRManualVisibleBytesArg:
			if !typedIRManualFreshResultByteType(v.Type()){return fail()}
			c.input[v]=true
		case typedIRManualValueArg:
			// A finite owned aggregate may be unused. This first
			// original body grammar only observes plain scalars.
			if typedIRManualFreshResultScalar(v.Type()){c.scalar[v]=true}
		default:return fail()
		}
	}
	if !c.block(decl.Body)||len(r.returns)==0{return fail()}
	// Every actual original explicit return must be in the checked
	// source list, including both arms of ordinary branches.
	count:=0
	ast.Inspect(decl.Body,func(n ast.Node)bool{
		if _,ok:=n.(*ast.ReturnStmt);ok{count++}
		return true
	})
	if count!=len(r.returns){return fail()}
	semanticSHA,err:=typedIRManualFreshResultCheckedSemanticsSHA(r)
	if err!=nil{return nil,err}
	r.checkedSemanticsSHA=semanticSHA
	return r,nil
}

func typedIRManualFreshResultSpan(p *IRProgram,d *typedIRManualDecl,n ast.Node)(IRSpan,string,error){
	fail:=func()(IRSpan,string,error){return IRSpan{},"",fmt.Errorf("different actual fresh-result original source region")}
	if p==nil||d==nil||d.program!=p||p.Compiler==nil||p.Compiler.fs==nil||d.pkg==nil||
		d.file==0||int(d.file)>=len(p.Files)||n==nil||!n.Pos().IsValid()||!n.End().IsValid(){return fail()}
	file:=p.Files[d.file]
	tf:=p.Compiler.fs.File(n.Pos())
	if file.ID!=d.file||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=d.file||
		p.SourcePackage(file.Package)!=d.pkg||file.Path!=d.spec.GoFile||
		typedIRManualDigest(file.Source)!=d.spec.GoSHA256||
		tf==nil||tf!=p.Compiler.fs.File(n.End())||tf!=p.Compiler.fs.File(file.AST.Pos())||
		tf.Size()!=len(file.Source){return fail()}
	span:=p.SpanNode(n)
	if span.File!=d.file||span.Start!=int(n.Pos())-tf.Base()||span.End!=int(n.End())-tf.Base()||
		span.Start<0||span.End<=span.Start||span.End>len(file.Source){return fail()}
	return span,typedIRManualDigest(file.Source[span.Start:span.End]),nil
}

// The existing actual source matcher captures the canonical d and
// Rust asset separately. This is an additional explicit result
// ownership source requirement, never an ordinary signature or
// source-manifest fallback.
func prepareTypedIRManualFreshResultSource(p *IRProgram,d *typedIRManualDecl,
	results []typedIRManualResultMode)(*typedIRManualFreshResultSourceProof,error){
	if p==nil||d==nil||d.program!=p||d.pkg==nil||d.origin==nil||d.origin.Pkg()==nil||d.decl==nil||d.signature==nil||
		d.receiver!=nil||d.spec.ReceiverType!=""||d.spec.ReceiverMode!=""||
		d.spec.Package!=d.origin.Pkg().Path()||d.spec.Function!=d.origin.Name()||
		d.origin.Type()!=d.signature{return nil,fmt.Errorf("missing actual receiverless fresh-result manual declaration")}
	_,ds,err:=typedIRManualFreshResultSpan(p,d,d.decl);if err!=nil{return nil,err}
	if d.decl.Body==nil{return nil,fmt.Errorf("missing actual original fresh-result body")}
	_,bs,err:=typedIRManualFreshResultSpan(p,d,d.decl.Body);if err!=nil{return nil,err}
	r,err:=typedIRManualFreshResultCheckedBody(d.pkg,d.origin,d.decl,d.spec.Args,results)
	if err!=nil{return nil,err}
	r.program,r.declaration,r.file=p,d,d.file
	r.goFile,r.goSHA,r.declarationSHA,r.bodySHA=d.spec.GoFile,d.spec.GoSHA256,ds,bs
	for _,row:=range r.returns{
		for _,node:=range []ast.Node{row.statement,row.statement.Results[0],row.statement.Results[1]}{
			if _,_,err:=typedIRManualFreshResultSpan(p,d,node);err!=nil{return nil,err}
		}
		if row.allocation!=nil{if _,_,err:=typedIRManualFreshResultSpan(p,d,row.allocation);err!=nil{return nil,err}}
	}
	return r,nil
}

func(r *typedIRManualFreshResultSourceProof)revalidate()error{
	if r==nil||r.program==nil||r.declaration==nil{return fmt.Errorf("missing actual fresh-result ownership source")}
	now,err:=prepareTypedIRManualFreshResultSource(r.program,r.declaration,r.results)
	if err!=nil{return err}
	if !reflect.DeepEqual(now,r){return fmt.Errorf("different actual original fresh-result ownership source")}
	return nil
}

func(r *typedIRManualFreshResultSourceProof)receipt()(typedIRManualFreshResultReceipt,error){
	var out typedIRManualFreshResultReceipt
	if err:=r.revalidate();err!=nil{return out,err}
	p,d:=r.program,r.declaration
	out=typedIRManualFreshResultReceipt{ID:"go.func/v1:"+r.pkg.Type.Path()+"#"+r.origin.Name(),
		GoFile:r.goFile,GoSHA256:r.goSHA,DeclarationSHA256:r.declarationSHA,BodySHA256:r.bodySHA,
		CheckedResultSemanticsSHA256:r.checkedSemanticsSHA,
		ResultModes:append([]typedIRManualResultMode(nil),r.results...),FreshTextError:r.newOrigin!=nil,
		Returns:[]typedIRManualFreshResultReturnReceipt{}}
	for _,row:=range r.returns{
		ret,_,err:=typedIRManualFreshResultSpan(p,d,row.statement);if err!=nil{return typedIRManualFreshResultReceipt{},err}
		bs,_,err:=typedIRManualFreshResultSpan(p,d,row.statement.Results[0]);if err!=nil{return typedIRManualFreshResultReceipt{},err}
		es,_,err:=typedIRManualFreshResultSpan(p,d,row.statement.Results[1]);if err!=nil{return typedIRManualFreshResultReceipt{},err}
		x:=typedIRManualFreshResultReturnReceipt{Return:ret,Bytes:bs,BytesRole:row.byteRole,Error:es,ErrorRole:row.errorRole}
		if row.allocation!=nil{
			as,_,err:=typedIRManualFreshResultSpan(p,d,row.allocation);if err!=nil{return typedIRManualFreshResultReceipt{},err}
			x.Allocation=&as
		}
		out.Returns=append(out.Returns,x)
	}
	return out,nil
}
