package compiler

// Diagnostic-only original startup roots. This report is derived from
// the actual checked source objects and the separately authenticated
// native package order. It does not prove emitted startup ownership,
// function reachability, native/foreign behavior, or manual admission.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type typedIRArchiveDiagnosticInitVar struct {
	Name string `json:"name"`
	Type string `json:"checked_type"`
	GoStart int `json:"go_start"`
	GoEnd int `json:"go_end"`
}
type typedIRArchiveDiagnosticInitRoot struct {
	Index int `json:"index"`
	Owner string `json:"owner"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"go_start"`
	End int `json:"go_end"`
	SHA256 string `json:"root_sha256"`
	RHSIsCheckerConstant bool `json:"rhs_is_checked_constant"` // actual Go checker Value, not inert/omission grant
	RHSIsCheckedTextErrorConstructor bool `json:"rhs_is_checked_text_error_constructor"` // exact source shape only, no provider/effect proof
	LHS []typedIRArchiveDiagnosticInitVar `json:"lhs"`
}
type typedIRArchiveDiagnosticInitPackage struct {
	Package string `json:"package"`
	Index int `json:"index"`
	Status string `json:"status"`
	Initializers []typedIRArchiveDiagnosticInitRoot `json:"variable_initializers"`
	InitFunctions []string `json:"explicit_init_functions"`
}
type typedIRArchiveDiagnosticStartupRoots struct {
	Schema string `json:"schema"`
	Complete bool `json:"complete"`
	Failure string `json:"failure,omitempty"`
	Entry string `json:"command_entry,omitempty"`
	RuntimeOrder []string `json:"runtime_order"`
	MainOrder []string `json:"main_order"`
	Packages []typedIRArchiveDiagnosticInitPackage `json:"packages"`
	VariableInitializers int `json:"variable_initializer_count"`
	CheckerConstantInitializers int `json:"checker_constant_initializer_count"`
	CheckedTextErrorInitializers int `json:"checked_text_error_initializer_count"`
	ExplicitInitFunctions int `json:"explicit_init_function_count"`
}
type typedIRArchiveDiagnosticInitSource struct {
	file *ast.File
	value *ast.ValueSpec
	vars []*ast.Ident
}

// The existing ordinary generated resource startup can retain exact
// source-defined error identities. Record only the same checked source
// constructor shape here; no final stock/IR authority exists in this
// diagnostic scratch graph, and no observer/effect/omission is inferred.
func typedIRArchiveDiagnosticCheckedTextErrorRoot(l *typedIRLoader,p *Package,init *types.Initializer) bool {
	if l==nil||l.c==nil||l.c.pkgs["errors"]!=nil||p==nil||p.Type==nil||p.Info==nil||
		init==nil||init.Rhs==nil||len(init.Lhs)!=1||init.Lhs[0]==nil{return false}
	errorType:=types.Universe.Lookup("error").Type()
	if !types.Identical(init.Lhs[0].Type(),errorType){return false}
	call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
	if !ok||call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
	callType:=p.Info.TypeOf(call)
	if callType==nil||!types.Identical(callType,errorType){return false}
	var imported *types.Package
	for _,pkg:=range p.Type.Imports(){
		if pkg==nil{return false}
		if pkg.Path()!="errors"{continue}
		if imported!=nil||pkg.Name()!="errors"||!pkg.Complete(){return false}
		imported=pkg
	}
	if imported==nil{return false}
	ctor,ok:=imported.Scope().Lookup("New").(*types.Func)
	if !ok||ctor==nil||ctor.Origin()!=ctor||ctor.Pkg()!=imported||ctor.Parent()!=imported.Scope(){return false}
	sig,_:=ctor.Type().(*types.Signature)
	if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{errorType}){return false}
	var obj types.Object
	switch fun:=ast.Unparen(call.Fun).(type){
	case *ast.Ident:obj=p.Info.Uses[fun]
	case *ast.SelectorExpr:
		if p.Info.Selections[fun]!=nil{return false}
		q,ok:=ast.Unparen(fun.X).(*ast.Ident);if !ok{return false}
		owner,ok:=p.Info.Uses[q].(*types.PkgName)
		if !ok||owner==nil||owner.Pkg()!=p.Type||owner.Imported()!=imported{return false}
		obj=p.Info.Uses[fun.Sel]
	}
	value:=p.Info.Types[ast.Unparen(call.Args[0])].Value
	return obj==ctor&&value!=nil&&value.Kind()==constant.String
}

