package compiler

// Explicit ordinary resource-owned private layout source metadata.
// An original private TypeSpec may be physically inside an opaque
// resource's checked underlying layout without being an independent
// generated runtime type. Exact source ownership and full no-live
// original/actual IR/graph/dynamic census are both required. No source
// import, operation, initializer, callback, ordinary type emission
// or host provider is granted by a matching private type name.

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRManualOrdinaryOwnedTypeSpec struct{
	Type string `json:"type"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	TypeSHA256 string `json:"type_sha256"`
}
type typedIRManualOrdinaryOwnedType struct{
	spec typedIRManualOrdinaryOwnedTypeSpec
	object *types.TypeName
	named *types.Named
	file *ast.File
	decl *ast.GenDecl
	node *ast.TypeSpec
	start,end int
}
type typedIRManualOrdinaryOwnedTypes struct{
	compiler *Compiler
	ordinary *typedIRManualOrdinaryResourceInput
	source *typedIRManualLocalResourceSource
	specs []typedIRManualOrdinaryOwnedTypeSpec
	rows []*typedIRManualOrdinaryOwnedType
	types map[*types.Named]*typedIRManualOrdinaryOwnedType
	nodes map[ast.Node]bool
	verifiedProgram *IRProgram
	verifiedBindings *typedIRInstanceBindings
	verifiedPlanner *typedIRInterfacePlanner
}

func typedIRManualOrdinaryOwnedTypeReachable(source *typedIRManualLocalResourceSource)map[*types.Named]bool{
	out:=map[*types.Named]bool{}
	seen:=map[types.Type]bool{}
	var visit func(types.Type)
	visit=func(t types.Type){
		if t==nil{return}
		if tuple,ok:=t.(*types.Tuple);ok&&tuple==nil{return}
		t=types.Unalias(t)
		if seen[t]{return};seen[t]=true
		switch x:=t.(type){
		case *types.Named:
			// A foreign stock type's private layout cannot become
			// a local source-owned TypeSpec. Only actual checked
			// same-owner named declarations may continue this path.
			if x.Obj()==nil||x.Obj().Pkg()!=source.owner.Type{return}
			if x!=source.named&&x.Origin()==x&&!x.Obj().Exported()&&x.TypeArgs().Len()==0&&typedIRParamLen(x.TypeParams())==0{
				out[x]=true
			}
			for j:=0;j<x.TypeArgs().Len();j++{visit(x.TypeArgs().At(j))}
			visit(x.Underlying())
		case *types.Pointer:visit(x.Elem())
		case *types.Slice:visit(x.Elem())
		case *types.Array:visit(x.Elem())
		case *types.Map:visit(x.Key());visit(x.Elem())
		case *types.Chan:visit(x.Elem())
		case *types.Struct:for j:=0;j<x.NumFields();j++{visit(x.Field(j).Type())}
		case *types.Tuple:for j:=0;j<x.Len();j++{visit(x.At(j).Type())}
		case *types.Signature:
			if x.Recv()!=nil{visit(x.Recv().Type())}
			visit(x.Params());visit(x.Results())
		case *types.Interface:
			x.Complete()
			for j:=0;j<x.NumMethods();j++{visit(x.Method(j).Type())}
			for j:=0;j<x.NumEmbeddeds();j++{visit(x.EmbeddedType(j))}
		case *types.TypeParam:visit(x.Constraint())
		case *types.Union:for j:=0;j<x.Len();j++{visit(x.Term(j).Type())}
		}
	}
	visit(source.named)
	for _,m:=range source.ownedBodies{if m!=nil&&m.Signature!=nil{visit(m.Signature)}}
	return out
}

// The separately proved resource nominal is an exact opaque terminal.
// Ordinary code can pass *resource without thereby independently
// entering every private implementation type below that named layout.
// Other types are walked fully, including inferred composite/signature
// and method-set types; a direct owned named starts a positive result.
func(r *typedIRManualOrdinaryOwnedTypes) contains(t types.Type)bool{
	if r==nil||len(r.types)==0||r.source==nil||r.source.named==nil{return false}
	seen:=map[types.Type]bool{}
	var visit func(types.Type)bool
	visit=func(t types.Type)bool{
		if t==nil{return false}
		// Optional graph metadata may contain a typed nil *Signature
		// (as with a lexical/non-callable ref) or empty typed tuple.
		// Those have no source type to observe.
		switch x:=t.(type){
		case *types.Signature:if x==nil{return false}
		case *types.Tuple:if x==nil{return false}
		}
		t=types.Unalias(t)
		if types.Identical(t,r.source.named){return false}
		if x,ok:=t.(*types.Named);ok&&r.types[x]!=nil{return true}
		if seen[t]{return false};seen[t]=true
		switch x:=t.(type){
		case *types.Named:
			for j:=0;j<x.TypeArgs().Len();j++{if visit(x.TypeArgs().At(j)){return true}}
			return visit(x.Underlying())
		case *types.Pointer:return visit(x.Elem())
		case *types.Slice:return visit(x.Elem())
		case *types.Array:return visit(x.Elem())
		case *types.Map:return visit(x.Key())||visit(x.Elem())
		case *types.Chan:return visit(x.Elem())
		case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
		case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
		case *types.Signature:
			if x.Recv()!=nil&&visit(x.Recv().Type()){return true}
			return visit(x.Params())||visit(x.Results())
		case *types.Interface:
			x.Complete()
			for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}}
			for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
		case *types.TypeParam:return visit(x.Constraint())
		case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
		}
		return false
	}
	return visit(t)
}

func(r *typedIRManualOrdinaryOwnedTypes) scan(pkg *Package,node ast.Node,except map[ast.Node]bool)error{
	if r==nil||pkg==nil||pkg.Info==nil||node==nil{return fmt.Errorf("missing actual original private owned type source observer")}
	cache:=map[types.Type]bool{}
	contains:=func(t types.Type)bool{
		if got,ok:=cache[t];ok{return got}
		got:=r.contains(t);cache[t]=got;return got
	}
	var offending ast.Node
	ast.Inspect(node,func(n ast.Node)bool{
		if offending!=nil||n==nil||except[n]{return false}
		if id,ok:=n.(*ast.Ident);ok{
			if obj:=pkg.Info.ObjectOf(id);obj!=nil&&contains(obj.Type()){offending=id;return false}
		}
		if expr,ok:=n.(ast.Expr);ok{
			if tv,ok:=pkg.Info.Types[expr];ok&&contains(tv.Type){offending=expr;return false}
		}
		return true
	})
	if offending!=nil{
		pos:=r.compiler.fs.PositionFor(offending.Pos(),false)
		return fmt.Errorf("%s: original source independently observes an explicit owned private resource layout type",pos)
	}
	return nil
}

func prepareTypedIRManualOrdinaryOwnedTypes(c *Compiler,ordinary *typedIRManualOrdinaryResourceInput,
	source *typedIRManualLocalResourceSource,rows []typedIRManualOrdinaryOwnedTypeSpec)(
	*typedIRManualOrdinaryOwnedTypes,error){
	fail:=func(reason string)(*typedIRManualOrdinaryOwnedTypes,error){
		return nil,fmt.Errorf("unproved actual ordinary owned private layout source: %s",reason)
	}
	if c==nil||c.fs==nil||ordinary==nil||ordinary.compiler!=c||source==nil||source.compiler!=c||
		source.ordinaryInput!=ordinary||source.disposition!=nil||source.owner==nil||source.owner.Type==nil||
		c.pkgs[source.owner.ImportPath]!=source.owner||source.named==nil||source.typeSpec==nil||rows==nil{
		return fail("actual checked ordinary source and explicit owned_types")
	}
	manifest:=ordinary.rows[source.owner]
	if manifest==nil||!reflect.DeepEqual(manifest.OwnedTypes,rows){return fail("exact explicit selected owned type roster")}
	files,err:=ordinary.checkedFiles(source.owner)
	if err!=nil{return nil,err}
	if len(files)!=len(source.files){return fail("actual complete original owner source")}
	for file,row:=range source.files{
		other,ok:=files[file]
		if !ok||row.Path!=other.Path||!bytes.Equal(row.Source,other.Source){return fail("same actual captured source files")}
	}
	return typedIRManualOrdinaryOwnedTypesCheckedSource(c,ordinary,source,rows,files)
}

// Pure original checked source theorem, independent of ordinary
// manifest/runtime authorization. The production wrapper authenticates
// the same captured explicit source rows above.
func typedIRManualOrdinaryOwnedTypesCheckedSource(c *Compiler,ordinary *typedIRManualOrdinaryResourceInput,
	source *typedIRManualLocalResourceSource,rows []typedIRManualOrdinaryOwnedTypeSpec,
	files map[*ast.File]typedIRManualResourceSourceFile)(*typedIRManualOrdinaryOwnedTypes,error){
	return typedIRManualLocalResourceOwnedTypesCheckedSource(c,ordinary,source,rows,files,true)
}

// Common exact original canonical TypeSpec/physical layout binding.
// The ordinary caller always requires its original full-source fence.
// The separate capsule-v5 source candidate collects every other
// original type-use region and must close all such actual dormant
// declarations against the complete graph. This helper grants none.
func typedIRManualLocalResourceOwnedTypesCheckedSource(c *Compiler,ordinary *typedIRManualOrdinaryResourceInput,
	source *typedIRManualLocalResourceSource,rows []typedIRManualOrdinaryOwnedTypeSpec,
	files map[*ast.File]typedIRManualResourceSourceFile,wholeOriginal bool)(*typedIRManualOrdinaryOwnedTypes,error){
	fail:=func(reason string)(*typedIRManualOrdinaryOwnedTypes,error){
		return nil,fmt.Errorf("unproved actual ordinary owned private layout source: %s",reason)
	}
	if c==nil||c.fs==nil||source==nil||source.compiler!=c||source.owner==nil||source.owner.Type==nil||
		source.owner.Info==nil||source.named==nil||source.typeSpec==nil||rows==nil||len(files)!=len(source.files){
		return fail("actual original checked source and explicit private type roster")
	}
	for file,row:=range source.files{
		actual,ok:=files[file]
		if !ok||row.Path!=actual.Path||!bytes.Equal(row.Source,actual.Source){return fail("same original checked source file")}
	}
	r:=&typedIRManualOrdinaryOwnedTypes{compiler:c,ordinary:ordinary,source:source,
		specs:append([]typedIRManualOrdinaryOwnedTypeSpec{},rows...),rows:[]*typedIRManualOrdinaryOwnedType{},
		types:map[*types.Named]*typedIRManualOrdinaryOwnedType{},nodes:map[ast.Node]bool{}}
	reachable:=typedIRManualOrdinaryOwnedTypeReachable(source)
	except:=map[ast.Node]bool{source.typeSpec:true}
	for _,m:=range source.members{
		if m==nil||m.Decl==nil||m.Package!=source.owner{return fail("actual original selected operation source")}
		except[m.Decl]=true
	}
	for _,m:=range source.ownedBodies{
		if m==nil||m.Decl==nil||m.Package!=source.owner{return fail("actual original selected owned body source")}
		except[m.Decl]=true
	}
	for _,spec:=range rows{
		if !token.IsIdentifier(spec.Type)||spec.Type=="_"||!typedIRManualRelative(spec.GoFile,".go")||
			!typedIRManualCanonicalDigest(spec.GoSHA256)||!typedIRManualCanonicalDigest(spec.TypeSHA256){return fail("exact explicit private type source pin")}
		obj,_:=source.owner.Type.Scope().Lookup(spec.Type).(*types.TypeName)
		if obj==nil||obj.Pkg()!=source.owner.Type||obj.Parent()!=source.owner.Type.Scope()||obj.Exported()||obj.IsAlias(){
			return fail("actual private same-owner nominal type")
		}
		named,_:=obj.Type().(*types.Named)
		if named==nil||named.Obj()!=obj||named.Origin()!=named||typedIRParamLen(named.TypeParams())!=0||
			named.TypeArgs().Len()!=0||named==source.named||!reachable[named]||r.types[named]!=nil{
			return fail("distinct explicit private type reachable only in actual resource/owned source layout")
		}
		var found *typedIRManualOrdinaryOwnedType
		for file,bytes:=range files{
			if bytes.Path!=spec.GoFile{continue}
			if typedIRManualDigest(bytes.Source)!=spec.GoSHA256{return fail("different physical owned type source file")}
			for _,node:=range file.Decls{
				decl,ok:=node.(*ast.GenDecl)
				if !ok||decl.Tok!=token.TYPE{continue}
				for _,entry:=range decl.Specs{
					ts,ok:=entry.(*ast.TypeSpec)
					if !ok||ts.Name==nil||source.owner.Info.Defs[ts.Name]!=obj{continue}
					if found!=nil||len(decl.Specs)!=1||ts.Assign.IsValid()||ts.Name.Pos()!=obj.Pos(){return fail("exact standalone original owned TypeSpec")}
					start,end,digest,err:=typedIRManualResourceRegion(c,file,bytes.Source,ts)
					if err!=nil{return nil,err}
					if digest!=spec.TypeSHA256{return fail("different exact actual owned TypeSpec bytes")}
					found=&typedIRManualOrdinaryOwnedType{spec:spec,object:obj,named:named,file:file,decl:decl,node:ts,start:start,end:end}
				}
			}
		}
		if found==nil{return fail("missing exact actual owned TypeSpec declaration")}
		r.rows=append(r.rows,found);r.types[named]=found
		except[found.node]=true
		ast.Inspect(found.node,func(n ast.Node)bool{
			if n!=nil{r.nodes[n]=true}
			return true
		})
	}
	// Full actual original owner AST, including unentered ordinary
	// functions and ordinary type/var declarations. Only exact
	// selected TypeSpecs and selected operation/owned declarations are
	// authorized source regions. Callbacks/foreign host observers or
	// inferred type uses outside those regions cannot be erased.
	if wholeOriginal{
		for _,file:=range source.owner.Files{
			if err:=r.scan(source.owner,file,except);err!=nil{return nil,err}
		}
	}
	return r,nil
}

func(r *typedIRManualOrdinaryOwnedTypes) ownedTypeSpec(node *ast.TypeSpec)bool{
	if r==nil||node==nil{return false}
	for _,row:=range r.rows{
		if row!=nil&&row.node==node&&r.types[row.named]==row{return true}
	}
	return false
}
func(r *typedIRManualOrdinaryOwnedTypes) containsNode(node ast.Node)bool{
	return r!=nil&&node!=nil&&r.nodes[node]
}
func(r *typedIRManualOrdinaryOwnedTypes) revalidate()error{
	if r==nil||r.ordinary==nil||r.source==nil||r.ordinary.ownedTypes[r.source]!=r{
		return fmt.Errorf("missing actual retained ordinary owned private type receipt")
	}
	now,err:=prepareTypedIRManualOrdinaryOwnedTypes(r.compiler,r.ordinary,r.source,r.specs)
	if err!=nil{return err}
	if !reflect.DeepEqual(now.rows,r.rows)||!reflect.DeepEqual(now.types,r.types)||!reflect.DeepEqual(now.nodes,r.nodes){
		return fmt.Errorf("different actual ordinary owned private type source receipt")
	}
	return nil
}

func(r *typedIRManualOrdinaryOwnedTypes) verifyProgram(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
	fail:=func(reason string)error{return fmt.Errorf("owned original private resource layout has an independent actual retained observer: %s",reason)}
	if r==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||r.ordinary==nil||
		r.ordinary.program!=p||p.manualOrdinaryResources!=r.ordinary||r.source==nil||!r.source.matchesProgram(p){
		return fail("actual complete ordinary source/IR/graph owner")
	}
	if err:=r.revalidate();err!=nil{return err}
	return r.verifyRetainedProgram(p,b,q)
}

// Same final independent retained observer census in both explicit
// source modes. Each outer proof authenticates its original source
// and actual coordinator before invoking this pure graph/IR fence.
func(r *typedIRManualOrdinaryOwnedTypes) verifyRetainedProgram(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
	fail:=func(reason string)error{return fmt.Errorf("owned original private resource layout has an independent actual retained observer: %s",reason)}
	if r==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||r.source==nil||!r.source.matchesProgram(p){
		return fail("actual complete source/IR/graph owner")
	}
	if r.verifiedProgram!=nil&&(r.verifiedProgram!=p||r.verifiedBindings!=b||r.verifiedPlanner!=q){
		return fail("different actual final program/bindings/planner")
	}
	complete:=func(){r.verifiedProgram,r.verifiedBindings,r.verifiedPlanner=p,b,q}
	if len(r.rows)==0{complete();return nil}
	cache:=map[types.Type]bool{}
	contains:=func(t types.Type)bool{
		if got,ok:=cache[t];ok{return got}
		got:=r.contains(t);cache[t]=got;return got
	}
	// The only opaque terminal here is the independently selected
	// source named resource. No same-owner or other stock registry
	// metadata is exempted by this proof.
	for _,row:=range p.Types[1:]{
		if row.Go==r.source.named{
			if row.Kind!=IRTypeNamed||row.Underlying!=0||row.Elem!=0||row.Key!=0||len(row.Fields)!=0{
				return fail("actual resource nominal was not terminal")
			}
		}
		if contains(row.Go){return fail("independent owned private type registry row")}
		for _,field:=range row.Fields{if field.Go!=nil&&contains(field.Go.Type()){return fail("independent owned private field metadata")}}
	}
	for _,sym:=range p.Symbols[1:]{
		if sym.Object!=nil&&contains(sym.Object.Type()){return fail("independent owned private symbol/variable/field/type metadata")}
	}
	for _,inst:=range b.Graph.instances{
		if inst==nil{continue}
		if contains(inst.Signature)||inst.Origin!=nil&&contains(inst.Origin.Type()){
			return fail("ordinary instance of owned private layout")
		}
		for _,t:=range inst.Args{if contains(t){return fail("generic instance materialized owned private layout")}}
	}
	for _,refs:=range b.Graph.refs{for _,ref:=range refs{
		if contains(ref.Signature)||contains(ref.ReceiverType)||contains(ref.DeclaredReceiver)||
			ref.Origin!=nil&&contains(ref.Origin.Type()){
			return fail("original callable references owned private layout")
		}
	}}
	for _,d:=range q.dynamic{
		if d==nil||contains(d.Go){return fail("owned private dynamic type")}
		for _,m:=range d.Methods{
			if contains(m.Signature)||contains(m.Receiver)||m.Method!=nil&&contains(m.Method.Type()){
				return fail("owned private dynamic method signature")
			}
		}
	}
	for _,m:=range q.methods{if contains(m.Signature){return fail("owned private interface method identity")}}
	for sel:=range q.methodSymbols{if sel==nil||contains(sel.Recv())||contains(sel.Type()){return fail("owned private selected method metadata")}}
	// Check actual retained original frames even when a private type
	// reached another generated package by inference. Only this exact
	// original resource's authenticated hand-owned shells are excluded
	// here; other hand/generated frames still observe the source fence.
	for _,f:=range p.Functions{
		if f==nil{return fail("actual retained function")}
		if m:=f.localResource;m!=nil&&r.source.members[m.Origin]==m{
			if f.Decl!=m.Decl||f.Body!=m.Decl.Body||p.SourcePackage(f.Package)!=r.source.owner{return fail("different selected original hand shell")}
			continue
		}
		if f.Body==nil{
			if f.Decl!=nil||f.ManualAdapter!=0{return fail("unobserved original retained body")}
			continue
		}
		if err:=r.scan(p.SourcePackage(f.Package),f.Body,nil);err!=nil{return err}
	}
	for _,row:=range p.Packages[1:]{
		pkg:=p.SourcePackage(row.ID)
		if pkg==nil||pkg.Info==nil{return fail("actual original initializer owner")}
		for _,file:=range pkg.Files{for _,node:=range file.Decls{
			if decl,ok:=node.(*ast.GenDecl);ok&&decl.Tok==token.VAR{
				if err:=r.scan(pkg,decl,nil);err!=nil{return err}
			}
		}}
		for _,init:=range pkg.Info.InitOrder{
			if init==nil||init.Rhs==nil{return fail("actual original initializer source")}
			if err:=r.scan(pkg,init.Rhs,nil);err!=nil{return err}
		}
	}
	complete()
	return nil
}

func(r *typedIRManualOrdinaryOwnedTypes) receipt()(any,error){
	if r==nil||r.verifiedProgram==nil||r.verifiedBindings==nil||r.verifiedPlanner==nil{
		return nil,fmt.Errorf("missing verified ordinary private layout source observer scope")
	}
	if err:=r.verifyProgram(r.verifiedProgram,r.verifiedBindings,r.verifiedPlanner);err!=nil{return nil,err}
	type row struct{
		Type string `json:"type"`
		GoFile string `json:"go_file"`
		GoSHA256 string `json:"go_sha256"`
		TypeSHA256 string `json:"type_sha256"`
		GoSpan IRSpan `json:"go_span"`
		NoIndependentObserver bool `json:"no_independent_observer"`
	}
	out:=[]row{}
	for _,known:=range r.rows{
		span:=r.verifiedProgram.SpanNode(known.node)
		if span.File==0||span.Start!=known.start||span.End!=known.end{
			return nil,fmt.Errorf("different actual owned original private TypeSpec physical span")
		}
		out=append(out,row{known.spec.Type,known.spec.GoFile,known.spec.GoSHA256,known.spec.TypeSHA256,span,true})
	}
	return out,nil
}
