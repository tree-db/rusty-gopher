package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// typedIRReadableModulePlan owns the ordinary readable alias choices,
// retaining the actual checked declaration ownership index for downstream
// presentation checks. It does not select Go sources or change physical
// paths, checked symbol identity or unqualified ABI.
type typedIRReadableModulePlan struct {
	program *IRProgram
	bindings *typedIRInstanceBindings // exact checked readonly source-call graph
	packages map[IRPackageID]string
	files map[IRFileID]string
	declarations map[*ast.FuncDecl]IRFileID // immutable actual checked source roster
	globalPresentation map[IRSymbolID]IRFileID // validated ordinary scalar root candidates, pruned once per program
}

func typedIRReadableModuleBase(s string) string {
	n:=readableSnake(s)
	if readableRustKeyword(n){n+="_"}
	return n
}

func typedIRReadableRootNameAllowed(n string)bool{
	switch n{
	case "", "main", "lib", "go", "std", "core", "alloc", "proc_macro", "test", "go2rust_output":
		return false
	}
	// The ordinary runtime currently owns these namespaces. The eventual
	// emission must also reserve actual root module/asset names and reject
	// any new physical or logical collision before output publication.
	return !readableRustKeyword(n)&&!strings.HasPrefix(n,"go_")&&!strings.HasPrefix(n,"typed_ir_")
}

func typedIRReadableRootCandidate(n string)string{
	if typedIRReadableRootNameAllowed(n){return n}
	return "pkg_"+n
}

// A root alias is a physical Rust filename stem. Canonical names are
// ASCII from readableSnake; reserve the .rs extension in a conservative
// 255-byte component budget. Preserve a readable prefix and hash only
// oversized candidate text, then check the fitted candidate for collisions.
const typedIRReadableRootBudget=252
func typedIRReadableRootFit(n string)string{
	if len(n)<=typedIRReadableRootBudget{return n}
	digest:=fmt.Sprintf("%x",sha256.Sum256([]byte(n)))
	const digestLen=12
	return n[:typedIRReadableRootBudget-1-digestLen]+"_"+digest[:digestLen]
}

type typedIRReadablePackageCandidate struct{
	id IRPackageID
	goPath,base string
	suffixes []string // distinct already-normalized and fitted candidates, shortest first
	fallbackStem string
}

func typedIRReadablePackageSuffixes(c typedIRReadablePackageCandidate)([]string,string){
	parts:=strings.Split(c.goPath,"/")
	for i:=range parts{parts[i]=typedIRReadableModuleBase(parts[i])}
	base:=typedIRReadableRootFit(c.base)
	seen:=map[string]bool{}
	var candidates []string
	var stem string
	for i:=len(parts)-1;i>=0;i--{
		stem=strings.Join(parts[i:],"_")
		if parts[len(parts)-1]!=c.base{stem+="_"+c.base}
		if stem==c.base{continue}
		n:=typedIRReadableRootFit(typedIRReadableRootCandidate(stem))
		// A normalized/fitted candidate is counted only once for each
		// canonical source path, even if multiple suffixes fit equally.
		if n==base||seen[n]{continue}
		seen[n]=true
		candidates=append(candidates,n)
	}
	return candidates,typedIRReadableRootCandidate(stem)
}

func typedIRReadablePackageDisambiguation(c typedIRReadablePackageCandidate,sharedSuffixes map[string]int,availableRoot func(string)bool,preferPrefixed bool)string{
	available:=func(n string)(string,bool){
		n=typedIRReadableRootFit(n)
		return n,availableRoot(n)
	}
	if preferPrefixed{
		if n,ok:=available("pkg_"+c.base);ok{return n}
	}
	// A suffix shared by another package with the same declared
	// normalized base is not distinguishing, regardless of sort order.
	// Select the shortest genuinely unique fitted suffix before checking
	// other actual root names and filesystem availability.
	for _,n:=range c.suffixes{
		if sharedSuffixes[n]==1&&availableRoot(n){return n}
	}
	// The exact canonical paths may normalize to the same full Rust text,
	// or all human-readable suffixes may already be occupied. Only then
	// use a digest of the actual import path (never an ID or source offset).
	stem:=c.fallbackStem
	digest:=fmt.Sprintf("%x",sha256.Sum256([]byte(c.goPath)))
	for size:=8;size<=len(digest);size+=4{
		if n,ok:=available(stem+"_"+digest[:size]);ok{return n}
	}
	for k:=2;;k++{
		if n,ok:=available(stem+"_"+digest+"_"+strconv.Itoa(k));ok{return n}
	}
}