// Preserve the actual checker assignment unit: n:n is one RHS per
// variable and n:1 is a single tuple-valued RHS with its entire LHS.
// Zero-valued declarations without an RHS are intentionally not
// listed as initialized expressions by the Go checker.
func typedIRArchiveDiagnosticPackageInitRoots(l *typedIRLoader,p *Package,
	item *typedIRArchiveDiagnosticSourcePackage,physical map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,
	main string)(typedIRArchiveDiagnosticInitPackage,string,error) {
	fail:=func()(typedIRArchiveDiagnosticInitPackage,string,error){
		return typedIRArchiveDiagnosticInitPackage{},"",fmt.Errorf("different exact checked source startup roots")
	}
	if l==nil||l.c==nil||l.c.fs==nil||p==nil||p.Type==nil||p.Info==nil||
		p.State!=2||item==nil||item.Status!="source_typechecked"||item.Package!=p.Type.Path()||
		l.c.pkgs[item.Package]!=p{return fail()}
	out:=typedIRArchiveDiagnosticInitPackage{Package:item.Package,Status:"source_startup_roots_checked",
		Initializers:[]typedIRArchiveDiagnosticInitRoot{},InitFunctions:[]string{}}
	roster:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
	for _,d:=range item.Declarations{if _,ok:=roster[d.ID];ok{return fail()};roster[d.ID]=d}
	expected:=map[ast.Expr]typedIRArchiveDiagnosticInitSource{}
	seenFiles:=map[*ast.File]bool{}
	entry:=""
	for _,f:=range p.Files{
		raw,ok:=physical[f];tf:=l.c.fs.File(f.Pos())
		if !ok||tf==nil||tf.Size()!=len(raw.raw)||seenFiles[f]{return fail()}
		seenFiles[f]=true
		for _,node:=range f.Decls{
			switch d:=node.(type){
			case *ast.GenDecl:
				if d.Tok!=token.VAR{continue}
				for _,spec:=range d.Specs{
					v,ok:=spec.(*ast.ValueSpec);if !ok||len(v.Names)==0{return fail()}
					if len(v.Values)==0{continue}
					if len(v.Values)!=len(v.Names)&&len(v.Values)!=1{return fail()}
					for i,rhs:=range v.Values{
						if rhs==nil||expected[rhs].file!=nil{return fail()}
						lhs:=v.Names
						if len(v.Values)==len(v.Names){lhs=v.Names[i:i+1]}
						expected[rhs]=typedIRArchiveDiagnosticInitSource{file:f,value:v,vars:lhs}
					}
				}
			case *ast.FuncDecl:
				if d.Recv!=nil||d.Name==nil||(d.Name.Name!="init"&&!(item.Package==main&&d.Name.Name=="main")){continue}
				row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,p,f,raw,d,main)
				if err!=nil||roster[row.ID]!=row||row.Status!="source_checked_unprobed"{return fail()}
				if d.Name.Name=="init"{
					if row.Role!="init"{return fail()}
					out.InitFunctions=append(out.InitFunctions,row.ID)
				}else{
					if row.Role!="entry"||entry!=""{return fail()}
					entry=row.ID
				}
			}
		}
	}
	if len(seenFiles)!=len(physical)||len(expected)!=len(p.Info.InitOrder){return fail()}
	for i,init:=range p.Info.InitOrder{
		if init==nil||init.Rhs==nil{return fail()}
		src,ok:=expected[init.Rhs]
		if !ok||len(src.vars)!=len(init.Lhs){return fail()}
		delete(expected,init.Rhs)
		file:=src.file
		raw:=physical[file];tf:=l.c.fs.File(file.Pos())
		lo,hi:=int(init.Rhs.Pos())-tf.Base(),int(init.Rhs.End())-tf.Base()
		ownerStart:=int(src.value.Pos())-tf.Base()
		if ownerStart<0||lo<ownerStart||hi<=lo||hi>len(raw.raw)||
			l.c.fs.File(init.Rhs.Pos())!=tf||l.c.fs.File(init.Rhs.End())!=tf{return fail()}
		row:=typedIRArchiveDiagnosticInitRoot{Index:i,Owner:fmt.Sprintf("go.source-region/v1:%s#%s:%d",item.Package,raw.logical,ownerStart),
			GoFile:raw.logical,GoSHA256:externalSHA(raw.raw),Start:lo,End:hi,SHA256:externalSHA(raw.raw[lo:hi]),
			RHSIsCheckerConstant:typedIRCheckerConstant(p,init.Rhs),
			RHSIsCheckedTextErrorConstructor:typedIRArchiveDiagnosticCheckedTextErrorRoot(l,p,init),
			LHS:[]typedIRArchiveDiagnosticInitVar{}}
		for j,v:=range init.Lhs{
			id:=src.vars[j];actual,ok:=p.Info.Defs[id].(*types.Var)
			if !ok||actual==nil||actual!=v||v.Pkg()!=p.Type||v.Name()!=id.Name||v.Pos()!=id.Pos()||
				!token.IsIdentifier(id.Name)||v.Type()==nil{return fail()}
			a,b:=int(id.Pos())-tf.Base(),int(id.End())-tf.Base()
			if a<ownerStart||b<=a||b>len(raw.raw)||string(raw.raw[a:b])!=id.Name{return fail()}
			row.LHS=append(row.LHS,typedIRArchiveDiagnosticInitVar{Name:v.Name(),Type:typedIRDiagnosticTypeDisplay(v.Type()),GoStart:a,GoEnd:b})
		}
		out.Initializers=append(out.Initializers,row)
	}
	if len(expected)!=0||((item.Package==main)!=(entry!="")){return fail()}
	return out,entry,nil
}

