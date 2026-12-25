package compiler

import (
	"go/ast"
	"strconv"
	"testing"
)

func TestTypedIRArchiveDiagnosticActualStartupRoots(t *testing.T){
	source:="package main\n"+
		"var a = b+1\n"+
		"var b = value(2)\n"+
		"var left, right = pair()\n"+
		"var d, e = value(5), value(6)\n"+
		"var _ = value(7)\n"+
		"var zero int\n"+
		"var callback = func(){value(8)}\n"+
		"func value(x int) int{return x}\n"+
		"func pair()(int,int){return 3,4}\n"+
		"func init(){value(9)}\n"+
		"func init(){value(10)}\n"+
		"func main(){println(a,b,left,right,d,e,zero);callback()}\n"
	p:=diagnosticCheckedCommand(t,source)
	owner:=p.SourcePackage(1);l:=&typedIRLoader{c:p.Compiler};name:=owner.Type.Path();f:=owner.Files[0]
	files:=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{f:{logical:"program.go",raw:[]byte(source)}}
	item:=&typedIRArchiveDiagnosticSourcePackage{Package:name,Status:"source_typechecked"}
	var initIDs []string
	for _,node:=range f.Decls{
		d,ok:=node.(*ast.FuncDecl);if !ok{continue}
		row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,owner,f,files[f],d,name)
		if err!=nil{t.Fatal(err)}
		item.Declarations=append(item.Declarations,row)
		if row.Role=="init"{initIDs=append(initIDs,row.ID)}
	}
	out,entry,err:=typedIRArchiveDiagnosticPackageInitRoots(l,owner,item,files,name)
	if err!=nil||out.Status!="source_startup_roots_checked"||entry!="go.func/v1:"+name+"#main"||len(out.Initializers)!=7||
		len(out.InitFunctions)!=2||len(initIDs)!=2||out.InitFunctions[0]!=initIDs[0]||out.InitFunctions[1]!=initIDs[1]{
		t.Fatalf("different checked startup roots: %+v, %s, %v",out,entry,err)
	}
	want:=[]struct{rhs string;lhs []string}{
		{"value(2)",[]string{"b"}},{"b+1",[]string{"a"}},{"pair()",[]string{"left","right"}},
		{"value(5)",[]string{"d"}},{"value(6)",[]string{"e"}},{"value(7)",[]string{"_"}},{"func(){value(8)}",[]string{"callback"}},
	}
	for i,row:=range out.Initializers{
		if row.Index!=i||row.GoFile!="program.go"||row.GoSHA256!=externalSHA([]byte(source))||row.Start<0||
			row.End<=row.Start||row.End>len(source)||row.SHA256!=externalSHA([]byte(source[row.Start:row.End]))||
			source[row.Start:row.End]!=want[i].rhs||len(row.LHS)!=len(want[i].lhs){
			t.Fatalf("different actual checker init order: %+v want %+v",row,want[i])
		}
		for j,v:=range row.LHS{
			if v.Name!=want[i].lhs[j]||v.Type==""||v.GoStart<0||v.GoEnd<=v.GoStart||v.GoEnd>len(source)||
				source[v.GoStart:v.GoEnd]!=v.Name{t.Fatalf("different exact checked initializer LHS: %+v",v)}
		}
		// The physical source region ID matches the existing static
		// source call inventory's ValueSpec, not a synthetic callable.
		validRoot:=false
		for _,node:=range f.Decls{
			decl,ok:=node.(*ast.GenDecl);if !ok||decl.Tok.String()!="var"{continue}
			for _,spec:=range decl.Specs{
				v:=spec.(*ast.ValueSpec);tf:=l.c.fs.File(f.Pos())
				if row.Owner=="go.source-region/v1:"+name+"#program.go:"+strconv.Itoa(tf.Offset(v.Pos())){validRoot=true}
			}
		}
		if !validRoot{t.Fatal("different physical source root owner")}
	}
	saved:=owner.Info.InitOrder[0]
	owner.Info.InitOrder[0]=owner.Info.InitOrder[1]
	if _,_,e:=typedIRArchiveDiagnosticPackageInitRoots(l,owner,item,files,name);e==nil{t.Fatal("duplicate checker initializer became complete")}
	owner.Info.InitOrder[0]=saved
	item.Status="blocked_by_module"
	if _,_,e:=typedIRArchiveDiagnosticPackageInitRoots(l,owner,item,files,name);e==nil{t.Fatal("partial source startup roots became complete")}
}
