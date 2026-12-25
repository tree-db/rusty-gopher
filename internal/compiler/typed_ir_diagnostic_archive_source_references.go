package compiler

// Source-only global and callable-value references supplement physical
// CallExpr and startup-root observations. They are not a proof of
// reachable execution, alias effects, absence of writes, or a manual/
// foreign admission. "read" means syntax only; an implicitly addressed method receiver or
// an alias can mutate during the same call. No absence of writes follows.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
)

type typedIRArchiveDiagnosticGlobalDeclaration struct {
	ID string `json:"id"`
	Package string `json:"package"`
	Name string `json:"name"`
	Type string `json:"checked_type"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"go_start"`
	End int `json:"go_end"`
	SHA256 string `json:"declaration_sha256"`
}
type typedIRArchiveDiagnosticSourceReference struct{
	Owner string `json:"owner"`
	Kind string `json:"kind"`
	Access string `json:"syntactic_access,omitempty"`
	Target string `json:"target,omitempty"` // exact selected source declaration only
	Package string `json:"target_package,omitempty"`
	Name string `json:"target_name,omitempty"`
	Receiver string `json:"receiver,omitempty"`
	Selection []int `json:"selection,omitempty"`
	Generic bool `json:"generic,omitempty"`
	ClosureDepth int `json:"closure_depth,omitempty"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"go_start"`
	End int `json:"go_end"`
	SHA256 string `json:"reference_sha256"`
}
type typedIRArchiveDiagnosticSourceReferences struct{
	Schema string `json:"schema"`
	Complete bool `json:"complete"` // exact selected body/VAR syntactic refs, not effect/escape census
	Failure string `json:"failure,omitempty"`
	Globals []typedIRArchiveDiagnosticGlobalDeclaration `json:"global_declarations"`
	Sites []typedIRArchiveDiagnosticSourceReference `json:"sites"`
}

func typedIRArchiveDiagnosticGlobalID(v *types.Var)string{
	if v==nil||v.Pkg()==nil||v.Pkg().Path()==""||v.Name()=="_"||
		v.Parent()!=v.Pkg().Scope()||v.Pkg().Scope().Lookup(v.Name())!=v||!token.IsIdentifier(v.Name()){return ""}
	return "go.global/v1:"+v.Pkg().Path()+"#"+v.Name()
}

// Starting at the actual checked identifier/qualified selector, classify
// only the original syntactic place path. An index or selector mutation
// may affect reachable storage; it is not a direct global-variable store.
func typedIRArchiveDiagnosticGlobalAccess(expr ast.Expr,parents typedIRDiagnosticSourceParents)string{
	node:=ast.Node(expr);derived:=false
	for {
		parent:=parents.parent[node]
		switch x:=parent.(type){
		case *ast.ParenExpr:if x.X==node{node=x;continue}
		case *ast.SelectorExpr:if x.X==node{node=x;derived=true;continue}
		case *ast.IndexExpr:if x.X==node{node=x;derived=true;continue}
		case *ast.SliceExpr:if x.X==node{node=x;derived=true;continue}
		case *ast.StarExpr:if x.X==node{node=x;derived=true;continue}
		case *ast.UnaryExpr:
			if x.X==node&&x.Op==token.AND{if derived{return "address_derived"};return "address"}
		case *ast.AssignStmt:
			for _,lhs:=range x.Lhs{if lhs==node{
				access:="write";if x.Tok!=token.ASSIGN&&x.Tok!=token.DEFINE{access="read_write"}
				if derived{access+="_derived"};return access
			}}
		case *ast.IncDecStmt:
			if x.X==node{if derived{return "read_write_derived"};return "read_write"}
		case *ast.RangeStmt:
			if x.Tok==token.ASSIGN&&(x.Key==node||x.Value==node){if derived{return "write_derived"};return "write"}
		}
		return "read"
	}
}

func typedIRArchiveDiagnosticReferenceExpr(id *ast.Ident,info *types.Info,parents typedIRDiagnosticSourceParents)ast.Expr{
	var expr ast.Expr=id
	if sel,ok:=parents.parent[id].(*ast.SelectorExpr);ok&&sel.Sel==id{expr=sel}
	if _,generic:=info.Instances[id];generic{
		switch x:=parents.parent[expr].(type){
		case *ast.IndexExpr:if x.X==expr{expr=x}
		case *ast.IndexListExpr:if x.X==expr{expr=x}
		}
	}
	return expr
}