// The eventual emitter supplies its actual generated assets here. It must
// also check the final emitted inventory, because newly introduced assets
// must not silently overwrite a planned package or physical counterpart.
type typedIRReadableModulePaths struct{
	files,dirs map[string]bool
	explicitCounterparts map[string]bool
}

func (paths typedIRReadableModulePaths) check(file string,explicitCounterpart bool)error{
	if file==""||file=="."||file==".."||path.IsAbs(file)||path.Clean(file)!=file||
		strings.HasPrefix(file,"../")||strings.Contains(file,"\\")||
		strings.ContainsRune(file,0){
		return fmt.Errorf("readable module plan invalid generated path %q",file)
	}
	for _,component:=range strings.Split(file,"/"){
		if len(component)>255{return fmt.Errorf("readable module plan unwritable generated path component %q",component)}
	}
	if paths.files[file]||paths.dirs[file]{
		return fmt.Errorf("readable module plan generated file collision at %q",file)
	}
	// Conventional implicit Rust module lookup considers both foo.rs
	// and foo/mod.rs at any depth. An inventory of runtime assets does
	// not establish explicit path attributes, so an asset involved in
	// either form must conservatively reject the pair. Two checked Go
	// counterparts are different: the emitter's private wrapper aliases
	// explicitly name their paths, never performing implicit lookup.
	if strings.HasSuffix(file,".rs"){
		alternatives:=[]string{strings.TrimSuffix(file,".rs")+"/mod.rs"}
		if path.Base(file)=="mod.rs"&&path.Dir(file)!="."{
			alternatives=append(alternatives,path.Dir(file)+".rs")
		}
		for _,other:=range alternatives{
			if paths.files[other]&&!(explicitCounterpart&&paths.explicitCounterparts[other]){
				return fmt.Errorf("readable module plan ambiguous generated module paths %q and %q",file,other)
			}
		}
	}
	for dir:=path.Dir(file);dir!=".";dir=path.Dir(dir){
		if paths.files[dir]{return fmt.Errorf("readable module plan generated file/directory collision at %q",dir)}
	}
	return nil
}
func (paths typedIRReadableModulePaths) claim(file string,explicitCounterpart bool)error{
	if err:=paths.check(file,explicitCounterpart);err!=nil{return err}
	paths.files[file]=true
	if explicitCounterpart{paths.explicitCounterparts[file]=true}
	for dir:=path.Dir(file);dir!=".";dir=path.Dir(dir){paths.dirs[dir]=true}
	return nil
}

