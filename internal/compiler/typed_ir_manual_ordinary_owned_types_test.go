package compiler

// Independent actual ordinary parser/checker private layout source
// proof, no fabricated ordinary input or runtime type/host grant.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

const typedIRManualOrdinaryOwnedNeutralSource=`package cabinet
type packet struct { bytes []byte }
type loose struct { number uint32 }
type shelf struct { entries map[uint32]*packet }
func allocate() *shelf {
	return &shelf{entries:make(map[uint32]*packet)}
}
func (s *shelf) add(id uint32) bool {
	return s.insert(id,&packet{bytes:[]byte{7}})
}
func (s *shelf) insert(id uint32,p *packet) bool {
	s.entries[id]=p
	return true
}
func (s *shelf) finish() error { s.entries=nil;return nil }
func independent(x uint32)uint32 {return x+1}
`

func typedIRManualOrdinaryOwnedNeutralChecked(t *testing.T,source,selected string)(
	*Compiler,*typedIRManualLocalResourceSource,[]typedIRManualOrdinaryOwnedTypeSpec,map[*ast.File]typedIRManualResourceSourceFile){
	t.Helper()
	const path="example.invalid/cabinet"
	root:=filepath.Join(string(filepath.Separator),"neutral_owned_layout")
	fs:=token.NewFileSet()
	file,err:=parser.ParseFile(fs,filepath.Join(root,"shelf.go"),source,parser.SkipObjectResolution)
	if err!=nil{t.Fatal(err)}
	info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
		Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
	cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
	checked,err:=cfg.Check(path,fs,[]*ast.File{file},info)
	if err!=nil{t.Fatal(err)}
	pkg:=&Package{GoPackage:GoPackage{ImportPath:path,Name:checked.Name()},Type:checked,Info:info,Files:[]*ast.File{file},State:2}
	c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{path:pkg}}
	raw:=[]byte(source)
	digest:=typedIRManualDigest(raw)
	tf:=fs.File(file.Pos())
	pin:=func(n ast.Node)string{
		a,b:=int(n.Pos())-tf.Base(),int(n.End())-tf.Base()
		if a<0||b<=a||b>len(raw){t.Fatal("invalid actual original source region")}
		return typedIRManualDigest(raw[a:b])
	}
	decls:=map[string]*ast.FuncDecl{}
	typeSpecs:=map[string]*ast.TypeSpec{}
	for _,node:=range file.Decls{
		switch x:=node.(type){
		case *ast.FuncDecl:decls[x.Name.Name]=x
		case *ast.GenDecl:for _,entry:=range x.Specs{
			if ts,ok:=entry.(*ast.TypeSpec);ok{typeSpecs[ts.Name.Name]=ts}
		}
		}
	}
	spec:=typedIRManualLocalResourceSpec{Kind:typedIRManualLocalResourceKind,Package:path,Type:"shelf",
		GoFile:"shelf.go",GoSHA256:digest,TypeSHA256:pin(typeSpecs["shelf"]),
		Callbacks:[]typedIRManualLocalResourceSourceMemberSpec{},CallbackCalls:[]typedIRManualLocalResourceCallbackCallSpec{}}
	for _,row:=range []struct{role,name,mode string}{
		{"allocate","allocate","construct"},{"add","add","operation"},{"finish","finish","retire"},
	}{
		d:=decls[row.name]
		if d==nil{t.Fatal("missing original selected operation")}
		spec.Operations=append(spec.Operations,typedIRManualLocalResourceOperationSpec{
			Role:row.role,Function:row.name,Mode:row.mode,GoFile:"shelf.go",GoSHA256:digest,
			DeclarationSHA256:pin(d),BodySHA256:pin(d.Body),RustFile:row.role+".rs",RustSHA256:strings.Repeat("1",64)})
	}
	sub:=decls["insert"]
	spec.OwnedBodies=[]typedIRManualLocalResourceSourceMemberSpec{{Role:"insert",Function:"insert",GoFile:"shelf.go",
		GoSHA256:digest,DeclarationSHA256:pin(sub),BodySHA256:pin(sub.Body)}}
	files:=map[*ast.File]typedIRManualResourceSourceFile{file:{Path:"shelf.go",Source:raw}}
	s,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files)
	if err!=nil||s==nil{t.Fatalf("actual base source contract refused: %v",err)}
	owned:=[]typedIRManualOrdinaryOwnedTypeSpec{{Type:selected,GoFile:"shelf.go",GoSHA256:digest,TypeSHA256:pin(typeSpecs[selected])}}
	return c,s,owned,files
}

func TestTypedIRManualOrdinaryOwnedPrivateLayoutOriginalSource(t *testing.T){
	c,s,rows,files:=typedIRManualOrdinaryOwnedNeutralChecked(t,typedIRManualOrdinaryOwnedNeutralSource,"packet")
	r,err:=typedIRManualOrdinaryOwnedTypesCheckedSource(c,nil,s,rows,files)
	if err!=nil||r==nil||len(r.rows)!=1{t.Fatalf("actual private source-only layout refused: %v",err)}
	row:=r.rows[0]
	if !r.ownedTypeSpec(row.node)||!r.containsNode(row.node.Name)||r.containsNode(s.typeSpec)||
		r.containsNode(row.file)||!r.contains(row.named)||!r.contains(types.NewPointer(row.named))||
		r.contains(s.named)||r.contains(types.NewPointer(s.named))||
		r.contains((*types.Signature)(nil))||r.contains((*types.Tuple)(nil)){
		t.Fatal("different actual private metadata region/nominal terminal")
	}
	if r.ordinary!=nil||r.verifiedProgram!=nil{t.Fatal("pure source test unexpectedly received ordinary runtime input")}
}

func TestTypedIRManualOrdinaryOwnedPrivateLayoutRefusesIndependentOriginalUse(t *testing.T){
	for _,row:=range []struct{name,tail,selected string}{
		{"ordinary_inferred_value","\nfunc other()int { p:=&packet{bytes:[]byte{7}};return len(p.bytes) }\n","packet"},
		{"ordinary_global","\nvar dormant *packet\n","packet"},
		{"ordinary_other_type","\ntype wrapper struct { p *packet }\n","packet"},
		{"unreachable_private_type","","loose"},
	}{
		t.Run(row.name,func(t *testing.T){
			c,s,rows,files:=typedIRManualOrdinaryOwnedNeutralChecked(t,typedIRManualOrdinaryOwnedNeutralSource+row.tail,row.selected)
			if got,err:=typedIRManualOrdinaryOwnedTypesCheckedSource(c,nil,s,rows,files);got!=nil||err==nil{
				t.Fatal("valid Go but independently observed/unreachable private type acquired source-only layout authority")
			}
		})
	}
}
