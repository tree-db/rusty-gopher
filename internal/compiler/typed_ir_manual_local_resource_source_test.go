package compiler

// These are independent, ordinary Go checker source contracts. They
// do not create or simulate an active manual resource, provider,
// generated graph, host inventory, or translated application.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRLocalResourceNeutralSource = `package collection
type catalog struct { active bool; entries map[uint32]uint64 }
func allocate(active bool) *catalog {
	return &catalog{active:active, entries:make(map[uint32]uint64)}
}
func decode(label string) (uint32,bool) { return uint32(len(label)),len(label)>0 }
func (c *catalog) add(label string) error {
	id,ok:=decode(label)
	if !ok { return nil }
	return c.insert(id)
}
func (c *catalog) insert(id uint32) error { c.entries[id]=7; return nil }
func (c *catalog) present(id uint32, min uint64) bool { return c.entries[id]>=min }
func (c *catalog) finish() error { c.entries=nil; return nil }
func other(p *catalog) uint32 { return 0 }
`

func typedIRLocalResourceNeutralChecked(t *testing.T,source string)(*Compiler,*Package,typedIRManualLocalResourceSpec,map[*ast.File]typedIRManualResourceSourceFile){
	t.Helper()
	const path="example.invalid/collection"
	root:=filepath.Join(string(filepath.Separator),"neutral")
	fileName:=filepath.Join(root,"catalog.go")
	fs:=token.NewFileSet()
	f,err:=parser.ParseFile(fs,fileName,source,parser.SkipObjectResolution)
	if err!=nil{t.Fatal(err)}
	info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
		Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
	cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
	checked,err:=cfg.Check(path,fs,[]*ast.File{f},info)
	if err!=nil{t.Fatal(err)}
	pkg:=&Package{GoPackage:GoPackage{ImportPath:path,Name:checked.Name()},Type:checked,Info:info,Files:[]*ast.File{f},State:2}
	c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{path:pkg}}
	raw:=[]byte(source)
	fileSHA:=typedIRManualDigest(raw)
	tf:=fs.File(f.Pos())
	region:=func(n ast.Node)(int,int,string){
		lo,hi:=int(n.Pos())-tf.Base(),int(n.End())-tf.Base()
		if lo<0||lo>=hi||hi>len(raw){t.Fatal("bad independently checked source region")}
		return lo,hi,typedIRManualDigest(raw[lo:hi])
	}
	var typeSHA string
	decls:=map[string]*ast.FuncDecl{}
	for _,node:=range f.Decls{
		switch x:=node.(type){
		case *ast.FuncDecl:decls[x.Name.Name]=x
		case *ast.GenDecl:
			for _,entry:=range x.Specs{
				if ts,ok:=entry.(*ast.TypeSpec);ok&&ts.Name.Name=="catalog"{_,_,typeSHA=region(ts)}
			}
		}
	}
	pin:=func(role,name string)typedIRManualLocalResourceSourceMemberSpec{
		d:=decls[name]
		if d==nil{t.Fatal("missing actual neutral source declaration",name)}
		_,_,declSHA:=region(d);_,_,bodySHA:=region(d.Body)
		return typedIRManualLocalResourceSourceMemberSpec{Role:role,Function:name,GoFile:"catalog.go",GoSHA256:fileSHA,
			DeclarationSHA256:declSHA,BodySHA256:bodySHA}
	}
	spec:=typedIRManualLocalResourceSpec{Kind:typedIRManualLocalResourceKind,Package:path,Type:"catalog",GoFile:"catalog.go",
		GoSHA256:fileSHA,TypeSHA256:typeSHA}
	for _,row:=range []struct{role,name,mode string}{
		{"allocate","allocate","construct"},{"ingest","add","operation"},{"lookup","present","operation"},{"finish","finish","retire"},
	}{
		member:=pin(row.role,row.name)
		spec.Operations=append(spec.Operations,typedIRManualLocalResourceOperationSpec{
			Role:member.Role,Mode:row.mode,Function:member.Function,GoFile:member.GoFile,GoSHA256:member.GoSHA256,
			DeclarationSHA256:member.DeclarationSHA256,BodySHA256:member.BodySHA256,
			RustFile:row.role+".rs",RustSHA256:strings.Repeat("1",64)})
	}
	spec.OwnedBodies=[]typedIRManualLocalResourceSourceMemberSpec{pin("insert","insert")}
	spec.Callbacks=[]typedIRManualLocalResourceSourceMemberSpec{pin("decode","decode")}
	callback,_:=checked.Scope().Lookup("decode").(*types.Func)
	if callback==nil{t.Fatal("missing actual neutral callback")}
	// Independent expected checked primitive ABI, not a result from
	// the new source matcher.
	callbackABI:=typedIRManualDigest([]byte(`{"domain":"go.local-resource-callback-abi/v1","mode":"callback","owner":"","args":["string"],"results":["uint32","bool"]}`))
	ast.Inspect(decls["add"].Body,func(n ast.Node)bool{
		call,ok:=n.(*ast.CallExpr)
		if !ok{return true}
		id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
		if !ok||info.Uses[id]!=callback{return true}
		start,end,digest:=region(call)
		spec.CallbackCalls=append(spec.CallbackCalls,typedIRManualLocalResourceCallbackCallSpec{
			CallerRole:"ingest",CallbackRole:"decode",GoFile:"catalog.go",GoSHA256:fileSHA,
			Start:start,End:end,CallSHA256:digest,SignatureSHA256:callbackABI})
		return true
	})
	return c,pkg,spec,map[*ast.File]typedIRManualResourceSourceFile{f:{Path:"catalog.go",Source:raw}}
}

func TestTypedIRManualLocalResourceOriginalSourceDependencies(t *testing.T){
	c,pkg,spec,files:=typedIRLocalResourceNeutralChecked(t,typedIRLocalResourceNeutralSource)
	s,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files)
	if err!=nil{t.Fatal(err)}
	if s==nil||len(s.members)!=4||len(s.ownedBodies)!=1||len(s.callbacks)!=1||len(s.edges)!=2||
		s.construct.Role!="allocate"||s.retire.Role!="finish"||s.byRole["lookup"].ID!="go.method/v1:"+spec.Package+"#catalog.present"{
		t.Fatalf("different actual local resource source inventory: %+v",s)
	}
	callback:=s.byRole["decode"]
	if len(spec.CallbackCalls)!=1||s.edges[0].Kind!="callback"||s.edges[0].Target!=callback||
		s.edges[0].Caller!=s.byRole["ingest"]||s.edges[0].Start!=spec.CallbackCalls[0].Start||
		s.edges[0].End!=spec.CallbackCalls[0].End||callback.ABI!=spec.CallbackCalls[0].SignatureSHA256||
		s.edges[1].Kind!="owned_body"||s.edges[1].Target!=s.byRole["insert"]{
		t.Fatalf("different actual original callback and internal source call: %+v",s.edges)
	}
	sig,_:=pkg.Type.Scope().Lookup("other").Type().(*types.Signature)
	if _,err:=typedIRManualLocalResourceCallbackSignatureSHA(sig);err==nil{
		t.Fatal("resource pointer admitted to generated callback ABI")
	}
	missing:=spec
	missing.CallbackCalls=nil
	if got,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,missing,files);err==nil||got!=nil{
		t.Fatal("unlisted actual source callback was admitted")
	}
}

func TestTypedIRManualLocalResourceOriginalSourceBoundaries(t *testing.T){
	cases:=[]struct{name,source string}{
		{"retained_local_callback",strings.Replace(typedIRLocalResourceNeutralSource,
			"id,ok:=decode(label)","saved:=decode; _=saved; id,ok:=decode(label)",1)},
		{"nonfresh_constructor",strings.Replace(typedIRLocalResourceNeutralSource,
			"func allocate(active bool) *catalog {\n\treturn &catalog{active:active, entries:make(map[uint32]uint64)}\n}",
			"var singleton = &catalog{}\nfunc allocate(active bool) *catalog { return singleton }",1)},
	}
	for _,tc:=range cases{
		t.Run(tc.name,func(t *testing.T){
			if tc.source==typedIRLocalResourceNeutralSource{t.Fatal("missing distinct ordinary source case")}
			c,pkg,spec,files:=typedIRLocalResourceNeutralChecked(t,tc.source)
			if got,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files);err==nil||got!=nil{
				t.Fatal("valid Go but unproved local resource source was admitted")
			}
		})
	}
}

func TestTypedIRManualLocalResourceExplicitEmptySourceRosters(t *testing.T){
	// Valid ordinary source whose selected hand bodies need no internal
	// private suboperation or generated callback. The unselected ordinary
	// declarations are still present in the same original Go source.
	raw:=strings.Replace(typedIRLocalResourceNeutralSource,
		"id,ok:=decode(label)\n\tif !ok { return nil }\n\treturn c.insert(id)","return nil",1)
	if raw==typedIRLocalResourceNeutralSource{t.Fatal("missing actual ordinary source change")}
	c,pkg,spec,files:=typedIRLocalResourceNeutralChecked(t,raw)
	spec.OwnedBodies=[]typedIRManualLocalResourceSourceMemberSpec{}
	spec.Callbacks=[]typedIRManualLocalResourceSourceMemberSpec{}
	spec.CallbackCalls=[]typedIRManualLocalResourceCallbackCallSpec{}
	s,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files)
	if err!=nil{t.Fatal(err)}
	if s==nil||s.spec.OwnedBodies==nil||s.spec.Callbacks==nil||s.spec.CallbackCalls==nil||
		len(s.ownedBodies)!=0||len(s.callbacks)!=0||len(s.edges)!=0{
		t.Fatal("explicit empty source rosters were lost")
	}
}