func planTypedIRReadableModules(p *IRProgram, bindings *typedIRInstanceBindings, reservedRoots, generatedPaths []string)(*typedIRReadableModulePlan,error){
	if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.archiveSource!=nil||len(p.Packages)<=1||
		bindings==nil||bindings.Program!=p||bindings.Graph==nil{
		return nil,fmt.Errorf("readable module plan requires checked source packages")
	}
	plan:=&typedIRReadableModulePlan{program:p,bindings:bindings,packages:make(map[IRPackageID]string),files:make(map[IRFileID]string),declarations:make(map[*ast.FuncDecl]IRFileID),globalPresentation:make(map[IRSymbolID]IRFileID)}
	usedRoots:=make(map[string]bool)
	for _,n:=range reservedRoots{usedRoots[n]=true}
	physical:=typedIRReadableModulePaths{files:make(map[string]bool),dirs:make(map[string]bool),explicitCounterparts:make(map[string]bool)}
	assets:=append([]string(nil),generatedPaths...)
	sort.Strings(assets)
	rootModulePaths:=map[string]string{}
	claimRootModule:=func(file string)error{
		if !strings.HasPrefix(file,"src/"){return nil}
		parts:=strings.Split(strings.TrimPrefix(file,"src/"),"/")
		moduleName:=""
		if len(parts)==1&&strings.HasSuffix(parts[0],".rs"){
			moduleName=strings.TrimSuffix(parts[0],".rs")
		}else if len(parts)==2&&parts[1]=="mod.rs"{
			moduleName=parts[0]
		}
		if moduleName==""{return nil}
		if old:=rootModulePaths[moduleName];old!=""{
			return fmt.Errorf("readable module plan ambiguous generated root module %q: %q and %q",moduleName,old,file)
		}
		rootModulePaths[moduleName]=file
		usedRoots[moduleName]=true
		return nil
	}
	for _,file:=range assets{
		if err:=physical.claim(file,false);err!=nil{return nil,err}
		if err:=claimRootModule(file);err!=nil{return nil,err}
	}
	paths:=make(map[string]bool)
	filePaths:=make(map[string]bool)
	fileOwners:=make(map[IRFileID]IRPackageID)
	tokenOwners:=make(map[*token.File]IRFileID)
	declFiles:=plan.declarations
	closureFiles:=make(map[*ast.BlockStmt]IRFileID)
	globalFiles:=make(map[*types.Var]IRFileID)
	bases:=make(map[string]int)
	var candidates []typedIRReadablePackageCandidate
	for index:=1;index<len(p.Packages);index++{
		pkg:=p.Packages[index]
		if pkg.ID!=IRPackageID(index)||pkg.Path==""||pkg.Name==""||pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||
			pkg.Source.Type.Path()!=pkg.Path||pkg.Source.Type.Name()!=pkg.Name||p.packageIDs[pkg.Source.Type]!=pkg.ID||
			bindings.Graph.packages[pkg.Source.Type]!=pkg.Source||paths[pkg.Path]{
			return nil,fmt.Errorf("readable module plan package identity differs at row %d",index)
		}
		paths[pkg.Path]=true
		name:=pkg.Name
		if name=="main"{name=path.Base(pkg.Path)}
		base:=typedIRReadableModuleBase(name)
		bases[base]++
		candidate:=typedIRReadablePackageCandidate{id:pkg.ID,goPath:pkg.Path,base:base}
		candidate.suffixes,candidate.fallbackStem=typedIRReadablePackageSuffixes(candidate)
		candidates=append(candidates,candidate)
		// Package name equality alone does not establish membership: two
		// actual checked packages may both declare package util.
		checkedFiles:=make(map[*ast.File]bool)
		for _,file:=range pkg.Source.Files{
			if file==nil||checkedFiles[file]{return nil,fmt.Errorf("readable module plan invalid checked package file roster")}
			checkedFiles[file]=true
		}
		if len(checkedFiles)!=len(pkg.Files){return nil,fmt.Errorf("readable module plan checked package file roster differs")}
		for _,fid:=range pkg.Files{
			if fid==0||int(fid)>=len(p.Files)||fileOwners[fid]!=0{
				return nil,fmt.Errorf("readable module plan invalid package file %d",fid)
			}
			f:=p.Files[fid]
			if !checkedFiles[f.AST]{return nil,fmt.Errorf("readable module plan checked package file roster differs for file %d",fid)}
			if f.ID!=fid||f.Package!=pkg.ID||f.AST==nil||f.AST.Name==nil||f.AST.Name.Name!=pkg.Name||p.fileIDs[f.AST]!=fid||f.Path==""||
				path.IsAbs(f.Path)||path.Clean(f.Path)!=f.Path||f.Path==".."||strings.HasPrefix(f.Path,"../")||
				!strings.HasSuffix(f.Path,".go")||filePaths[f.Path]{
				return nil,fmt.Errorf("readable module plan physical source identity differs for file %d",fid)
			}
			// The actual checked parser source owns the physical file name.
			// Do not derive an alias from a mutable/forged IR display path.
			physicalSource:=p.Compiler.fs.PositionFor(f.AST.Pos(),false).Filename
			rel,err:=filepath.Rel(p.Compiler.root,physicalSource)
			if origin,selected:=p.pureSDKDiagnostic.sourceOrigin(f.AST);selected{
                // Exact selected SDK source origin, including sibling
                // files. The parser owns the reserved logical name and
                // the receipt owns the separately authentic physical file.
                if err!=nil||p.pureSDKDiagnostic.checkProgram(p)!=nil||physicalSource!=origin.virtual||
                    f.Physical!=origin.physical||filepath.ToSlash(rel)!=origin.logical||f.Path!=origin.logical{
                    return nil,fmt.Errorf("readable module plan selected SDK parser origin differs for file %d",fid)
                }
            }else if err!=nil||f.Physical!=physicalSource||filepath.ToSlash(rel)!=f.Path{
				return nil,fmt.Errorf("readable module plan parser physical identity differs for file %d",fid)
			}
			counterpart:="src/go/"+strings.TrimSuffix(f.Path,".go")+".rs"
			if err:=physical.claim(counterpart,true);err!=nil{return nil,err}
			if err:=claimRootModule(counterpart);err!=nil{return nil,err}
			filePaths[f.Path]=true
			fileOwners[fid]=pkg.ID
			tokenFile:=p.Compiler.fs.File(f.AST.Pos())
			if tokenFile==nil||tokenOwners[tokenFile]!=0||pkg.Source.Info==nil{return nil,fmt.Errorf("readable module plan invalid actual parser file custody")}
			tokenOwners[tokenFile]=fid
			for _,decl:=range f.AST.Decls{
				switch d:=decl.(type){
				case *ast.FuncDecl:
					declFiles[d]=fid
				case *ast.GenDecl:
					if d.Tok!=token.VAR{continue}
					for _,spec:=range d.Specs{
						values,ok:=spec.(*ast.ValueSpec);if !ok{continue}
						for _,name:=range values.Names{
							if name.Name=="_"{continue}
							v,ok:=pkg.Source.Info.Defs[name].(*types.Var)
							if !ok||v==nil||globalFiles[v]!=0{return nil,fmt.Errorf("readable module plan invalid checked global declaration")}
							globalFiles[v]=fid
						}
					}
				}
			}
			// This is the exact owner body shape used for literal closures
			// and synthetic range-function callbacks by closureShell.
			ast.Inspect(f.AST,func(node ast.Node)bool{
				switch n:=node.(type){
				case *ast.FuncLit:if n.Body!=nil{closureFiles[n.Body]=fid}
				case *ast.RangeStmt:if n.Body!=nil{closureFiles[n.Body]=fid}
				}
				return true
			})
		}
	}
	if len(fileOwners)!=len(p.Files)-1{return nil,fmt.Errorf("readable module plan does not own all emitted source files")}
	sort.Slice(candidates,func(i,j int)bool{return candidates[i].goPath<candidates[j].goPath})
	sharedByBase:=make(map[string]map[string]int)
	for _,c:=range candidates{
		counts:=sharedByBase[c.base]
		if counts==nil{counts=make(map[string]int);sharedByBase[c.base]=counts}
		for _,n:=range c.suffixes{counts[n]++}
	}
	// This is the common ancestor of all root filename candidates. Reject
	// once rather than search indefinitely if an inventory occupies it.
	if physical.files["src"]{return nil,fmt.Errorf("readable module plan generated file occupies root source directory")}
	// Root aliases are physical filenames as well as module identifiers.
	// A generated directory such as src/tiling.rs/data can occupy the
	// desired filename without declaring any module named tiling.
	// Test availability without mutating the path ledger, for EVERY
	// fitted plain, prefix, path or digest/suffix candidate.
	availableRoot:=func(name string)bool{
		return typedIRReadableRootNameAllowed(name)&&!usedRoots[name]&&physical.check("src/"+name+".rs",false)==nil
	}
	// Reserve the unique uncontested names across the full graph before
	// allocating any disambiguating suffixes.
	for _,c:=range candidates{
		plain:=typedIRReadableRootFit(c.base)
		if bases[c.base]==1&&availableRoot(plain){
			plan.packages[c.id]=plain
			usedRoots[plain]=true
		}
	}
	for _,c:=range candidates{
		if plan.packages[c.id]!=""{continue}
		n:=typedIRReadablePackageDisambiguation(c,sharedByBase[c.base],availableRoot,bases[c.base]==1)
		plan.packages[c.id]=n
		usedRoots[n]=true
	}
	for _,c:=range candidates{
		if err:=physical.claim("src/"+plan.packages[c.id]+".rs",false);err!=nil{return nil,err}
	}
	// Check exact wrapper function/global identities, but do not reserve
	// their emitted value names: Rust module aliases are in the type
	// namespace, whereas ordinary function/static reexports are values.
	// Reserving transient symbol-ID spellings would destabilize a source
	// file alias even for a nonconflicting, unrelated symbol renumbering.
	for _,fn:=range p.Functions{
		if fn==nil||fn.Package==0||int(fn.Package)>=len(p.Packages)||
			fn.Symbol==0||int(fn.Symbol)>=len(p.Symbols)||p.Symbols[fn.Symbol].ID!=fn.Symbol||
			p.Symbols[fn.Symbol].Package!=fn.Package||p.Symbols[fn.Symbol].Kind!=IRSymbolFunc||p.Symbols[fn.Symbol].External||fileOwners[fn.File]!=fn.Package||p.Function(fn.Symbol)!=fn{
			return nil,fmt.Errorf("readable module plan actual function identity differs")
		}
		pkg:=p.Packages[fn.Package]
		s:=p.Symbols[fn.Symbol]
		instance:=bindings.Graph.Instance(fn.Instance)
		if instance==nil||instance.ID!=fn.Instance||instance.Package!=pkg.Source{
			return nil,fmt.Errorf("readable module plan actual checked instance identity differs")
		}
		// Read the already-bound symbol maps; FunctionSymbol/ClosureSymbol
		// can allocate a missing symbol and would mutate this pure planner.
		if fn.Closure==0&&bindings.functions[fn.Instance]!=fn.Symbol{
			return nil,fmt.Errorf("readable module plan actual checked instance symbol differs")
		}
		var actualFile IRFileID
		switch{
		case fn.InitOwner:
			// functionShell anchors an ordinary synthetic initializer in
			// the first actual checked source InitOrder RHS.
			if !instance.InitOwner||fn.Closure!=0||fn.Decl!=nil||fn.Body!=nil||s.Object!=nil||pkg.InitFunction!=fn.Symbol||
				len(pkg.Source.Info.InitOrder)==0||pkg.Source.Info.InitOrder[0]==nil||pkg.Source.Info.InitOrder[0].Rhs==nil{
				return nil,fmt.Errorf("readable module plan actual initializer identity differs")
			}
			actualFile=tokenOwners[p.Compiler.fs.File(pkg.Source.Info.InitOrder[0].Rhs.Pos())]
		case fn.Closure!=0:
			// Match the exact graph entry and already-bound symbol. Merely
			// finding another checked body in this package is insufficient.
			closure:=bindings.Graph.Closure(fn.Closure)
			if closure==nil||closure.ID!=fn.Closure||closure.Instance!=fn.Instance||
				closure.Package!=pkg.Source||bindings.closures[fn.Closure]!=fn.Symbol||
				(closure.Literal==nil)==(closure.Range==nil)||fn.Decl!=nil||fn.Body==nil||s.Object!=nil{
				return nil,fmt.Errorf("readable module plan actual checked closure graph identity differs")
			}
			var owner ast.Node
			var body *ast.BlockStmt
			if closure.Range!=nil{
				owner,body=closure.Range,closure.Range.Body
				if bindings.Graph.rangeIDs[fn.Instance][closure.Range]!=fn.Closure{
					return nil,fmt.Errorf("readable module plan actual checked range closure ID differs")
				}
			}else{
				owner,body=closure.Literal,closure.Literal.Body
				if bindings.Graph.closureIDs[fn.Instance][closure.Literal]!=fn.Closure{
					return nil,fmt.Errorf("readable module plan actual checked literal closure ID differs")
				}
			}
			if body!=fn.Body{return nil,fmt.Errorf("readable module plan actual checked closure body differs")}
			actualFile=tokenOwners[p.Compiler.fs.File(owner.Pos())]
			if closureFiles[body]!=actualFile{return nil,fmt.Errorf("readable module plan actual checked closure AST owner differs")}
		default:
			obj,ok:=s.Object.(*types.Func)
			if instance.InitOwner||fn.Decl==nil||fn.Decl.Name==nil||fn.Decl.Body!=fn.Body||instance.Decl!=fn.Decl||!ok||obj==nil||instance.Origin!=obj||
				obj.Pkg()!=pkg.Source.Type||pkg.Source.Info.Defs[fn.Decl.Name]!=obj{
				return nil,fmt.Errorf("readable module plan actual checked declaration identity differs")
			}
			actualFile=declFiles[fn.Decl]
			if tokenOwners[p.Compiler.fs.File(obj.Pos())]!=actualFile{return nil,fmt.Errorf("readable module plan actual function object source differs")}
		}
		if actualFile==0||actualFile!=fn.File{return nil,fmt.Errorf("readable module plan actual function source file differs")}
	}
	seenScalarGlobals:=make(map[IRSymbolID]bool)
	for _,c:=range candidates{
		pkg:=p.Packages[c.id]
		used:=map[string]bool{"std":true,"core":true,"alloc":true,"proc_macro":true,"test":true}
		for _,id:=range pkg.Globals{
			if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{
				return nil,fmt.Errorf("readable module plan invalid global %d",id)
			}
			s:=p.Symbols[id]
			if s.Name=="_"{continue}
			if s.Kind!=IRSymbolVar||!s.Global||s.External||s.Package!=pkg.ID||fileOwners[s.Span.File]!=pkg.ID{
				return nil,fmt.Errorf("readable module plan actual global identity differs")
			}
			v,ok:=s.Object.(*types.Var)
			if !ok||v==nil||v.Pkg()!=pkg.Source.Type||v.Parent()!=pkg.Source.Type.Scope()||p.symbolIDs[v]!=id||globalFiles[v]!=s.Span.File{
				return nil,fmt.Errorf("readable module plan actual checked global declaration differs")
			}
			owner:=p.Compiler.fs.File(v.Pos())
			if owner==nil||tokenOwners[owner]!=s.Span.File||owner.Offset(v.Pos())!=s.Span.Start||s.Span.End!=s.Span.Start+len(v.Name()){
				return nil,fmt.Errorf("readable module plan actual global source file differs")
			}
			if typedIRReadableScalarType(p,s.Type){
				if seenScalarGlobals[id]{delete(plan.globalPresentation,id)}else{seenScalarGlobals[id]=true;plan.globalPresentation[id]=s.Span.File}
			}
		}
		files:=append([]IRFileID(nil),pkg.Files...)
		sort.Slice(files,func(i,j int)bool{return p.Files[files[i]].Path<p.Files[files[j]].Path})
		bases:=make(map[string]int)
		names:=make(map[IRFileID]string)
		for _,fid:=range files{
			n:=typedIRReadableModuleBase(strings.TrimSuffix(path.Base(p.Files[fid].Path),".go"))
			names[fid]=n
			bases[n]++
		}
		for _,fid:=range files{
			n:=names[fid]
			if bases[n]==1&&!used[n]{plan.files[fid]=n;used[n]=true}
		}
		next:=make(map[string]int)
		for _,fid:=range files{
			if plan.files[fid]!=""{continue}
			n:=names[fid]
			if !used[n]{plan.files[fid]=n;used[n]=true;continue}
			k:=next[n]
			if k<2{k=2}
			for{
				alias:=n+"_"+strconv.Itoa(k)
				k++
				if used[alias]||readableRustKeyword(alias){continue}
				plan.files[fid]=alias
				used[alias]=true
				next[n]=k
				break
			}
		}
	}
	pruneTypedIRReadableGlobalPresentation(p,plan.globalPresentation)
	return plan,nil
}
