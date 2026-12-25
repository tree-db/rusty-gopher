package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

func TestTypedIRArchiveDiagnosticActualSourceCalls(t *testing.T){
	source:=`package main
type Worker interface { Do(int) int }
type Unit struct{}
func (u *Unit) Do(x int) int{return x}
type Embed struct { Worker }
func plain(x int) int{return x}
func generic[T any](x T) T{return x}
var initValue=plain(1)
var callback=func(){plain(2)}
func main(){
    var u Unit
    var w Worker=&u
    var e Embed
    _=w.Do(3)
    _=e.Do(4)
    _=u.Do(5)
    _=generic[int](6)
    f:=plain
    _=f(7)
    defer plain(8)
    go plain(9)
    func(){plain(10)}()
    _=int(11)
    println(12)
}
`
	p:=diagnosticCheckedCommand(t,source)
	owner:=p.SourcePackage(1)
	l:=&typedIRLoader{c:p.Compiler}
	name:=owner.Type.Path()
	f:=owner.Files[0]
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
	result:=typedIRArchiveDiagnosticCallSites(l,entries,physical,name)
	if !result.Complete||result.Failure!=""{t.Fatalf("missing actual source calls: %+v",result)}
	byText:=map[string]typedIRArchiveDiagnosticSourceCall{}
	for _,row:=range result.Sites{
		if row.GoFile!="program.go"||row.GoSHA256!=externalSHA([]byte(source))||row.Start<0||
			row.End<=row.Start||row.End>len(source)||row.SHA256!=externalSHA([]byte(source[row.Start:row.End])){
			t.Fatalf("different physical checked call: %+v",row)
		}
		byText[source[row.Start:row.End]]=row
	}
	for _,want:=range []struct{text,kind,target,invocation string;depth int;generic bool}{
		{"plain(1)","direct_function","go.func/v1:"+name+"#plain","call",0,false},
		{"plain(2)","direct_function","go.func/v1:"+name+"#plain","call",1,false},
		{"w.Do(3)","dynamic_interface","","call",0,false},
		{"e.Do(4)","dynamic_interface","","call",0,false},
		{"u.Do(5)","direct_method","go.method/v1:"+name+"#Unit.Do","call",0,false},
		{"generic[int](6)","direct_function","go.func/v1:"+name+"#generic","call",0,true},
		{"f(7)","indirect","","call",0,false},
		{"plain(8)","direct_function","go.func/v1:"+name+"#plain","defer",0,false},
		{"plain(9)","direct_function","go.func/v1:"+name+"#plain","go",0,false},
		{"func(){plain(10)}()","closure","","call",0,false},
		{"plain(10)","direct_function","go.func/v1:"+name+"#plain","call",1,false},
		{"int(11)","conversion","","call",0,false},
		{"println(12)","builtin","","call",0,false},
	}{
		row,ok:=byText[want.text]
		if !ok||row.Kind!=want.kind||row.Target!=want.target||row.Invocation!=want.invocation||
			row.ClosureDepth!=want.depth||row.Generic!=want.generic{
			t.Fatalf("different actual call %s: %+v",want.text,row)
		}
		if want.text=="plain(1)"||want.text=="plain(2)"{
			if !strings.HasPrefix(row.Owner,"go.source-region/v1:"+name+"#program.go:"){t.Fatal("lost physical global initializer owner")}
		}else if row.Owner!="go.func/v1:"+name+"#main"{t.Fatal("lost original declaration owner")}
	}
	if len(result.Sites)!=13{t.Fatalf("unexpected physical call roster: %d",len(result.Sites))}
	item.Status="blocked_by_module"
	if got:=typedIRArchiveDiagnosticCallSites(l,entries,physical,name);got.Complete||len(got.Sites)!=0||got.Failure==""{
		t.Fatal("partial selected source call graph became complete")
	}
}
