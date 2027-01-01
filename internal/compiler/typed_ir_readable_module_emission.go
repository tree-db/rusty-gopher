package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// The immutable naming plan is applied exactly once by ordinary emission.
// Keep ownership receipts for the actual bytes written by the package loop;
// late runtime assets must never replace them or introduce a module alias.
type typedIRReadableModuleEmission struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	plan *typedIRReadableModulePlan
	owned map[string][]byte
}

func newTypedIRReadableModuleEmission(p *IRProgram,bindings *typedIRInstanceBindings)(*typedIRReadableModuleEmission,error){
	if p==nil||p.Compiler==nil||!p.Compiler.typedIRReadableModules||p.readableModulePlan!=nil{
		return nil,fmt.Errorf("different readable module emission owner")
	}
	// The currently emitted runtime modules use the reserved namespaces
	// in the pure planner. An unexpected future asset is checked against
	// this frozen plan before publication, rather than renaming after
	// any compiled reference has already been emitted.
	plan,err:=planTypedIRReadableModules(p,bindings,nil,nil)
	if err!=nil{return nil,err}
	return &typedIRReadableModuleEmission{program:p,bindings:bindings,plan:plan,owned:make(map[string][]byte)},nil
}

func(m *typedIRReadableModuleEmission) put(out map[string][]byte,path string,raw []byte)error{
	if m==nil||m.program==nil||m.program.readableModulePlan!=m.plan||len(raw)==0{
		return fmt.Errorf("different readable module output owner")
	}
	if _,exists:=out[path];exists{return fmt.Errorf("readable module output collision at %q",path)}
	if _,exists:=m.owned[path];exists{return fmt.Errorf("duplicate readable module output at %q",path)}
	m.owned[path]=append([]byte(nil),raw...)
	out[path]=raw
	return nil
}

func readableModuleRootTrivia(root string,i int)(int,error){
	for i<len(root){
		switch root[i]{
		case ' ','\t','\n','\r':i++;continue
		}
		if strings.HasPrefix(root[i:],"//")||strings.HasPrefix(root[i:],"/*"){
			end,handled,err:=readableLocalNonCodeToken(root,i)
			if err!=nil{return 0,err}
			if !handled||end<=i{return 0,fmt.Errorf("unknown root module comment boundary")}
			i=end
			continue
		}
		break
	}
	return i,nil
}

// Root declaration records are verifier observations, not a naming or
// rewriting authority. A planned root must load its conventional file;
// a matching alias inside an inline or path-overridden module is not enough.
type readableModuleRootDeclaration struct{
 count int
 outOfLine bool
 plainPub bool
 outerAttribute bool
}

func readableModuleRootNonCode(root string,i int)(int,bool,error){
 // Rust byte/C literal prefixes precede the actual quoted/raw delimiter.
 if (root[i]=='b'||root[i]=='c')&&i+1<len(root)&&(root[i+1]=='r'||root[i+1]=='"'||root[i+1]=='\''){
  end,handled,err:=readableLocalNonCodeToken(root,i+1)
  if err!=nil{return 0,false,err}
  if handled{if end<=i+1{return 0,false,fmt.Errorf("invalid prefixed root literal")};return end,true,nil}
 }
 return readableLocalNonCodeToken(root,i)
}

// Root declarations are items only outside every Rust token group.
// Parenthesized and bracketed macro inputs do not declare modules.
func readableModuleRootGroup(groups []byte,b byte)([]byte,bool,error){
 switch b{
 case '{','(','[':
  return append(groups,b),true,nil
 case '}',')',']':
  want:=byte('{')
  if b==')'{want='('}
  if b==']'{want='['}
  if len(groups)==0||groups[len(groups)-1]!=want{return nil,false,fmt.Errorf("unbalanced generated root module delimiters")}
  return groups[:len(groups)-1],true,nil
 }
 return groups,false,nil
}

// Read a Rust attribute as one lexical boundary. Planned modules do not
// use outer attributes at all, including cfg_attr that could introduce a
// path override. Crate-inner attributes do not attach to the next item.
func readableModuleRootAttribute(root string,i int)(int,bool,bool,error){
 if root[i]!='#'{return i,false,false,nil}
 j,err:=readableModuleRootTrivia(root,i+1)
 if err!=nil{return 0,false,false,err}
 outer:=true
 if j<len(root)&&root[j]=='!'{
  outer=false
  j,err=readableModuleRootTrivia(root,j+1)
  if err!=nil{return 0,false,false,err}
 }
 if j>=len(root)||root[j]!='['{return i,false,false,nil}
 groups:=[]byte{'['}
 for k:=j+1;k<len(root);{
  end,handled,err:=readableModuleRootNonCode(root,k)
  if err!=nil{return 0,false,false,err}
  if handled{
   if end<=k{return 0,false,false,fmt.Errorf("invalid root attribute lexical boundary")}
   k=end;continue
  }
  groups,_,err=readableModuleRootGroup(groups,root[k])
  if err!=nil{return 0,false,false,err}
  if len(groups)==0{return k+1,outer,true,nil}
  k++
 }
 return 0,false,false,fmt.Errorf("unterminated generated root module attribute")
}

