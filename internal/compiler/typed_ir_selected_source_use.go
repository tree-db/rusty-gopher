package compiler

// A selected unentered assembly file is not a provider. Its original
// checked bodyless declarations remain in the source graph, but no
// concrete callable, retained source use, or dynamic method may cross
// that boundary. This final check independently rejoins the original
// source and the actual finished demand graph. The pre-graph source
// disposition and early graph refusal are additional required checks.
import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
)

type typedIRSelectedSourceBodylessUseRow struct {
	ID string `json:"id"`
	Package string `json:"package"`
	GoFile string `json:"go_file"`
	DeclarationStart int `json:"declaration_start"`
	DeclarationEnd int `json:"declaration_end"`
	DeclarationSHA256 string `json:"declaration_sha256"`
}
type typedIRSelectedSourceInitUseRow struct {
	Ordinal int `json:"ordinal"`
	GoFile string `json:"go_file"`
	Start int `json:"start"`
	End int `json:"end"`
	RHSSHA256 string `json:"rhs_sha256"`
	LHS []string `json:"lhs"`
}
type typedIRSelectedSourceExplicitInitUseRow struct {
	GoFile string `json:"go_file"`
	Start int `json:"start"`
	End int `json:"end"`
	DeclarationSHA256 string `json:"declaration_sha256"`
}
type typedIRSelectedSourcePackageUseRow struct {
	Package string `json:"package"`
	Globals []string `json:"globals"`
	Initializers []typedIRSelectedSourceInitUseRow `json:"initializers"`
	ExplicitInits []typedIRSelectedSourceExplicitInitUseRow `json:"explicit_inits"`
	InitOwnerInstance IRInstanceID `json:"init_owner_instance"`
	InitOwnerSymbol IRSymbolID `json:"init_owner_symbol"`
}
type typedIRSelectedSourceUseReceipt struct {
	ManifestSHA256 string `json:"manifest_sha256"`
	UnenteredBodyless []typedIRSelectedSourceBodylessUseRow `json:"unentered_bodyless"`
	CheckedInstances int `json:"checked_instances"`
	CheckedCallableReferences int `json:"checked_callable_references"`
	CheckedSymbols int `json:"checked_symbols"`
	CheckedFunctions int `json:"checked_functions"`
	CheckedDynamicTypes int `json:"checked_dynamic_types"`
	Packages []typedIRSelectedSourcePackageUseRow `json:"packages"`
}
type typedIRSelectedSourceUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	source *typedIRSelectedSourceDispositions
	checked typedIRSelectedSourceUseReceipt
}

// Physical spans must belong to the actual checked package/file, not
// a path guessed from a symbol name or a clamped token position.
func typedIRSelectedSourceUseRegion(p *IRProgram, pkg *Package, n ast.Node) (IRFile, IRSpan, string, error) {
	fail:=func()(IRFile,IRSpan,string,error){return IRFile{},IRSpan{},"",fmt.Errorf("different actual selected-source physical use region")}
	if p==nil||p.Compiler==nil||p.Compiler.fs==nil||pkg==nil||pkg.Type==nil||n==nil||
		!n.Pos().IsValid()||!n.End().IsValid(){return fail()}
	tf:=p.Compiler.fs.File(n.Pos())
	if tf==nil||tf!=p.Compiler.fs.File(n.End()){return fail()}
	var file IRFile
	for j:=1;j<len(p.Files);j++{
		candidate:=p.Files[j]
		if candidate.AST==nil{return fail()}
		if p.Compiler.fs.File(candidate.AST.Pos())!=tf{continue}
		if file.ID!=0||candidate.ID!=IRFileID(j){return fail()}
		file=candidate
	}
	span:=IRSpan{File:file.ID,Start:int(n.Pos())-tf.Base(),End:int(n.End())-tf.Base()}
	if span.File==0{return fail()}
	if file.ID!=span.File||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID||
		p.SourcePackage(file.Package)!=pkg||tf==nil||tf!=p.Compiler.fs.File(n.End())||
		tf!=p.Compiler.fs.File(file.AST.Pos())||tf.Size()!=len(file.Source)||
		span.Start!=int(n.Pos())-tf.Base()||span.End!=int(n.End())-tf.Base()||
		span.Start<0||span.End<=span.Start||span.End>len(file.Source){return fail()}
	return file,span,typedIRManualDigest(file.Source[span.Start:span.End]),nil
}

