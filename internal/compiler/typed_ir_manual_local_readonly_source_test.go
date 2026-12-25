package compiler

// Genuinely checked ordinary source for an explicit readonly snapshot
// profile, with no provider, host acquisition, graph or runtime grant.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRLocalReadonlyNeutralSource = `package segment
type problem string
func (p problem) Error() string { return string(p) }
var extent error = problem("extent")
var bounds error = problem("bounds")
type Window struct {
	data []byte
	count uint64
	enabled bool
}
func Acquire(path string,unit int64)(*Window,error){
	if unit<=0 { return nil,extent }
	var err error
	if path=="" { err=extent }
	if err!=nil { return nil,err }
	return &Window{data:[]byte{2,3,5,7},count:2},nil
}
func (w *Window) Flag(value bool){ w.enabled=value }
func (w *Window) Count()uint64{ return w.count }
func (w *Window) Borrow(id uint64)([]byte,error){
	if id>=w.count { return nil,bounds }
	lo:=int(id)*2
	view:=w.data[lo:lo+2]
	if w.enabled {
		var sum byte
		for _,x:=range view[:1]{ sum+=x }
		if sum!=view[1]{ return nil,extent }
	}
	return view,nil
}
func (w *Window) Release()error{ w.data=nil;return nil }
`

func typedIRLocalReadonlyNeutralChecked(t *testing.T,source string)(*Compiler,*Package,typedIRManualLocalResourceSpec,map[*ast.File]typedIRManualResourceSourceFile){
	t.Helper()
	const pkgPath="example.invalid/segment"
	root:=filepath.Join(string(filepath.Separator),"neutral_snapshot")
	filePath:=filepath.Join(root,"window.go")
	fs:=token.NewFileSet()
	file,err:=parser.ParseFile(fs,filePath,source,parser.SkipObjectResolution)
	if err!=nil{t.Fatal(err)}
	info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
		Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
	cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
	checked,err:=cfg.Check(pkgPath,fs,[]*ast.File{file},info)
	if err!=nil{t.Fatal(err)}
	pkg:=&Package{GoPackage:GoPackage{ImportPath:pkgPath,Name:checked.Name()},Type:checked,Info:info,Files:[]*ast.File{file},State:2}
	c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkgPath:pkg}}
	raw:=[]byte(source)
	fileSHA:=typedIRManualDigest(raw)
	tf:=fs.File(file.Pos())
	pin:=func(n ast.Node)string{
		a,b:=int(n.Pos())-tf.Base(),int(n.End())-tf.Base()
		if a<0||b<=a||b>len(raw){t.Fatal("invalid independently checked original region")}
		return typedIRManualDigest(raw[a:b])
	}
	ds:=map[string]*ast.FuncDecl{}
	typeSHA:=""
	for _,node:=range file.Decls{
		switch x:=node.(type){
		case *ast.FuncDecl:ds[x.Name.Name]=x
		case *ast.GenDecl:
			for _,entry:=range x.Specs{
				if ts,ok:=entry.(*ast.TypeSpec);ok&&ts.Name.Name=="Window"{typeSHA=pin(ts)}
			}
		}
	}
	spec:=typedIRManualLocalResourceSpec{Kind:typedIRManualLocalReadonlySnapshotKind,Package:pkgPath,Type:"Window",
		GoFile:"window.go",GoSHA256:fileSHA,TypeSHA256:typeSHA,
		OwnedBodies:[]typedIRManualLocalResourceSourceMemberSpec{},Callbacks:[]typedIRManualLocalResourceSourceMemberSpec{},
		CallbackCalls:[]typedIRManualLocalResourceCallbackCallSpec{}}
	for _,row:=range []struct{role,name,mode string}{
		{"acquire","Acquire","construct_checked"},{"flag","Flag","operation_void"},{"count","Count","operation"},
		{"borrow","Borrow","read_view"},{"release","Release","retire"},
	}{
		d:=ds[row.name]
		if d==nil{t.Fatal("missing actual selected source declaration",row.name)}
		spec.Operations=append(spec.Operations,typedIRManualLocalResourceOperationSpec{Role:row.role,Mode:row.mode,
			Function:row.name,GoFile:"window.go",GoSHA256:fileSHA,DeclarationSHA256:pin(d),BodySHA256:pin(d.Body),
			RustFile:row.role+".rs",RustSHA256:strings.Repeat("1",64)})
	}
	return c,pkg,spec,map[*ast.File]typedIRManualResourceSourceFile{file:{Path:"window.go",Source:raw}}
}

func TestTypedIRManualOrdinaryLocalReadonlySnapshotOriginalSource(t *testing.T){
	c,pkg,spec,files:=typedIRLocalReadonlyNeutralChecked(t,typedIRLocalReadonlyNeutralSource)
	s,err:=typedIRManualLocalResourceCheckedOwnerMode(c,pkg,spec,files,true)
	if err!=nil||s==nil||s.readonly==nil{t.Fatalf("actual ordinary readonly source refused: %v",err)}
	r:=s.readonly
	if r.Construct!=s.construct||r.Retire!=s.retire||r.FreshReturn==nil||r.FreshAddress==nil||r.FreshLiteral==nil||
		len(r.ConstructFailures)!=2||r.ConstructFailures[0].Root==nil||r.ConstructFailures[1].Local==nil||
		r.ConstructFailures[1].Guard==nil||r.View==nil||r.ViewFieldIndex!=0||r.ViewField.Name()!="data"||
		r.ViewReturn==nil||len(r.ViewFailures)!=2||r.FlagFieldIndex!=2||len(s.members)!=5{
		t.Fatal("different actual checked source/alias/guard/flag identity")
	}
	for _,row:=range []struct{role,raw string}{
		{"acquire",`{"domain":"go.local-resource-operation-abi/v1","mode":"construct_checked","owner":"example.invalid/segment#Window","args":["string","int64"],"results":["fresh_resource_pointer","checked_error"]}`},
		{"flag",`{"domain":"go.local-resource-operation-abi/v1","mode":"operation_void","owner":"example.invalid/segment#Window","args":["bool"],"results":[]}`},
		{"borrow",`{"domain":"go.local-resource-operation-abi/v1","mode":"read_view","owner":"example.invalid/segment#Window","args":["uint64"],"results":["borrowed_readonly_bytes","checked_error"]}`},
	}{
		if s.byRole[row.role].ABI!=typedIRManualDigest([]byte(row.raw)){t.Fatal("different checked ordinary operation contract",row.role)}
	}
	if got,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files);got!=nil||err==nil{
		t.Fatal("ordinary readonly Kind leaked into former private source scope")
	}
	t.Run("different_shadowed_error_address",func(t *testing.T){
		const original="if err!=nil { return nil,err }"
		if strings.Count(typedIRLocalReadonlyNeutralSource,original)!=1{t.Fatal("different exact neutral source preimage")}
		source:=strings.Replace(typedIRLocalReadonlyNeutralSource,original,
			"{ err:=extent; prior:=&err; *prior=nil }; "+original,1)
		c,pkg,spec,files:=typedIRLocalReadonlyNeutralChecked(t,source)
		s,err:=typedIRManualLocalResourceCheckedOwnerMode(c,pkg,spec,files,true)
		if err!=nil||s==nil||s.readonly==nil||len(s.readonly.ConstructFailures)!=2||
			s.readonly.ConstructFailures[1].Local==nil{
			t.Fatalf("different checked local address improperly rejected: %v",err)
		}
		local:=s.readonly.ConstructFailures[1].Local
		var shadow *types.Var
		ast.Inspect(s.construct.Decl.Body,func(n ast.Node)bool{
			if addr,ok:=n.(*ast.UnaryExpr);ok&&addr.Op==token.AND{
				if id,ok:=ast.Unparen(addr.X).(*ast.Ident);ok&&id.Name=="err"{
					shadow,_=pkg.Info.Uses[id].(*types.Var)
				}
			}
			return true
		})
		if shadow==nil||shadow==local||shadow.Name()!=local.Name(){
			t.Fatal("expected different actual checked same-spelling local error variable")
		}
	})
}

func TestTypedIRManualOrdinaryLocalReadonlySnapshotRefusesOtherSource(t *testing.T){
	for _,row:=range []struct{name,old,new string}{
		{"returned_other_slice","return view,nil","other:=append([]byte{},view...); return other,nil"},
		{"view_mutation","return view,nil","view[0]=9; return view,nil"},
		{"unguarded_local_failure","if err!=nil { return nil,err }","if path==\"bad\" { return nil,err }"},
		{"aliased_local_failure","if err!=nil { return nil,err }","prior:=&err; if err!=nil { *prior=nil; return nil,err }"},
		{"aliased_parenthesized_local_failure","if err!=nil { return nil,err }","prior:=&(err); if err!=nil { *prior=nil; return nil,err }"},
		{"flag_other_value","w.enabled=value","w.enabled=!value"},
		{"nonfresh_constructor","return &Window{data:[]byte{2,3,5,7},count:2},nil","other:=&Window{data:[]byte{2,3,5,7},count:2}; return other,nil"},
	}{
		t.Run(row.name,func(t *testing.T){
			if strings.Count(typedIRLocalReadonlyNeutralSource,row.old)!=1{t.Fatal("different exact neutral source preimage")}
			source:=strings.Replace(typedIRLocalReadonlyNeutralSource,row.old,row.new,1)
			c,pkg,spec,files:=typedIRLocalReadonlyNeutralChecked(t,source)
			if got,err:=typedIRManualLocalResourceCheckedOwnerMode(c,pkg,spec,files,true);err==nil||got!=nil{
				t.Fatal("valid checked Go but unsupported ordinary readonly source was admitted")
			}
		})
	}
}
