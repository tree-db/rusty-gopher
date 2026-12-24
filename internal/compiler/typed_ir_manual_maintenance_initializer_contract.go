package compiler

// Maintenance metadata for the existing explicit local whole-value
// initializer ABI. The actual original checked InitOrder and final
// manual initializer invocation/store verifier remain authoritative.
// This helper neither chooses a manual row nor proves generated support.
import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"go/version"
	"sort"
	"strings"
)

type typedIRManualInitializerContractRow struct {
	ID                string `json:"id"`
	Package           string `json:"package"`
	Variable          string `json:"variable"`
	GoFile            string `json:"go_file"`
	GoSHA256          string `json:"go_sha256"`
	GoFileVersion     string `json:"go_file_version"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	RHSSHA256         string `json:"rhs_sha256"`
	BodySHA256        string `json:"body_sha256"`
	SignatureSHA256   string `json:"signature_sha256"`
	CheckedSemanticsSHA256 string `json:"checked_semantics_sha256,omitempty"`
	GoResult          string `json:"go_result"` // display only
	InitOrdinal       int    `json:"init_ordinal"` // current original checked order, not identity
}

type typedIRManualMaintenanceInitializerSource struct {
	pkg      *Package
	file     IRFileID
	variable *types.Var
	spec     *ast.ValueSpec
	init     *types.Initializer
	ordinal  int
	rhs      *ast.CallExpr
	literal  *ast.FuncLit
	result   types.Type
}

// Resolve only an actual selected original package variable and its
// original singleton initializer row; never locate an arbitrary
// initializer by an ordinal, source substring or display type.
func typedIRManualMaintenanceInitializerSourceForVar(p *IRProgram, variable *types.Var) (*typedIRManualMaintenanceInitializerSource, error) {
	fail := func() (*typedIRManualMaintenanceInitializerSource, error) {
		return nil, fmt.Errorf("unproved selected local maintenance initializer")
	}
	if p == nil || p.Compiler == nil || p.Compiler.fs == nil || variable == nil ||
		variable.Pkg() == nil || variable.IsField() || !token.IsIdentifier(variable.Name()) ||
		variable.Name() == "_" {
		return fail()
	}
	checkerPkg := variable.Pkg()
	path := checkerPkg.Path()
	if path == "" || strings.Contains(path, "#") ||
		variable.Parent() != checkerPkg.Scope() || checkerPkg.Scope().Lookup(variable.Name()) != variable {
		return fail()
	}
	pkgID := p.packageIDs[checkerPkg]
	pkg := p.SourcePackage(pkgID)
	if pkg == nil || pkg.Type != checkerPkg || pkg.Info == nil ||
		p.Packages[pkgID].ID != pkgID || p.Packages[pkgID].Path != path ||
		len(p.Packages[pkgID].Files) != len(pkg.Files) {
		return fail()
	}
	out := &typedIRManualMaintenanceInitializerSource{pkg: pkg, variable: variable, ordinal: -1}
	seen := map[IRFileID]bool{}
	for _, id := range p.Packages[pkgID].Files {
		if id == 0 || int(id) >= len(p.Files) || seen[id] {
			return fail()
		}
		seen[id] = true
		file := p.Files[id]
		if file.ID != id || file.Package != pkgID || file.AST == nil ||
			p.fileIDs[file.AST] != id {
			return fail()
		}
		inPackage := 0
		for _, source := range pkg.Files {
			if source == file.AST {
				inPackage++
			}
		}
		if inPackage != 1 {
			return fail()
		}
		for _, node := range file.AST.Decls {
			decl, ok := node.(*ast.GenDecl)
			if !ok || decl.Tok != token.VAR {
				continue
			}
			for _, node := range decl.Specs {
				vs, ok := node.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if pkg.Info.Defs[name] != variable {
						continue
					}
					if out.spec != nil || len(vs.Names) != 1 || len(vs.Values) != 1 ||
						name.Name != variable.Name() || name.Pos() != variable.Pos() ||
						file.Source == nil || !typedIRManualRelative(file.Path, ".go") ||
						strings.HasSuffix(file.Path, "_test.go") {
						return fail()
					}
					out.file, out.spec = id, vs
				}
			}
		}
	}
	if out.spec == nil {
		return fail()
	}
	order := pkg.Info.InitOrder
	actual := p.Packages[pkgID].InitOrder
	if len(order) == 0 || len(order) != len(actual) {
		return fail()
	}
	for j, item := range order {
		if item == nil || item != actual[j] || item.Rhs == nil {
			return fail()
		}
		for _, lhs := range item.Lhs {
			if lhs != variable {
				continue
			}
			if out.init != nil || len(item.Lhs) != 1 || item.Rhs != out.spec.Values[0] {
				return fail()
			}
			out.init, out.ordinal = item, j
		}
	}
	if out.init == nil || out.ordinal < 0 || p.SpanNode(out.init.Rhs).File != out.file {
		return fail()
	}
	if rhs, ok := ast.Unparen(out.init.Rhs).(*ast.CallExpr); ok &&
		len(rhs.Args) == 0 && !rhs.Ellipsis.IsValid() {
		out.rhs = rhs
	} else {
		return fail()
	}
	if literal, ok := ast.Unparen(out.rhs.Fun).(*ast.FuncLit); ok && literal.Body != nil {
		out.literal = literal
	} else {
		return fail()
	}
	sig, _ := pkg.Info.TypeOf(out.literal).(*types.Signature)
	if err := typedIRManualSignature(sig, []typedIRManualArgMode{}); err != nil {
		return nil, err
	}
	out.result = variable.Type()
	if sig.Results().Len() != 1 || pkg.Info.TypeOf(out.init.Rhs) == nil ||
		!types.Identical(sig.Results().At(0).Type(), out.result) ||
		!types.Identical(pkg.Info.TypeOf(out.init.Rhs), out.result) ||
		!typedIRManualInitializerLocalUses(pkg, out.literal) {
		return fail()
	}
	return out, nil
}

// The semantic witness is separate from the handwritten ABI. It records
// actual checker facts consulted by the retained original RHS, including
// compile-time values derived from other declarations. Source spelling or
// an unchanged file/owned-result hash cannot prove those facts unchanged.
// It deliberately does not grant any additional initializer syntax or
// runtime operation.
type typedIRManualInitializerSemanticTypes struct {
	source *typedIRManualMaintenanceInitializerSource
	active map[types.Type]int
	depth,visits int
}

func typedIRManualInitializerObjectName(obj types.Object) string {
	if obj == nil {
		return ""
	}
	if obj.Pkg() == nil || obj.Exported() {
		return obj.Name()
	}
	return obj.Pkg().Path() + "." + obj.Name()
}

func (s *typedIRManualInitializerSemanticTypes) typeShape(t types.Type) ([]any, error) {
	fail := func() ([]any, error) { return nil, fmt.Errorf("unproved checked initializer semantic type %T", t) }
	if t == nil {
		return fail()
	}
	t = types.Unalias(t)
	s.visits++
	if s.depth>=128||s.visits>100000{return nil,fmt.Errorf("checked initializer semantic type witness exceeds finite bound")}
	if prior, ok := s.active[t]; ok {
		// Only a recursion edge, not a checker pointer or an ephemeral
		// IR ID, enters the deterministic structural witness.
		return []any{"recursive", s.depth - prior}, nil
	}
	// An importer or generic substitution may materialize another
	// checker object for the same instantiated named type in a
	// recursion edge. Use actual Go identity, not allocation order.
	if named,ok:=t.(*types.Named);ok{
		prior:=-1
		for candidate,at:=range s.active{
			if other,ok:=candidate.(*types.Named);ok&&types.Identical(named,other)&&(prior<0||at<prior){prior=at}
		}
		if prior>=0{return []any{"recursive",s.depth-prior},nil}
	}
	s.active[t] = s.depth
	s.depth++
	defer func() { s.depth--; delete(s.active, t) }()
	one := func(x types.Type) ([]any, error) { return s.typeShape(x) }
	pair := func(kind string, a,b types.Type) ([]any,error) {
		x,err:=one(a);if err!=nil{return nil,err}
		y,err:=one(b);if err!=nil{return nil,err}
		return []any{kind,x,y},nil
	}
	list := func(n int, at func(int) types.Type) ([]any,error) {
		out:=make([]any,0,n)
		for j:=0;j<n;j++{shape,err:=one(at(j));if err!=nil{return nil,err};out=append(out,shape)}
		return out,nil
	}
	tuple := func(x *types.Tuple)([]any,error) {
		if x==nil{return []any{},nil}
		return list(x.Len(),func(j int)types.Type{return x.At(j).Type()})
	}
	params := func(x *types.TypeParamList)([]any,error) {
		if x==nil{return []any{},nil}
		return list(x.Len(),func(j int)types.Type{return x.At(j)})
	}
	switch x:=t.(type){
	case *types.Basic:
		if x.Kind()==types.Invalid{return fail()}
		return []any{"basic",types.Typ[x.Kind()].Name()},nil
	case *types.Named:
		obj:=x.Obj()
		if obj==nil||obj.IsAlias()||x.Origin().Obj()!=obj{return fail()}
		path,scope:="","universe"
		var offset int
		if obj.Pkg()==nil{
			if types.Universe.Lookup(obj.Name())!=obj{return fail()}
		}else{
			path=obj.Pkg().Path()
			if path==""{return fail()}
			scope="package"
			if obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{
				// A named type declared within the original RHS can
				// have the same spelling as another lexical local.
				// Anchor its actual checker definition relative to
				// the unchanged RHS, not the whole file position.
				if s.source==nil||s.source.init==nil||obj.Pkg()!=s.source.pkg.Type||
					!obj.Pos().IsValid()||obj.Pos()<s.source.init.Rhs.Pos()||obj.Pos()>=s.source.init.Rhs.End(){return fail()}
				scope="rhs_local"
				offset=int(obj.Pos()-s.source.init.Rhs.Pos())
			}
		}
		var args []any
		var err error
		if x.TypeArgs()!=nil{args,err=list(x.TypeArgs().Len(),x.TypeArgs().At)}else{args=[]any{}}
		if err!=nil{return nil,err}
		underlying,err:=one(x.Underlying());if err!=nil{return nil,err}
		// Method declarations matter to local interface assertions,
		// but method bodies are not inspected or claimed equivalent.
		methods:=make([]*types.Func,0,x.NumMethods())
		for j:=0;j<x.NumMethods();j++{methods=append(methods,x.Method(j))}
		sort.Slice(methods,func(i,j int)bool{return typedIRManualInitializerObjectName(methods[i])<typedIRManualInitializerObjectName(methods[j])})
		methodShapes:=make([]any,0,len(methods))
		for _,m:=range methods{
			if m==nil{return fail()}
			shape,err:=one(m.Type());if err!=nil{return nil,err}
			methodShapes=append(methodShapes,[]any{typedIRManualInitializerObjectName(m),shape})
		}
		typeParams,err:=params(x.TypeParams());if err!=nil{return nil,err}
		return []any{"named",path,scope,obj.Name(),offset,args,typeParams,underlying,methodShapes},nil
	case *types.Pointer:
		shape,err:=one(x.Elem());if err!=nil{return nil,err};return []any{"pointer",shape},nil
	case *types.Array:
		shape,err:=one(x.Elem());if err!=nil{return nil,err};return []any{"array",x.Len(),shape},nil
	case *types.Slice:
		shape,err:=one(x.Elem());if err!=nil{return nil,err};return []any{"slice",shape},nil
	case *types.Map:
		return pair("map",x.Key(),x.Elem())
	case *types.Chan:
		shape,err:=one(x.Elem());if err!=nil{return nil,err};return []any{"chan",int(x.Dir()),shape},nil
	case *types.Struct:
		fields:=make([]any,0,x.NumFields())
		for j:=0;j<x.NumFields();j++{
			field:=x.Field(j)
			shape,err:=one(field.Type());if err!=nil{return nil,err}
			fields=append(fields,[]any{typedIRManualInitializerObjectName(field),field.Embedded(),[]byte(x.Tag(j)),shape})
		}
		return []any{"struct",fields},nil
	case *types.Tuple:
		shape,err:=tuple(x);if err!=nil{return nil,err};return []any{"tuple",shape},nil
	case *types.Signature:
		var receiver []any
		var err error
		if x.Recv()!=nil{receiver,err=one(x.Recv().Type());if err!=nil{return nil,err}}
		ordinary,err:=tuple(x.Params());if err!=nil{return nil,err}
		results,err:=tuple(x.Results());if err!=nil{return nil,err}
		tp,err:=params(x.TypeParams());if err!=nil{return nil,err}
		rp,err:=params(x.RecvTypeParams());if err!=nil{return nil,err}
		return []any{"signature",receiver,ordinary,results,x.Variadic(),tp,rp},nil
	case *types.Interface:
		methods:=make([]any,0,x.NumMethods())
		for j:=0;j<x.NumMethods();j++{
			m:=x.Method(j)
			shape,err:=one(m.Type());if err!=nil{return nil,err}
			methods=append(methods,[]any{typedIRManualInitializerObjectName(m),shape})
		}
		embeds,err:=list(x.NumEmbeddeds(),x.EmbeddedType);if err!=nil{return nil,err}
		return []any{"interface",x.IsMethodSet(),x.IsComparable(),methods,embeds},nil
	case *types.TypeParam:
		if x.Obj()==nil{return fail()}
		shape,err:=one(x.Constraint());if err!=nil{return nil,err}
		return []any{"parameter",x.Obj().Name(),x.Index(),shape},nil
	case *types.Union:
		terms:=make([]any,0,x.Len())
		for j:=0;j<x.Len();j++{
			term:=x.Term(j);shape,err:=one(term.Type());if err!=nil{return nil,err}
			terms=append(terms,[]any{term.Tilde(),shape})
		}
		return []any{"union",terms},nil
	}
	return fail()
}

func typedIRManualInitializerSemanticBinding(source *typedIRManualMaintenanceInitializerSource,obj types.Object)([]any,error){
	if obj==nil{return nil,fmt.Errorf("missing actual checked initializer semantic binding")}
	if obj.Pkg()==nil{
		if types.Universe.Lookup(obj.Name())!=obj{return nil,fmt.Errorf("different actual initializer universe object")}
		return []any{"universe",obj.Name()},nil
	}
	path:=obj.Pkg().Path()
	if path==""{return nil,fmt.Errorf("different actual checked initializer object package")}
	if obj.Parent()==obj.Pkg().Scope()&&obj.Pkg().Scope().Lookup(obj.Name())==obj{
		return []any{"package",path,obj.Name()},nil
	}
	if obj.Pkg()!=source.pkg.Type||!obj.Pos().IsValid()||obj.Pos()<source.init.Rhs.Pos()||obj.Pos()>=source.init.Rhs.End(){
		return nil,fmt.Errorf("unproved actual initializer lexical semantic object")
	}
	return []any{"rhs_local",path,obj.Name(),int(obj.Pos()-source.init.Rhs.Pos())},nil
}

func typedIRManualInitializerSemanticConstant(v constant.Value) []any {
	value:=[]byte(v.ExactString())
	if v.Kind()==constant.String{value=[]byte(constant.StringVal(v))}
	return []any{int(v.Kind()),value}
}

func typedIRManualMaintenanceInitializerSemanticsSHA(p *IRProgram, source *typedIRManualMaintenanceInitializerSource)(string,error) {
	if p==nil||source==nil||source.pkg==nil||source.pkg.Info==nil||source.init==nil||source.init.Rhs==nil{
		return "",fmt.Errorf("missing actual checked initializer semantic source")
	}
	root:=source.init.Rhs
	span:=p.SpanNode(root)
	if span.File!=source.file||span.End<=span.Start{return "",fmt.Errorf("different actual initializer semantic source region")}
	info:=source.pkg.Info
	witness:=[]any{}
	var failure error
	ast.Inspect(root,func(n ast.Node)bool{
		if n==nil||failure!=nil{return false}
		expr,ok:=n.(ast.Expr)
		if !ok{return true}
		tv,typed:=info.Types[expr]
		var binding types.Object
		if id,ok:=expr.(*ast.Ident);ok{
			switch obj:=info.Uses[id].(type){
			case *types.TypeName:binding=obj
			case *types.Const:binding=obj
			}
		}
		if (!typed||tv.Value==nil&&!tv.IsType())&&binding==nil{return true}
		at:=p.SpanNode(expr)
		if at.File!=span.File||at.Start<span.Start||at.End>span.End||at.End<=at.Start{
			failure=fmt.Errorf("different actual checked initializer semantic expression region")
			return false
		}
		// The offset is relative to the pinned RHS, so an unrelated
		// earlier declaration/file position is not semantic staleness.
		builder:=typedIRManualInitializerSemanticTypes{source:source,active:map[types.Type]int{}}
		if typed&&(tv.Value!=nil||tv.IsType()){
			shape,err:=builder.typeShape(tv.Type)
			if err!=nil{failure=err;return false}
			row:=[]any{at.Start-span.Start,at.End-span.Start,shape}
			if tv.Value!=nil{
				if tv.Value.Kind()==constant.Unknown{failure=fmt.Errorf("unknown checked initializer constant value");return false}
				row=append(row,"constant",typedIRManualInitializerSemanticConstant(tv.Value))
			}else{row=append(row,"type")}
			witness=append(witness,row)
		}
		if binding!=nil{
			obj,err:=typedIRManualInitializerSemanticBinding(source,binding)
			if err!=nil{failure=err;return false}
			shape,err:=builder.typeShape(binding.Type())
			if err!=nil{failure=err;return false}
			row:=[]any{at.Start-span.Start,at.End-span.Start,shape,obj}
			if c,ok:=binding.(*types.Const);ok{
				// The checker's actual iota occurrence supplies the
				// contextual value, not the universe object's value.
				if c==types.Universe.Lookup("iota"){
					if !typed||tv.Value==nil||tv.Value.Kind()==constant.Unknown{failure=fmt.Errorf("missing actual initializer iota value");return false}
					row=append(row,"iota",typedIRManualInitializerSemanticConstant(tv.Value))
				}else{
					if c.Val()==nil||c.Val().Kind()==constant.Unknown{failure=fmt.Errorf("unknown checked initializer constant binding");return false}
					row=append(row,"constant_binding",typedIRManualInitializerSemanticConstant(c.Val()))
				}
			}else{row=append(row,"type_binding")}
			witness=append(witness,row)
		}
		return true
	})
	if failure!=nil{return "",failure}
	raw,err:=json.Marshal([]any{"go2rust.manual-initializer-checked-semantics/v1",witness})
	if err!=nil{return "",err}
	return typedIRManualDigest(raw),nil
}

func typedIRManualMaintenanceInitializerCheckedContract(p *IRProgram, source *typedIRManualMaintenanceInitializerSource) (typedIRManualInitializerContractRow, error) {
	// Only the checked one owned result crosses the current initializer
	// bridge. Use a different signature domain from a no-argument function.
	shape, err := typedIRManualMaintenanceType(source.result, false, map[types.Type]bool{})
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	raw, err := json.Marshal([]any{"go2rust.manual-initializer-contract/v1", shape})
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	declSHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.spec)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	rhsSHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.init.Rhs)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	bodySHA, err := typedIRManualMaintenanceRegionSHA(p, source.file, source.literal.Body)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	file := p.Files[source.file]
	// The exact checked language version is contextual evidence, not
	// inferred from source spelling or part of the stable variable ID.
	effective := source.pkg.Info.FileVersions[file.AST]
	if !version.IsValid(effective) {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("missing actual checked maintenance initializer file language version")
	}
	semanticSHA,err:=typedIRManualMaintenanceInitializerSemanticsSHA(p,source)
	if err!=nil{return typedIRManualInitializerContractRow{},err}
	path, name := source.pkg.Type.Path(), source.variable.Name()
	return typedIRManualInitializerContractRow{
		ID: "go.init-value/v1:" + path + "#" + name, Package: path, Variable: name,
		GoFile: file.Path, GoSHA256: typedIRManualDigest(file.Source), GoFileVersion: effective,
		DeclarationSHA256: declSHA, RHSSHA256: rhsSHA, BodySHA256: bodySHA,
		SignatureSHA256: typedIRManualDigest(raw), CheckedSemanticsSHA256: semanticSHA,
		GoResult: types.TypeString(source.result, func(q *types.Package) string {
			if q == nil {
				return ""
			}
			return q.Path()
		}),
		InitOrdinal: source.ordinal,
	}, nil
}

func typedIRManualMaintenanceContractForInitializer(p *IRProgram, variable *types.Var) (typedIRManualInitializerContractRow, error) {
	source, err := typedIRManualMaintenanceInitializerSourceForVar(p, variable)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	return typedIRManualMaintenanceInitializerCheckedContract(p, source)
}

func typedIRManualMaintenanceInitializerContract(d *typedIRManualInitializerDecl) (typedIRManualInitializerContractRow, error) {
	if d == nil || d.program == nil || d.variable == nil || d.result == nil {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("missing actual manual maintenance initializer")
	}
	source, err := typedIRManualMaintenanceInitializerSourceForVar(d.program, d.variable)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	if source.pkg != d.pkg || source.file != d.file || source.variable != d.variable ||
		source.init != d.init || source.ordinal != d.ordinal || source.rhs != d.rhs ||
		source.literal != d.literal || !types.Identical(source.result, d.result) {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("different actual manual maintenance initializer")
	}
	row, err := typedIRManualMaintenanceInitializerCheckedContract(d.program, source)
	if err != nil {
		return typedIRManualInitializerContractRow{}, err
	}
	if row.Package != d.spec.Package || row.Variable != d.spec.Variable ||
		row.GoFile != d.spec.GoFile || row.GoSHA256 != d.spec.GoSHA256 {
		return typedIRManualInitializerContractRow{}, fmt.Errorf("different pinned manual maintenance initializer source")
	}
	return row, nil
}