// Validate actual top-level module declarations, ignoring literal/comment
// tokens and nested code. Keep attachment of outer attributes through
// ordinary visibility trivia. Other top-level item tokens consume that
// pending attribute; restricted pub(...) cannot be a planned plain pub.
func readableModuleRootRoster(root string)(map[string]readableModuleRootDeclaration,error){
 names:=make(map[string]readableModuleRootDeclaration)
 var groups []byte
 pendingAttribute,plainPub:=false,false
 for i:=0;i<len(root);{
  if len(groups)==0&&root[i]=='#'{
   end,outer,handled,err:=readableModuleRootAttribute(root,i)
   if err!=nil{return nil,err}
   if handled{if outer{pendingAttribute=true};plainPub=false;i=end;continue}
  }
  end,handled,err:=readableModuleRootNonCode(root,i)
  if err!=nil{return nil,err}
  if handled{
   if end<=i{return nil,fmt.Errorf("invalid root module lexical boundary")}
   if len(groups)==0&&!strings.HasPrefix(root[i:],"//")&&!strings.HasPrefix(root[i:],"/*"){pendingAttribute=false;plainPub=false}
   i=end;continue
  }
  switch root[i]{
  case ' ','\t','\n','\r':i++;continue
  }
  priorTop:=len(groups)==0
  nextGroups,group,err:=readableModuleRootGroup(groups,root[i])
  if err!=nil{return nil,err}
  if group{
   groups=nextGroups
   if priorTop||len(groups)==0{pendingAttribute=false;plainPub=false}
   i++;continue
  }
  if !readableLocalIdentifierStart(root[i]){
   if len(groups)==0{pendingAttribute=false;plainPub=false}
   i++;continue
  }
  start:=i
  i++
  for i<len(root)&&readableLocalIdentifierByte(root[i]){i++}
  if len(groups)!=0{continue}
  token:=root[start:i]
  if token!="mod"||start>0&&root[start-1]=='\''||start>=2&&root[start-2:start]=="r#"{
   // Outer attributes can precede an ordinary pub item. Its next
   // actual token consumes them unless that token is a module.
   if token=="pub"&&!(start>=2&&root[start-2:start]=="r#"){plainPub=true}else{pendingAttribute=false;plainPub=false}
   continue
  }
  nameStart,err:=readableModuleRootTrivia(root,i)
  if err!=nil{return nil,err}
  if strings.HasPrefix(root[nameStart:],"r#"){nameStart+=2}
  if nameStart>=len(root)||!readableLocalIdentifierStart(root[nameStart]){
   return nil,fmt.Errorf("unknown generated root module name")
  }
  nameEnd:=nameStart+1
  for nameEnd<len(root)&&readableLocalIdentifierByte(root[nameEnd]){nameEnd++}
  name:=root[nameStart:nameEnd]
  terminator,err:=readableModuleRootTrivia(root,nameEnd)
  if err!=nil{return nil,err}
  if terminator>=len(root)||root[terminator]!=';'&&root[terminator]!='{'{
   return nil,fmt.Errorf("unknown generated root module declaration %q",name)
  }
  observed:=names[name]
  observed.count++
  observed.outOfLine=root[terminator]==';'
  observed.plainPub=plainPub
  observed.outerAttribute=pendingAttribute
  names[name]=observed
  pendingAttribute=false;plainPub=false
  i=nameEnd
 }
 if len(groups)!=0{return nil,fmt.Errorf("unbalanced generated root module delimiters")}
 return names,nil
}

func(m *typedIRReadableModuleEmission) finish(rootPath,root string,out map[string][]byte)error{
	if m==nil||m.program==nil||m.program.readableModulePlan!=m.plan||
		rootPath!="src/main.rs"||string(out[rootPath])!=root{
		return fmt.Errorf("different actual readable module command root")
	}
	expected:=make(map[string]bool)
	for _,name:=range m.plan.packages{
		path:="src/"+name+".rs"
		if expected[path]{return fmt.Errorf("duplicate planned readable package wrapper %q",path)}
		expected[path]=true
	}
	for id:=range m.plan.files{
		if id==0||int(id)>=len(m.program.Files){return fmt.Errorf("missing actual readable source owner")}
		file:=m.program.Files[id]
		path:="src/go/"+strings.TrimSuffix(file.Path,".go")+".rs"
		if expected[path]{return fmt.Errorf("duplicate planned readable source counterpart %q",path)}
		expected[path]=true
	}
	if len(expected)!=len(m.owned){return fmt.Errorf("different actual readable module output inventory")}
	for path:=range expected{
		prior,ok:=m.owned[path]
		if !ok||!bytes.Equal(prior,out[path]){
			return fmt.Errorf("readable module output changed or missing after its actual emission: %q",path)
		}
	}
	names,err:=readableModuleRootRoster(root);if err!=nil{return err}
	for _,alias:=range m.plan.packages{
		decl:=names[alias]
		if decl.count!=1{return fmt.Errorf("readable module alias has different actual root declaration count: %q",alias)}
		if !decl.outOfLine||!decl.plainPub||decl.outerAttribute{return fmt.Errorf("readable module alias does not load its planned conventional wrapper: %q",alias)}
		delete(names,alias)
	}
	// Independently re-plan against the ACTUAL generated assets, including
	// explicit root aliases whose filenames may differ. This is a pure
	// collision/owner check, not a second render or postprocessing pass.
	runtimeNames:=make([]string,0,len(names))
	for name:=range names{runtimeNames=append(runtimeNames,name)}
	assets:=make([]string,0,len(out)-len(expected))
	for path:=range out{if !expected[path]{assets=append(assets,path)}}
	final,err:=planTypedIRReadableModules(m.program,m.bindings,runtimeNames,assets)
	if err!=nil{return err}
	if final.program!=m.program||m.plan.program!=m.program||final.bindings!=m.bindings||m.plan.bindings!=m.bindings||
		!reflect.DeepEqual(final.declarations,m.plan.declarations)||
		!reflect.DeepEqual(final.globalPresentation,m.plan.globalPresentation)||
		!reflect.DeepEqual(final.packages,m.plan.packages)||!reflect.DeepEqual(final.files,m.plan.files){
		return fmt.Errorf("actual generated asset inventory changes frozen readable module naming plan")
	}
	return nil
}