// Recognize the actual checked call operand already retained by the
// CallExpr report, including parentheses and checked generic instance.
func typedIRArchiveDiagnosticReferenceIsCall(expr ast.Expr,id *ast.Ident,info *types.Info,parents typedIRDiagnosticSourceParents)bool{
	node:=ast.Node(expr)
	_,generic:=info.Instances[id]
	for {
		switch x:=parents.parent[node].(type){
		case *ast.ParenExpr:if x.X==node{node=x;continue}
		case *ast.IndexExpr:if generic&&x.X==node{node=x;continue}
		case *ast.IndexListExpr:if generic&&x.X==node{node=x;continue}
		case *ast.CallExpr:return x.Fun==node
		}
		return false
	}
}

func typedIRArchiveDiagnosticReferenceCensus(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
	physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,main string)*typedIRArchiveDiagnosticSourceReferences{
	schema:="go2rust-archive-diagnostic-source-references/v1"
	fail:=func(reason string)*typedIRArchiveDiagnosticSourceReferences{
		return &typedIRArchiveDiagnosticSourceReferences{Schema:schema,Failure:reason,Globals:[]typedIRArchiveDiagnosticGlobalDeclaration{},Sites:[]typedIRArchiveDiagnosticSourceReference{}}
	}
	out:=&typedIRArchiveDiagnosticSourceReferences{Schema:schema,Globals:[]typedIRArchiveDiagnosticGlobalDeclaration{},Sites:[]typedIRArchiveDiagnosticSourceReference{}}
	if l==nil||l.c==nil||l.c.fs==nil{return fail("missing exact checked reference input")}
	paths:=make([]string,0,len(entries));for path:=range entries{paths=append(paths,path)};sort.Strings(paths)
	globals:=map[*types.Var]string{}
	globalIDs:=map[string]bool{}
	functions:=map[*types.Func]string{}
	owners:=map[*ast.FuncDecl]string{}
	for _,path:=range paths{
		item:=entries[path];pkg:=l.c.pkgs[path]
		if item==nil||item.Status!="source_typechecked"||pkg==nil||pkg.Info==nil||pkg.Type==nil||pkg.State!=2{return fail("unavailable exact checked source reference roster")}
		decls:=map[string]bool{};for _,d:=range item.Declarations{if decls[d.ID]{return fail("duplicate source declaration")};decls[d.ID]=true}
		for _,file:=range pkg.Files{
			raw,ok:=physical[path][file];tf:=l.c.fs.File(file.Pos())
			if !ok||tf==nil||tf.Size()!=len(raw.raw){return fail("different original source reference file")}
			fileSHA:=externalSHA(raw.raw)
			for _,node:=range file.Decls{
				switch d:=node.(type){
				case *ast.FuncDecl:
					row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,pkg,file,raw,d,main)
					if err!=nil||!decls[row.ID]{return fail("different checked callable reference declaration")}
					fn,ok:=pkg.Info.Defs[d.Name].(*types.Func)
					if !ok||functions[fn]!=""||owners[d]!=""{return fail("different checked original function reference identity")}
					functions[fn]=row.ID;owners[d]=row.ID;delete(decls,row.ID)
				case *ast.GenDecl:
					if d.Tok!=token.VAR{continue}
					for _,spec:=range d.Specs{
						v,ok:=spec.(*ast.ValueSpec);if !ok{return fail("different original global source declaration")}
						lo,hi:=int(v.Pos())-tf.Base(),int(v.End())-tf.Base()
						if lo<0||hi<=lo||hi>len(raw.raw){return fail("invalid physical global declaration extent")}
						for _,name:=range v.Names{
							if name.Name=="_"{continue}
							obj,ok:=pkg.Info.Defs[name].(*types.Var)
							if !ok||obj.Pkg()!=pkg.Type||obj.Pos()!=name.Pos(){return fail("different exact checked global object")}
							id:=typedIRArchiveDiagnosticGlobalID(obj)
							if id==""||globalIDs[id]||globals[obj]!=""{return fail("duplicate or invalid canonical source global identity")}
							globalIDs[id]=true;globals[obj]=id
							out.Globals=append(out.Globals,typedIRArchiveDiagnosticGlobalDeclaration{id,path,obj.Name(),typedIRDiagnosticTypeDisplay(obj.Type()),raw.logical,fileSHA,lo,hi,externalSHA(raw.raw[lo:hi])})
						}
					}
				}
			}
		}
		if len(decls)!=0{return fail("incomplete exact callable declaration reference roster")}
	}
	seen:=map[string]bool{}
	for _,path:=range paths{
		pkg:=l.c.pkgs[path]
		for _,file:=range pkg.Files{
			raw:=physical[path][file];tf:=l.c.fs.File(file.Pos());fileSHA:=externalSHA(raw.raw)
			parents:=typedIRDiagnosticParents(file)
			var problem string
			scan:=func(owner string,root ast.Node){
				if owner==""||root==nil{problem="missing checked source reference owner";return}
				ast.Inspect(root,func(n ast.Node)bool{
					if n==nil||problem!=""{return false}
					id,ok:=n.(*ast.Ident);if !ok{return true}
					obj:=pkg.Info.Uses[id];if obj==nil{return true}
					expr:=typedIRArchiveDiagnosticReferenceExpr(id,pkg.Info,parents)
					row:=typedIRArchiveDiagnosticSourceReference{Owner:owner,GoFile:raw.logical,GoSHA256:fileSHA}
					switch v:=obj.(type){
					case *types.Var:
						if typedIRArchiveDiagnosticGlobalID(v)==""{return true}
						row.Kind="global";row.Target=globals[v]
						if row.Target==""{
							if entries[v.Pkg().Path()]!=nil{problem="missing exact selected source global reference";return false}
							row.Kind="opaque_global"
						}
						row.Package,row.Name=v.Pkg().Path(),v.Name()
						row.Access=typedIRArchiveDiagnosticGlobalAccess(expr,parents)
					case *types.Func:
						if typedIRArchiveDiagnosticReferenceIsCall(expr,id,pkg.Info,parents){return true}
						actual,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(pkg.Info,expr)
						fn,ok:=actual.(*types.Func)
						if !ok||fn.Origin()!=v.Origin(){problem="different checked callable-value object";return false}
						row.Generic=generic
						row.Name=fn.Name();if fn.Pkg()!=nil{row.Package=fn.Pkg().Path()}
						if sel!=nil{
							row.Receiver=typedIRDiagnosticTypeDisplay(sel.Recv())
							row.Selection=append([]int(nil),sel.Index()...)
						}
						switch kind{
						case "dynamic_interface":row.Kind="dynamic_interface_reference"
						case "direct_function","direct_method":
							row.Target=functions[fn.Origin()]
							if row.Target==""{
								if fn.Pkg()==nil{row.Kind="unresolved_callable_reference";break}
								if entries[fn.Pkg().Path()]!=nil{problem="missing exact selected source function-value reference";return false}
								row.Kind="opaque_callable_reference"
							}else if sel==nil{row.Kind="function_value"}else if sel.Kind()==types.MethodExpr{row.Kind="method_expression"}else{row.Kind="method_value"}
						default:row.Kind="unresolved_callable_reference"
						}
					default:return true
					}
					if parents.ambiguous[id]||parents.ambiguous[expr]||l.c.fs.File(expr.Pos())!=tf||l.c.fs.File(expr.End())!=tf{problem="different physical checked reference";return false}
					lo,hi:=int(expr.Pos())-tf.Base(),int(expr.End())-tf.Base()
					if lo<0||hi<=lo||hi>len(raw.raw){problem="invalid checked reference extent";return false}
					key:=fmt.Sprintf("%s:%d:%d",raw.logical,lo,hi)
					if seen[key]{problem="duplicate exact checked source reference";return false};seen[key]=true
					row.Start,row.End,row.SHA256=lo,hi,externalSHA(raw.raw[lo:hi])
					reached:=ast.Node(expr)==root
					for parent:=parents.parent[expr];!reached&&parent!=nil;parent=parents.parent[parent]{
						if _,ok:=parent.(*ast.FuncLit);ok{row.ClosureDepth++}
						if parent==root{reached=true}
					}
					if !reached{problem="different exact checked source reference ancestry";return false}
					out.Sites=append(out.Sites,row);return true
				})
			}
			for _,node:=range file.Decls{
				switch d:=node.(type){
				case *ast.FuncDecl:if d.Body!=nil{scan(owners[d],d.Body)}
				case *ast.GenDecl:
					if d.Tok!=token.VAR{continue}
					for _,s:=range d.Specs{
						v,ok:=s.(*ast.ValueSpec);if !ok{problem="different original global reference value";break}
						owner:=fmt.Sprintf("go.source-region/v1:%s#%s:%d",path,raw.logical,int(v.Pos())-tf.Base())
						for _,value:=range v.Values{scan(owner,value)}
					}
				}
				if problem!=""{return fail(problem)}
			}
		}
	}
	sort.Slice(out.Globals,func(i,j int)bool{return out.Globals[i].ID<out.Globals[j].ID})
	sort.Slice(out.Sites,func(i,j int)bool{
		a,b:=out.Sites[i],out.Sites[j]
		if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile}
		if a.Start!=b.Start{return a.Start<b.Start};return a.End<b.End
	})
	out.Complete=true;return out
}
