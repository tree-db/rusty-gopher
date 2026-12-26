package compiler

import (
	"crypto/sha256"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// typedIRReadableModulePlan describes only Rust package/leaf aliases. It
// never owns source selection, checked Go identity, unqualified symbol names
// or physical file paths. It is not connected to emission yet.
type typedIRReadableModulePlan struct {
	packages map[IRPackageID]string
	files map[IRFileID]string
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
}

func typedIRReadablePackageDisambiguation(c typedIRReadablePackageCandidate,used map[string]bool,preferPrefixed bool)string{
	available:=func(n string)(string,bool){
		n=typedIRReadableRootFit(n)
		return n,typedIRReadableRootNameAllowed(n)&&!used[n]
	}
	if preferPrefixed{
		if n,ok:=available("pkg_"+c.base);ok{return n}
	}
	// A declared package name collision should be intelligible from its
	// actual import path, not its transient ID. Try shortest distinguishing
	// path suffix first, avoiding preclaimed plain names for other packages.
	parts:=strings.Split(c.goPath,"/")
	for i:=range parts{parts[i]=typedIRReadableModuleBase(parts[i])}
	var stem string
	for i:=len(parts)-1;i>=0;i--{
		stem=strings.Join(parts[i:],"_")
		if parts[len(parts)-1]!=c.base{stem+="_"+c.base}
		if stem==c.base{continue}
		if n,ok:=available(typedIRReadableRootCandidate(stem));ok{return n}
	}
	// The exact canonical paths may normalize to the same full Rust text,
	// or all human-readable suffixes may already be occupied. Only then
	// use a digest of the actual import path (never an ID or source offset).
	stem=typedIRReadableRootCandidate(stem)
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
}

func (paths typedIRReadableModulePaths) claim(file string)error{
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
	for dir:=path.Dir(file);dir!=".";dir=path.Dir(dir){
		if paths.files[dir]{return fmt.Errorf("readable module plan generated file/directory collision at %q",dir)}
	}
	paths.files[file]=true
	for dir:=path.Dir(file);dir!=".";dir=path.Dir(dir){paths.dirs[dir]=true}
	return nil
}

func planTypedIRReadableModules(p *IRProgram, reservedRoots, generatedPaths []string)(*typedIRReadableModulePlan,error){
	if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.archiveSource!=nil||len(p.Packages)<=1{
		return nil,fmt.Errorf("readable module plan requires checked source packages")
	}
	plan:=&typedIRReadableModulePlan{packages:make(map[IRPackageID]string),files:make(map[IRFileID]string)}
	usedRoots:=make(map[string]bool)
	for _,n:=range reservedRoots{usedRoots[n]=true}
	physical:=typedIRReadableModulePaths{files:make(map[string]bool),dirs:make(map[string]bool)}
	assets:=append([]string(nil),generatedPaths...)
	sort.Strings(assets)
	assetModules:=map[string]string{}
	for _,file:=range assets{
		if err:=physical.claim(file);err!=nil{return nil,err}
		if !strings.HasPrefix(file,"src/"){continue}
		parts:=strings.Split(strings.TrimPrefix(file,"src/"),"/")
		moduleName:=""
		if len(parts)==1&&strings.HasSuffix(parts[0],".rs"){
			moduleName=strings.TrimSuffix(parts[0],".rs")
		}else if len(parts)==2&&parts[1]=="mod.rs"{
			moduleName=parts[0]
		}
		if moduleName==""{continue}
		if old:=assetModules[moduleName];old!=""{
			return nil,fmt.Errorf("readable module plan ambiguous generated root module %q: %q and %q",moduleName,old,file)
		}
		assetModules[moduleName]=file
		usedRoots[moduleName]=true
	}
	paths:=make(map[string]bool)
	filePaths:=make(map[string]bool)
	fileOwners:=make(map[IRFileID]IRPackageID)
	bases:=make(map[string]int)
	var candidates []typedIRReadablePackageCandidate
	for index:=1;index<len(p.Packages);index++{
		pkg:=p.Packages[index]
		if pkg.ID!=IRPackageID(index)||pkg.Path==""||pkg.Name==""||pkg.Source==nil||pkg.Source.Type==nil||
			pkg.Source.Type.Path()!=pkg.Path||pkg.Source.Type.Name()!=pkg.Name||p.packageIDs[pkg.Source.Type]!=pkg.ID||paths[pkg.Path]{
			return nil,fmt.Errorf("readable module plan package identity differs at row %d",index)
		}
		paths[pkg.Path]=true
		name:=pkg.Name
		if name=="main"{name=path.Base(pkg.Path)}
		base:=typedIRReadableModuleBase(name)
		bases[base]++
		candidates=append(candidates,typedIRReadablePackageCandidate{pkg.ID,pkg.Path,base})
		for _,fid:=range pkg.Files{
			if fid==0||int(fid)>=len(p.Files)||fileOwners[fid]!=0{
				return nil,fmt.Errorf("readable module plan invalid package file %d",fid)
			}
			f:=p.Files[fid]
			if f.ID!=fid||f.Package!=pkg.ID||f.AST==nil||f.AST.Name==nil||f.AST.Name.Name!=pkg.Name||p.fileIDs[f.AST]!=fid||f.Path==""||
				path.IsAbs(f.Path)||path.Clean(f.Path)!=f.Path||f.Path==".."||strings.HasPrefix(f.Path,"../")||
				!strings.HasSuffix(f.Path,".go")||filePaths[f.Path]{
				return nil,fmt.Errorf("readable module plan physical source identity differs for file %d",fid)
			}
			// The actual checked parser source owns the physical file name.
			// Do not derive an alias from a mutable/forged IR display path.
			physicalSource:=p.Compiler.fs.PositionFor(f.AST.Pos(),false).Filename
			rel,err:=filepath.Rel(p.Compiler.root,physicalSource)
			if err!=nil||f.Physical!=physicalSource||filepath.ToSlash(rel)!=f.Path{
				return nil,fmt.Errorf("readable module plan parser physical identity differs for file %d",fid)
			}
			if err:=physical.claim("src/go/"+strings.TrimSuffix(f.Path,".go")+".rs");err!=nil{return nil,err}
			filePaths[f.Path]=true
			fileOwners[fid]=pkg.ID
		}
	}
	if len(fileOwners)!=len(p.Files)-1{return nil,fmt.Errorf("readable module plan does not own all emitted source files")}
	sort.Slice(candidates,func(i,j int)bool{return candidates[i].goPath<candidates[j].goPath})
	// Reserve the unique uncontested names across the full graph before
	// allocating any disambiguating suffixes.
	for _,c:=range candidates{
		plain:=typedIRReadableRootFit(c.base)
		if bases[c.base]==1&&typedIRReadableRootNameAllowed(plain)&&!usedRoots[plain]{
			plan.packages[c.id]=plain
			usedRoots[plain]=true
		}
	}
	for _,c:=range candidates{
		if plan.packages[c.id]!=""{continue}
		n:=typedIRReadablePackageDisambiguation(c,usedRoots,bases[c.base]==1)
		plan.packages[c.id]=n
		usedRoots[n]=true
	}
	for _,c:=range candidates{
		if err:=physical.claim("src/"+plan.packages[c.id]+".rs");err!=nil{return nil,err}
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
	}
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
	return plan,nil
}