// layoutReceipt is emitted only after finish has validated the actual root,
// frozen naming plan, original wrapper bytes, and complete counterpart
// ownership. Reuse the existing layout schema's package/file mapping. The
// typed-IR backend does not claim the legacy symbol-level name mapping.
func(m *typedIRReadableModuleEmission) layoutReceipt(manifest []Entry,out map[string][]byte)([]byte,error){
    if m==nil||m.program==nil||m.plan==nil||m.program.readableModulePlan!=m.plan{
        return nil,fmt.Errorf("different actual readable layout receipt owner")
    }
    if len(manifest)!=len(m.plan.files){return nil,fmt.Errorf("different actual readable layout manifest census")}
    entries:=make(map[string]Entry,len(manifest))
    for _,entry:=range manifest{
        if _,exists:=entries[entry.Go];exists{return nil,fmt.Errorf("duplicate actual readable manifest source")}
        entries[entry.Go]=entry
    }
    layout:=rustLayout{Schema:"go2rust-rust-layout/v1",Layout:"readable",
        Packages:[]rustLayoutPackage{},Files:[]rustLayoutFile{},Symbols:[]rustLayoutSymbol{}}
    seenModules:=make(map[string]bool)
    seenFiles:=make(map[IRFileID]bool)
    for index:=1;index<len(m.program.Packages);index++{
        pkg:=m.program.Packages[index]
        alias:=m.plan.packages[pkg.ID]
        wrapperPath:="src/"+alias+".rs"
        wrapper:=out[wrapperPath]
        if pkg.ID!=IRPackageID(index)||alias==""||seenModules[alias]||len(wrapper)==0||!bytes.Equal(m.owned[wrapperPath],wrapper){
            return nil,fmt.Errorf("different actual readable layout package owner")
        }
        seenModules[alias]=true
        layout.Packages=append(layout.Packages,rustLayoutPackage{GoPackage:pkg.Path,RustModule:alias})
        leaves:=make(map[string]bool)
        for _,fid:=range pkg.Files{
            if fid==0||int(fid)>=len(m.program.Files)||seenFiles[fid]{return nil,fmt.Errorf("different actual readable layout file owner")}
            file:=m.program.Files[fid]
            leaf:=m.plan.files[fid]
            entry,ok:=entries[file.Path]
            rel:=strings.TrimSuffix(file.Path,".go")+".rs"
            rustPath:="src/go/"+rel
            counterpart:=out[rustPath]
            marker:="#[path = "+quote("go/"+rel)+"]\nmod "+leaf+";\n"
            if file.ID!=fid||file.Package!=pkg.ID||leaf==""||leaves[leaf]||!ok||
                entry.Rust!=rustPath||entry.Package!=pkg.Path||len(counterpart)==0||
                !bytes.Equal(m.owned[rustPath],counterpart)||bytes.Count(wrapper,[]byte(marker))!=1{
                return nil,fmt.Errorf("different actual readable layout source counterpart %q",file.Path)
            }
            delete(entries,file.Path)
            seenFiles[fid]=true;leaves[leaf]=true
            layout.Files=append(layout.Files,rustLayoutFile{Go:file.Path,Rust:entry.Rust,RustModule:alias+"::"+leaf,GoPackage:pkg.Path})
        }
    }
    if len(entries)!=0||len(seenModules)!=len(m.plan.packages)||len(seenFiles)!=len(m.plan.files){
        return nil,fmt.Errorf("different complete actual readable layout mapping")
    }
    sort.Slice(layout.Packages,func(i,j int)bool{return layout.Packages[i].GoPackage<layout.Packages[j].GoPackage})
    sort.Slice(layout.Files,func(i,j int)bool{return layout.Files[i].Go<layout.Files[j].Go})
    raw,err:=json.MarshalIndent(&layout,"","  ")
    if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