func typedIRArchiveDiagnosticStartupRootCensus(l *typedIRLoader,profile typedIRGoEnvironment,
	rows map[string]typedIRSelectedListPackage,direct map[string][]string,
	entries map[string]*typedIRArchiveDiagnosticSourcePackage,
	physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,main string)*typedIRArchiveDiagnosticStartupRoots {
	schema:="go2rust-archive-diagnostic-startup-roots/v1"
	fail:=func(reason string)*typedIRArchiveDiagnosticStartupRoots{
		return &typedIRArchiveDiagnosticStartupRoots{Schema:schema,Failure:reason,
			RuntimeOrder:[]string{},MainOrder:[]string{},Packages:[]typedIRArchiveDiagnosticInitPackage{}}
	}
	roots,err:=typedIRArchivedRuntimeRootPlan(rows,direct,main)
	if err!=nil{return fail(err.Error())}
	if err=typedIRAuthenticateArchivedRuntimeRoots(profile,rows,roots);err!=nil{return fail(err.Error())}
	out:=&typedIRArchiveDiagnosticStartupRoots{Schema:schema,RuntimeOrder:append([]string{},roots.RuntimeOrder...),
		MainOrder:append([]string{},roots.MainOrder...),Packages:[]typedIRArchiveDiagnosticInitPackage{}}
	seen:=map[string]bool{}
	for i,name:=range roots.EffectiveOrder{
		if seen[name]||rows[name].ImportPath!=name{return fail("different native effective source startup owner")}
		seen[name]=true
		item:=entries[name]
		if item==nil{
			if !rows[name].Standard||!rows[name].Goroot{return fail("missing selected source startup owner")}
			out.Packages=append(out.Packages,typedIRArchiveDiagnosticInitPackage{Package:name,Index:i,Status:"opaque_startup_unprobed",
				Initializers:[]typedIRArchiveDiagnosticInitRoot{},InitFunctions:[]string{}})
			continue
		}
		p:=l.c.pkgs[name]
		row,entry,e:=typedIRArchiveDiagnosticPackageInitRoots(l,p,item,physical[name],main)
		if e!=nil{return fail(e.Error()+": "+name)}
		if entry!=""{if out.Entry!=""{return fail("multiple original startup census command entries")};out.Entry=entry}
		row.Index=i
		out.Packages=append(out.Packages,row)
		out.VariableInitializers+=len(row.Initializers)
		for _,init:=range row.Initializers{
			if init.RHSIsCheckerConstant{out.CheckerConstantInitializers++}
			if init.RHSIsCheckedTextErrorConstructor{out.CheckedTextErrorInitializers++}
		}
		out.ExplicitInitFunctions+=len(row.InitFunctions)
	}
	for name:=range entries{if !seen[name]{return fail("unprojected selected source startup owner")}}
	if len(seen)!=len(rows)||out.Entry==""{return fail("incomplete original startup source census")}
	out.Complete=true
	return out
}
