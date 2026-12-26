package compiler

import (
	"bytes"
	"fmt"
	"reflect"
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

// This is validation of compiler-authored root tokens, never text rewriting.
// Observe actual top-level mod declarations, including an explicit #[path]
// alias. Ignore literal/comment tokens and nested code, fail closed on an
// unknown declaration form rather than silently reserving the wrong name.
func readableModuleRootRoster(root string)(map[string]int,error){
	names:=make(map[string]int)
	depth:=0
	for i:=0;i<len(root);{
		// Rust byte/C literal prefixes precede the actual quoted/raw
		// delimiter. Treat them as one non-code token rather than
		// consuming a br/cr prefix as an ordinary identifier.
		if (root[i]=='b'||root[i]=='c')&&i+1<len(root)&&(root[i+1]=='r'||root[i+1]=='"'||root[i+1]=='\''){
			end,handled,err:=readableLocalNonCodeToken(root,i+1)
			if err!=nil{return nil,err}
			if handled{if end<=i+1{return nil,fmt.Errorf("invalid prefixed root literal")};i=end;continue}
		}
		end,handled,err:=readableLocalNonCodeToken(root,i)
		if err!=nil{return nil,err}
		if handled{
			if end<=i{return nil,fmt.Errorf("invalid root module lexical boundary")}
			i=end
			continue
		}
		switch root[i]{
		case '{':depth++;i++;continue
		case '}':depth--;if depth<0{return nil,fmt.Errorf("unbalanced generated root module braces")};i++;continue
		}
		if !readableLocalIdentifierStart(root[i]){i++;continue}
		start:=i
		i++
		for i<len(root)&&readableLocalIdentifierByte(root[i]){i++}
		if depth!=0||root[start:i]!="mod"||start>0&&root[start-1]=='\''||start>=2&&root[start-2:start]=="r#"{continue}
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
		names[name]++
		i=nameEnd
	}
	if depth!=0{return nil,fmt.Errorf("unbalanced generated root module braces")}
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
		if names[alias]!=1{return fmt.Errorf("readable module alias has different actual root declaration count: %q",alias)}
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
	if !reflect.DeepEqual(final.packages,m.plan.packages)||!reflect.DeepEqual(final.files,m.plan.files){
		return fmt.Errorf("actual generated asset inventory changes frozen readable module naming plan")
	}
	return nil
}
