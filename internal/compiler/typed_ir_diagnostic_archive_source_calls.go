package compiler

// Static call-site observations from the disposable fully checked
// diagnostic source graph. These are not expanded IR/reachability claims.
// Interface dispatch, closures and function values remain unresolved.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
)

type typedIRArchiveDiagnosticSourceCall struct {
	Owner string `json:"owner"`
	Kind string `json:"kind"`
	Invocation string `json:"invocation"`
	Target string `json:"target,omitempty"` // exact source declaration only
	Package string `json:"target_package,omitempty"`
	Name string `json:"target_name,omitempty"`
	Receiver string `json:"receiver,omitempty"` // checked display, not ABI
	Selection []int `json:"selection,omitempty"`
	Indirect bool `json:"selection_indirect,omitempty"`
	Generic bool `json:"generic,omitempty"`
	ClosureDepth int `json:"closure_depth,omitempty"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"go_start"`
	End int `json:"go_end"`
	SHA256 string `json:"call_sha256"`
}
type typedIRArchiveDiagnosticSourceCalls struct {
	Schema string `json:"schema"`
	Complete bool `json:"complete"` // syntactic calls in checked function/method bodies and package var initializers; not dynamic or runtime reachability
	Failure string `json:"failure,omitempty"`
	Sites []typedIRArchiveDiagnosticSourceCall `json:"sites"`
}

func typedIRArchiveDiagnosticCallObject(info *types.Info, expr ast.Expr)(types.Object,*types.Selection,bool,string){
	if info==nil||expr==nil{return nil,nil,false,"unresolved"}
	x:=ast.Unparen(expr)
	if tv,ok:=info.Types[x];ok&&tv.IsType(){return nil,nil,false,"conversion"}
	var indexed bool
	switch i:=x.(type){
	case *ast.IndexExpr:x=ast.Unparen(i.X);indexed=true
	case *ast.IndexListExpr:x=ast.Unparen(i.X);indexed=true
	}
	var name *ast.Ident
	var sel *types.Selection
	switch e:=x.(type){
	case *ast.Ident:name=e
	case *ast.SelectorExpr:name=e.Sel;sel=info.Selections[e]
	case *ast.FuncLit:return nil,nil,false,"closure"
	default:return nil,nil,false,"indirect"
	}
	if name==nil{return nil,nil,false,"unresolved"}
	_,generic:=info.Instances[name]
	if indexed&&!generic{return nil,nil,false,"indirect"}
	obj:=info.Uses[name]
	if sel!=nil{
		if sel.Obj()!=obj{
			a,aok:=sel.Obj().(*types.Func);b,bok:=obj.(*types.Func)
			if !aok||!bok||a.Origin()!=b.Origin(){return nil,nil,false,"unresolved"}
			obj=a
		}
		if sel.Kind()!=types.MethodVal&&sel.Kind()!=types.MethodExpr{return obj,sel,generic,"indirect"}
		recv:=types.Unalias(sel.Recv())
		if _,ok:=recv.(*types.TypeParam);ok{return obj,sel,generic,"dynamic_interface"}
		if _,ok:=recv.Underlying().(*types.Interface);ok{return obj,sel,generic,"dynamic_interface"}
		fn,ok:=obj.(*types.Func);if !ok{return nil,nil,false,"unresolved"}
		if sig,ok:=fn.Type().(*types.Signature);ok&&sig.Recv()!=nil{
			if _,ok:=types.Unalias(sig.Recv().Type()).Underlying().(*types.Interface);ok{return obj,sel,generic,"dynamic_interface"}
		}
		return obj,sel,generic,"direct_method"
	}
	switch obj.(type){
	case *types.Func:return obj,nil,generic,"direct_function"
	case *types.Builtin:return obj,nil,false,"builtin"
	case *types.Var:return obj,nil,false,"indirect"
	default:return obj,nil,generic,"unresolved"
	}
}