func prepareTypedIRSelectedSourceUse(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRSelectedSourceUseProof,error){
	if p==nil{return nil,fmt.Errorf("missing actual selected-source program")}
	if p.selectedSourceDispositions==nil{return nil,nil}
	r:=&typedIRSelectedSourceUseProof{program:p,bindings:b,planner:q,source:p.selectedSourceDispositions}
	checked,err:=r.collect()
	if err!=nil{return nil,err}
	r.checked=checked
	return r,nil
}

func (r *typedIRSelectedSourceUseProof) collect()(typedIRSelectedSourceUseReceipt,error){
	var out typedIRSelectedSourceUseReceipt
	fail:=func()(typedIRSelectedSourceUseReceipt,error){return typedIRSelectedSourceUseReceipt{},fmt.Errorf("different actual selected-source no-enter use proof")}
	if r==nil||r.program==nil||r.bindings==nil||r.planner==nil||r.source==nil{return fail()}
	p,b,q,d:=r.program,r.bindings,r.planner,r.source
	g:=b.Graph
	if p.selectedSourceDispositions!=d||p.Compiler==nil||d.compiler!=p.Compiler||
		b.Program!=p||g==nil||g.selectedSourceProgram!=p||g.expanded!=len(g.instances)||
		q.program!=p||q.inventoryPending||(q.familyBindings!=nil&&q.familyBindings!=b)||
		(q.stock!=nil&&(q.stock.program!=p||q.stock.owner!=q||q.stock.bindings!=b))||
		len(p.Packages)<2||len(p.Files)<2||len(p.Symbols)==0||len(d.bodylessOrigins)==0{return fail()}
	if err:=d.revalidate();err!=nil{return out,err}
	out.ManifestSHA256=d.manifestSHA
	out.UnenteredBodyless=make([]typedIRSelectedSourceBodylessUseRow,0,len(d.bodylessOrigins))
	out.Packages=make([]typedIRSelectedSourcePackageUseRow,0,len(p.Packages)-1)
	bad:=func(fn *types.Func)bool{return fn!=nil&&d.bodylessOrigins[fn.Origin()]!=nil}
	badObject:=func(obj types.Object)bool{fn,_:=obj.(*types.Func);return bad(fn)}
	refuse:=func(fn *types.Func,n ast.Node)error{
		if !bad(fn){return nil}
		if err:=g.foreignBodylessFailure(fn,n);err!=nil{return err}
		return fmt.Errorf("different actual selected-source bodyless failure owner")
	}
	// First join the complete opt-in bodyless roster to original
	// source declarations still retained by the actual graph.
	for origin,row:=range d.bodylessOrigins{
		if row==nil||origin==nil||origin!=origin.Origin()||row.origin!=origin||
			row.pkg==nil||row.pkg.Type!=origin.Pkg()||row.pkg.Info==nil||row.decl==nil||
			row.decl.Body!=nil||row.decl.Name==nil||row.pkg.Info.Defs[row.decl.Name]!=origin||
			row.file==nil||p.packageIDs[row.pkg.Type]==0||g.packages[row.pkg.Type]!=row.pkg||
			!d.bodyless(row.pkg,row.decl,origin){return fail()}
		source,ok:=g.decls[origin]
		if !ok||source.p!=row.pkg||source.decl!=row.decl{return fail()}
		file,span,sha,err:=typedIRSelectedSourceUseRegion(p,row.pkg,row.decl)
		if err!=nil{return out,err}
		if file.AST!=row.file||file.Path!=row.goFile||typedIRManualDigest(file.Source)!=row.goSHA256||
			span.Start!=row.declarationStart||span.End!=row.declarationEnd||sha!=row.declarationSHA256{return fail()}
		if len(g.byOrigin[origin])!=0{return out,refuse(origin,row.decl.Name)}
		out.UnenteredBodyless=append(out.UnenteredBodyless,typedIRSelectedSourceBodylessUseRow{
			ID:row.id,Package:row.pkg.Type.Path(),GoFile:file.Path,
			DeclarationStart:span.Start,DeclarationEnd:span.End,DeclarationSHA256:sha})
	}
	sort.Slice(out.UnenteredBodyless,func(i,j int)bool{return out.UnenteredBodyless[i].ID<out.UnenteredBodyless[j].ID})
	for j:=1;j<len(out.UnenteredBodyless);j++{if out.UnenteredBodyless[j-1].ID==out.UnenteredBodyless[j].ID{return fail()}}

	// Independently inspect the original source of each actual
	// reached instance, not just already-lowered direct call sites.
	// Even a replaced hand-owned body remains an original native
	// source effect; do not hide a foreign use in such a body.
	sourceUses:=func(pkg *Package,n ast.Node)error{
		if pkg==nil||pkg.Info==nil||n==nil{return fmt.Errorf("missing actual selected-source reached source")}
		if _,_,_,err:=typedIRSelectedSourceUseRegion(p,pkg,n);err!=nil{return err}
		var rejected error
		ast.Inspect(n,func(node ast.Node)bool{
			if rejected!=nil{return false}
			switch x:=node.(type){
			case *ast.Ident:
				fn,_:=pkg.Info.Uses[x].(*types.Func)
				rejected=refuse(fn,x)
			case *ast.SelectorExpr:
				if sel:=pkg.Info.Selections[x];sel!=nil{
					fn,_:=sel.Obj().(*types.Func)
					rejected=refuse(fn,x.Sel)
				}
			}
			return rejected==nil
		})
		return rejected
	}
	if len(g.refs)!=len(g.instances){return fail()}
	for j,x:=range g.instances{
		if x==nil||x.ID!=IRInstanceID(j+1)||g.Instance(x.ID)!=x{return fail()}
		if bad(x.Origin){return out,refuse(x.Origin,d.bodylessOrigins[x.Origin.Origin()].decl.Name)}
		refs,ok:=g.refs[x.ID]
		if !ok||refs==nil{return fail()}
		if x.External{
			if len(refs)!=0||x.InitOwner{return fail()}
		}else{
			if x.Package==nil||g.packages[x.Package.Type]!=x.Package||p.packageIDs[x.Package.Type]==0{return fail()}
			symbol:=b.functions[x.ID]
			f:=p.Function(symbol)
			if symbol==0||f==nil||f.Symbol!=symbol||f.Instance!=x.ID||f.Closure!=0||
				f.Package!=p.packageIDs[x.Package.Type]||f.InitOwner!=x.InitOwner||f.Decl!=x.Decl{return fail()}
			if x.InitOwner{
				if x.Origin!=nil||g.Initializer(x.Package.Type)!=x.ID||len(x.Package.Info.InitOrder)==0{return fail()}
				for _,init:=range x.Package.Info.InitOrder{
					if init==nil||init.Rhs==nil{return fail()}
					if err:=sourceUses(x.Package,init.Rhs);err!=nil{return out,err}
				}
			}else{
				if x.Decl==nil||x.Decl.Body==nil||x.Origin==nil||f.Body!=x.Decl.Body{return fail()}
				if err:=sourceUses(x.Package,x.Decl.Body);err!=nil{return out,err}
			}
		}
		out.CheckedInstances++
		// The per-instance reference table already includes the
		// actual nested closure/range frame and specialized calls.
		exprs:=make([]ast.Expr,0,len(refs))
		for e:=range refs{if e==nil{return fail()};exprs=append(exprs,e)}
		sort.Slice(exprs,func(i,j int)bool{
			if exprs[i].Pos()!=exprs[j].Pos(){return exprs[i].Pos()<exprs[j].Pos()}
			if exprs[i].End()!=exprs[j].End(){return exprs[i].End()<exprs[j].End()}
			return fmt.Sprintf("%T",exprs[i])<fmt.Sprintf("%T",exprs[j])
		})
		for _,e:=range exprs{
			ref:=refs[e]
			if err:=refuse(ref.Origin,e);err!=nil{return out,err}
			if ref.Selection!=nil{
				fn,_:=ref.Selection.Obj().(*types.Func)
				if err:=refuse(fn,e);err!=nil{return out,err}
			}
			if ref.Instance!=0{
				target:=g.Instance(ref.Instance)
				if target==nil{return fail()}
				if err:=refuse(target.Origin,e);err!=nil{return out,err}
			}
			if ref.Closure!=0&&g.Closure(ref.Closure)==nil{return fail()}
			out.CheckedCallableReferences++
		}
	}
	for j,c:=range g.closures{
		if c==nil||c.ID!=IRClosureID(j+1)||g.Closure(c.ID)!=c||c.Package==nil||
			(c.Literal==nil)==(c.Range==nil){return fail()}
		x:=g.Instance(c.Instance);symbol:=b.closures[c.ID];f:=p.Function(symbol)
		if x==nil||x.External||x.Package!=c.Package||symbol==0||f==nil||f.Symbol!=symbol||
			f.Instance!=c.Instance||f.Closure!=c.ID||f.Package!=p.packageIDs[c.Package.Type]{return fail()}
		if c.Literal!=nil&&f.Body!=c.Literal.Body||c.Range!=nil&&f.Body!=c.Range.Body{return fail()}
	}
	// The first role never removes or replaces an initializer or
	// global from the original selected package order. Rejoin all
	// original rows and explicit init bodies, including other local
	// packages in the same ordinary source transaction.
	if len(p.InitPackages)!=len(p.Packages)-1||len(g.order)!=len(p.InitPackages){return fail()}
	seenPackages:=map[IRPackageID]bool{}
	for j,id:=range p.InitPackages{
		if id==0||int(id)>=len(p.Packages)||seenPackages[id]{return fail()}
		seenPackages[id]=true
		pack:=p.Packages[id]
		pkg:=pack.Source
		if pack.ID!=id||pkg==nil||pkg.Type==nil||pkg.Info==nil||p.packageIDs[pkg.Type]!=id||
			g.order[j]!=pkg||g.packages[pkg.Type]!=pkg||len(pack.Files)!=len(pkg.Files)||
			len(pack.InitOrder)!=len(pkg.Info.InitOrder){return fail()}
		row:=typedIRSelectedSourcePackageUseRow{Package:pkg.Type.Path(),Globals:[]string{},
			Initializers:[]typedIRSelectedSourceInitUseRow{},ExplicitInits:[]typedIRSelectedSourceExplicitInitUseRow{}}
		globalObjects:=map[*types.Var]bool{}
		gidx,iidx:=0,0
		for k,fid:=range pack.Files{
			if fid==0||int(fid)>=len(p.Files){return fail()}
			file:=p.Files[fid]
			if file.ID!=fid||file.Package!=id||file.AST!=pkg.Files[k]||p.fileIDs[file.AST]!=fid{return fail()}
			for _,raw:=range file.AST.Decls{
				switch decl:=raw.(type){
				case *ast.GenDecl:
					for _,spec:=range decl.Specs{
						value,ok:=spec.(*ast.ValueSpec);if !ok{continue}
						for _,name:=range value.Names{
							v,ok:=pkg.Info.Defs[name].(*types.Var);if !ok{continue}
							if v.Pkg()!=pkg.Type||globalObjects[v]||gidx>=len(pack.Globals){return fail()}
							symbol:=pack.Globals[gidx]
							if symbol==0||int(symbol)>=len(p.Symbols)||p.symbolIDs[v]!=symbol||
								p.Symbols[symbol].Object!=v||p.Symbols[symbol].Kind!=IRSymbolVar||
								p.Symbols[symbol].Package!=id{return fail()}
							globalObjects[v]=true;gidx++;row.Globals=append(row.Globals,v.Name())
						}
					}
				case *ast.FuncDecl:
					origin,_:=pkg.Info.Defs[decl.Name].(*types.Func)
					if decl.Body==nil{
						if origin==nil||!d.bodyless(pkg,decl,origin){return fail()}
						continue
					}
					if decl.Recv!=nil||decl.Name.Name!="init"{continue}
					if origin==nil||iidx>=len(pack.InitFuncs){return fail()}
					inst,ok:=g.concreteOrigin(origin,nil)
					symbol:=pack.InitFuncs[iidx]
					f:=p.Function(symbol)
					if !ok||b.functions[inst]!=symbol||f==nil||f.Instance!=inst||f.Package!=id||
						f.Decl!=decl||f.Body!=decl.Body||f.InitOwner||f.Closure!=0{return fail()}
					physical,span,sha,err:=typedIRSelectedSourceUseRegion(p,pkg,decl)
					if err!=nil{return out,err}
					row.ExplicitInits=append(row.ExplicitInits,typedIRSelectedSourceExplicitInitUseRow{
						GoFile:physical.Path,Start:span.Start,End:span.End,DeclarationSHA256:sha})
					iidx++
				}
			}
		}
		if gidx!=len(pack.Globals)||iidx!=len(pack.InitFuncs){return fail()}
		for k,init:=range pkg.Info.InitOrder{
			if init==nil||pack.InitOrder[k]!=init||init.Rhs==nil||len(init.Lhs)==0{return fail()}
			physical,span,sha,err:=typedIRSelectedSourceUseRegion(p,pkg,init.Rhs)
			if err!=nil{return out,err}
			lhs:=make([]string,0,len(init.Lhs))
			for _,v:=range init.Lhs{
				if v==nil||v.Pkg()!=pkg.Type||!globalObjects[v]{return fail()}
				lhs=append(lhs,v.Name())
			}
			row.Initializers=append(row.Initializers,typedIRSelectedSourceInitUseRow{
				Ordinal:k,GoFile:physical.Path,Start:span.Start,End:span.End,RHSSHA256:sha,LHS:lhs})
		}
		init:=g.Initializer(pkg.Type)
		if len(row.Initializers)==0{
			if init!=0||pack.InitFunction!=0{return fail()}
		}else{
			x:=g.Instance(init);symbol:=pack.InitFunction;f:=p.Function(symbol)
			if init==0||symbol==0||x==nil||!x.InitOwner||x.Package!=pkg||b.functions[init]!=symbol||
				f==nil||f.Instance!=init||!f.InitOwner||f.Package!=id||f.Decl!=nil||f.Body!=nil{return fail()}
			row.InitOwnerInstance,row.InitOwnerSymbol=init,symbol
		}
		out.Packages=append(out.Packages,row)
	}

	// A type/signature is not itself a function object. However,
	// no final symbol, callable, capture, operation, or selected
	// dynamic method may name an admitted-unentered declaration.
	checkSymbol:=func(id IRSymbolID)bool{
		return id==0||int(id)<len(p.Symbols)&&p.Symbols[id].ID==id&&!badObject(p.Symbols[id].Object)
	}
	checkSelection:=func(sel *types.Selection)bool{
		return sel!=nil&&!badObject(sel.Obj())
	}
	for j,s:=range p.Symbols[1:]{
		if s.ID!=IRSymbolID(j+1)||badObject(s.Object){return fail()}
		out.CheckedSymbols++
	}
	for obj,id:=range p.symbolIDs{if badObject(obj)||id==0||!checkSymbol(id){return fail()}}
	for inst,symbol:=range b.functions{
		x:=g.Instance(inst)
		if x==nil||bad(x.Origin)||symbol==0||!checkSymbol(symbol){return fail()}
	}
	for inst,slots:=range b.locals{
		if g.Instance(inst)==nil{return fail()}
		for obj,symbol:=range slots{if badObject(obj)||symbol==0||!checkSymbol(symbol){return fail()}}
	}
	for id,symbol:=range b.closures{
		if g.Closure(id)==nil||symbol==0||!checkSymbol(symbol){return fail()}
	}
	for _,m:=range b.interfaceMethods{if bad(m.origin)||m.symbol==0||!checkSymbol(m.symbol){return fail()}}
	for a,z:=range g.interfaceMethodOrigins{if bad(a)||bad(z){return fail()}}
	for _,f:=range p.Functions{
		if f==nil||f.Symbol==0||!checkSymbol(f.Symbol)||p.Function(f.Symbol)!=f||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Places)==0||
			g.Instance(f.Instance)==nil{return fail()}
		if f.Closure==0{
			if b.functions[f.Instance]!=f.Symbol{return fail()}
		}else if b.closures[f.Closure]!=f.Symbol||g.Closure(f.Closure)==nil{return fail()}
		if !checkSymbol(f.Receiver)||!checkSymbol(f.RangeDeferOwner){return fail()}
		for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
			for _,id:=range ids{if !checkSymbol(id){return fail()}}
		}
		for _,place:=range f.Places[1:]{if !checkSymbol(place.Symbol){return fail()}}
		for _,block:=range f.Blocks[1:]{
			for _,i:=range block.Instrs{
				if !checkSymbol(i.Symbol){return fail()}
				if i.Instance!=0{
					x:=g.Instance(i.Instance)
					if x==nil||bad(x.Origin){return fail()}
				}
				if i.Closure!=0&&g.Closure(i.Closure)==nil{return fail()}
			}
		}
		out.CheckedFunctions++
	}
	for _,dynamic:=range q.dynamic{
		if dynamic==nil{return fail()}
		for _,method:=range dynamic.Methods{
			if bad(method.Method)||!checkSelection(method.Selection){return fail()}
		}
		out.CheckedDynamicTypes++
	}
	for sel,symbol:=range q.methodSymbols{if !checkSelection(sel)||symbol==0||!checkSymbol(symbol){return fail()}}
	for sel:=range q.nativeStringReaderMethods{if !checkSelection(sel){return fail()}}
	for sel:=range q.nativeNumErrorMethods{if !checkSelection(sel){return fail()}}
	return out,nil
}

func(r *typedIRSelectedSourceUseProof)revalidate()error{
	if r==nil{return fmt.Errorf("missing actual selected-source no-enter receipt")}
	now,err:=r.collect();if err!=nil{return err}
	if !reflect.DeepEqual(now,r.checked){return fmt.Errorf("different actual selected-source no-enter census")}
	return nil
}
func(r *typedIRSelectedSourceUseProof)receipt()(any,error){
	if r==nil{return nil,fmt.Errorf("missing actual selected-source no-enter receipt")}
	now,err:=r.collect();if err!=nil{return nil,err}
	if !reflect.DeepEqual(now,r.checked){return nil,fmt.Errorf("different actual selected-source no-enter census")}
	// Newly collected slices, not mutable data owned by r.
	return now,nil
}
