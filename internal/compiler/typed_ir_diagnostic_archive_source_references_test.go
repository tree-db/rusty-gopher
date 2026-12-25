package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

func TestTypedIRArchiveDiagnosticActualSourceReferences(t *testing.T){
	source:=`package main
var A int
var Buffer []int
var Ptr *int
var Callback=plain
func plain(){}
func generic[T any](x T)T{return x}
type Worker interface{ Do() }
type Unit struct{}
func(*Unit)Do(){}
func main(){
    _=A
    A=1
    A+=2
    A++
    Buffer[0]=2
    _=&A
    _=&Buffer[0]
    *Ptr=1
    Callback()
    f:=plain;f();plain()
    g:=generic[int];_=g
    var u Unit
    var w Worker=&u
    var e error
    mv:=u.Do;me:=(*Unit).Do;dv:=w.Do;ev:=e.Error
    _,_,_,_=mv,me,dv,ev
    u.Do();w.Do()
    _=func(){_=A;plain()}
}
`
	p:=diagnosticCheckedCommand(t,source)
	owner:=p.SourcePackage(1);l:=&typedIRLoader{c:p.Compiler}
	name:=owner.Type.Path();f:=owner.Files[0]
	files:=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{f:{logical:"program.go",raw:[]byte(source)}}
	item:=&typedIRArchiveDiagnosticSourcePackage{Package:name,Status:"source_typechecked"}
	for _,node:=range f.Decls{
		d,ok:=node.(*ast.FuncDecl);if !ok{continue}
		row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,owner,f,files[f],d,name)
		if err!=nil{t.Fatal(err)}
		item.Declarations=append(item.Declarations,row)
	}
	entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{name:item}
	physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{name:files}
	result:=typedIRArchiveDiagnosticReferenceCensus(l,entries,physical,name)
	if !result.Complete||result.Failure!=""||len(result.Globals)!=4{t.Fatalf("missing actual reference census: %+v",result)}
	for _,g:=range result.Globals{
		if g.ID!="go.global/v1:"+name+"#"+g.Name||g.GoSHA256!=externalSHA([]byte(source))||
			g.Start<0||g.End<=g.Start||g.End>len(source)||g.SHA256!=externalSHA([]byte(source[g.Start:g.End])){
			t.Fatalf("different actual global declaration %+v",g)
		}
	}
	byKey:=map[string]int{}
	globalFunctionValue,closureGlobalRead:=0,0
	for _,r:=range result.Sites{
		if r.GoFile!="program.go"||r.GoSHA256!=externalSHA([]byte(source))||r.Start<0||r.End<=r.Start||
			r.End>len(source)||r.SHA256!=externalSHA([]byte(source[r.Start:r.End])){t.Fatalf("different actual checked ref %+v",r)}
		s:=source[r.Start:r.End]
		key:=s+"|"+r.Kind+"|"+r.Access;byKey[key]++
		if r.Kind=="global"&&r.Target!="go.global/v1:"+name+"#"+r.Name{t.Fatal("different canonical global target")}
		if r.Kind=="function_value"&&!(r.Target=="go.func/v1:"+name+"#plain"||r.Target=="go.func/v1:"+name+"#generic"){t.Fatal("different exact function-value target")}
		if r.Kind=="dynamic_interface_reference"&&r.Target!=""{t.Fatal("dynamic value incorrectly resolved")}
		if s=="generic[int]"&&!r.Generic{t.Fatal("lost actual generic source template value")}
		if s=="plain"&&strings.HasPrefix(r.Owner,"go.source-region/v1:"+name+"#program.go:"){globalFunctionValue++}
		if s=="A"&&r.ClosureDepth==1&&r.Owner=="go.func/v1:"+name+"#main"{closureGlobalRead++}
	}
	want:=map[string]int{
		"A|global|read":2,"A|global|write":1,"A|global|read_write":2,"A|global|address":1,
		"Buffer|global|write_derived":1,"Buffer|global|address_derived":1,"Ptr|global|write_derived":1,
		"Callback|global|read":1,"plain|function_value|":2,"generic[int]|function_value|":1,
		"u.Do|method_value|":1,"(*Unit).Do|method_expression|":1,
		"w.Do|dynamic_interface_reference|":1,"e.Error|dynamic_interface_reference|":1,
	}
	if globalFunctionValue!=1||closureGlobalRead!=1{t.Fatal("lost exact global initializer or lexical reference owner")}
	if len(byKey)!=len(want){t.Fatalf("different complete reference kinds: %+v",byKey)}
	for key,n:=range want{if byKey[key]!=n{t.Fatalf("different actual ref count %s: %d, want %d",key,byKey[key],n)}}
	item.Status="blocked_by_module"
	if got:=typedIRArchiveDiagnosticReferenceCensus(l,entries,physical,name);got.Complete||len(got.Sites)!=0||len(got.Globals)!=0{
		t.Fatal("partial selected source references reported complete")
	}
}