func typedIRArchiveDiagnosticCallSites(l *typedIRLoader, entries map[string]*typedIRArchiveDiagnosticSourcePackage,
	physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,main string)(out *typedIRArchiveDiagnosticSourceCalls){
	out=&typedIRArchiveDiagnosticSourceCalls{Schema:"go2rust-archive-diagnostic-source-calls/v1",Sites:[]typedIRArchiveDiagnosticSourceCall{}}
	// No incomplete site list is reported as complete. Source roster
	// statuses remain authoritative separately.
	fail:=func(reason string)*typedIRArchiveDiagnosticSourceCalls{
		return &typedIRArchiveDiagnosticSourceCalls{Schema:out.Schema,Failure:reason,Sites:[]typedIRArchiveDiagnosticSourceCall{}}
	}
	if l==nil||l.c==nil||l.c.fs==nil{return fail("missing exact checked source call input")}
	targets:=map[*types.Func]string{}
	owners:=map[*ast.FuncDecl]string{}
	names:=make([]string,0,len(entries))
	for name:=range entries{names=append(names,name)}
	sort.Strings(names)
	for _,name:=range names{
		item:=entries[name]
		if item==nil||item.Status!="source_typechecked"{return fail("unavailable selected source package call inventory")}
		p:=l.c.pkgs[name]
		if p==nil||p.Type==nil||p.Info==nil||p.State!=2{return fail("different actual checked call owner")}
		expected:=map[string]bool{}
		for _,row:=range item.Declarations{if expected[row.ID]{return fail("duplicate checked source declaration call owner")};expected[row.ID]=true}
		for _,f:=range p.Files{for _,node:=range f.Decls{
			d,ok:=node.(*ast.FuncDecl);if !ok{continue}
			row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,p,f,physical[name][f],d,main)
			if err!=nil||!expected[row.ID]{return fail("different actual checked declaration call owner")}
			origin,ok:=p.Info.Defs[d.Name].(*types.Func)
			if !ok||origin==nil||targets[origin]!=""||owners[d]!=""{return fail("different actual declaration origin")}
			targets[origin]=row.ID;owners[d]=row.ID;delete(expected,row.ID)
		}}
		if len(expected)!=0{return fail("incomplete exact checked declarations for call inventory")}
	}
	seen:=map[string]bool{}
	for _,name:=range names{
		p:=l.c.pkgs[name]
		for _,f:=range p.Files{
			raw,ok:=physical[name][f]
			tf:=l.c.fs.File(f.Pos())
			if !ok||tf==nil||tf.Size()!=len(raw.raw){return fail("different physical checked call file")}
			parents:=typedIRDiagnosticParents(f)
			fileSHA:=externalSHA(raw.raw)
			var problem string
			scan:=func(owner string,root ast.Node){
				if owner==""||root==nil{problem="missing exact checked source call owner";return}
				ast.Inspect(root,func(n ast.Node)bool{
					if problem!=""||n==nil{return false}
					call,ok:=n.(*ast.CallExpr);if !ok{return true}
					if parents.ambiguous[call]||call.End()<=call.Pos()||l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{
						problem="different physical checked source call";return false
					}
					lo,hi:=int(call.Pos())-tf.Base(),int(call.End())-tf.Base()
					if lo<0||hi<=lo||hi>len(raw.raw){problem="invalid checked source call extent";return false}
					key:=fmt.Sprintf("%s:%d:%d",raw.logical,lo,hi)
					if seen[key]{problem="duplicate physical checked source call";return false};seen[key]=true
					obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(p.Info,call.Fun)
					row:=typedIRArchiveDiagnosticSourceCall{Owner:owner,Kind:kind,Invocation:"call",Generic:generic,
						GoFile:raw.logical,GoSHA256:fileSHA,Start:lo,End:hi,SHA256:externalSHA(raw.raw[lo:hi])}
					switch x:=parents.parent[call].(type){
					case *ast.GoStmt:if x.Call==call{row.Invocation="go"}
					case *ast.DeferStmt:if x.Call==call{row.Invocation="defer"}
					}
					reached:=ast.Node(call)==root
					for parent:=parents.parent[call];!reached&&parent!=nil;parent=parents.parent[parent]{
						if _,ok:=parent.(*ast.FuncLit);ok{row.ClosureDepth++}
						if parent==root{reached=true}
					}
					if !reached{problem="different exact checked source call owner ancestry";return false}
					if sel!=nil{
						row.Receiver=typedIRDiagnosticTypeDisplay(sel.Recv())
						row.Selection=append([]int(nil),sel.Index()...);row.Indirect=sel.Indirect()
					}
					if obj!=nil{
						if obj.Pkg()!=nil{row.Package=obj.Pkg().Path()};row.Name=obj.Name()
					}
					if kind=="direct_method"||kind=="direct_function"{
						fn,ok:=obj.(*types.Func)
						if !ok||fn.Origin()==nil||fn.Pkg()==nil{problem="different actual checked callable origin";return false}
						if id:=targets[fn.Origin()];id!=""{row.Target=id}else if entries[fn.Pkg().Path()]!=nil{
							problem="checked source direct call missing exact declaration origin";return false
						}else{row.Kind="opaque_callable"}
					}
					out.Sites=append(out.Sites,row)
					return true
				})
			}
			for _,node:=range f.Decls{
				switch d:=node.(type){
				case *ast.FuncDecl:
					if d.Body!=nil{scan(owners[d],d.Body)}
				case *ast.GenDecl:
					if d.Tok!=token.VAR{continue}
					for _,spec:=range d.Specs{
						v,ok:=spec.(*ast.ValueSpec);if !ok{problem="different original global initializer";break}
						// Physical variable specification, not a fake
						// callable ID or inferred runtime initialization.
						id:=fmt.Sprintf("go.source-region/v1:%s#%s:%d",name,raw.logical,int(v.Pos())-tf.Base())
						for _,value:=range v.Values{scan(id,value)}
					}
				}
				if problem!=""{return fail(problem)}
			}
		}
	}
	sort.Slice(out.Sites,func(i,j int)bool{
		a,b:=out.Sites[i],out.Sites[j]
		if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile}
		if a.Start!=b.Start{return a.Start<b.Start}
		return a.End<b.End
	})
	out.Complete=true
	return out
}
