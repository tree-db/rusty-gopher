package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func typedIROwnedBoolObserverNeutral(t *testing.T, body string)(*typedIROwnedBoolObserverCandidate,error){
	t.Helper()
	content:=[]byte("package neutral\ntype Cursor struct { marker int; visible bool; trouble error; alternate bool }\nfunc (c *Cursor) Healthy() bool { "+body+" }\n")
	fs:=token.NewFileSet()
	f,err:=parser.ParseFile(fs,"neutral.go",content,parser.SkipObjectResolution);if err!=nil{t.Fatal(err)}
	p:=&Package{}
	p.Files=[]*ast.File{f}
	p.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},FileVersions:map[*ast.File]string{}}
	cfg:=types.Config{GoVersion:"go1.26",Sizes:types.SizesFor("gc","amd64")}
	p.Type,err=cfg.Check("example.test/neutral",fs,p.Files,p.Info);if err!=nil{t.Fatal(err)}
	p.State=2
	owner:=p.Type.Scope().Lookup("Cursor").Type().(*types.Named)
	fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(p.Type,"Healthy").Obj().(*types.Func)
	return typedIROwnedBoolObserverCandidateFor(p,fs,map[*ast.File][]byte{f:content},fn,"generated_healthy","Child","crate::hand_operations::observations")
}

func TestTypedIROwnedBoolObserverCandidateSource(t *testing.T){
	proof,err:=typedIROwnedBoolObserverNeutral(t,"return c.visible && c.trouble == nil")
	if err!=nil{t.Fatal(err)}
	if proof.Declaration!="go.method/v1:example.test/neutral#Cursor.Healthy"||proof.BoolOrdinal!=1||proof.ErrorOrdinal!=2||proof.BoolField!="visible"||proof.ErrorField!="trouble"||
		!proof.NeedsIndependentLiveOwnerSnapshot||proof.GeneratedABI==proof.RetainedABI||proof.SnapshotABI==proof.GeneratedABI||
		!strings.Contains(proof.Rust,"crate::hand_operations::observations(parent, state)")||
		!strings.Contains(proof.Rust,"Outcome::Success((observer_snapshot.0 && observer_snapshot.1))"){t.Fatalf("different checked source candidate: %+v",proof)}
	alternate,err:=typedIROwnedBoolObserverNeutral(t,"return c.alternate && c.trouble == nil")
	if err!=nil||alternate.BoolOrdinal!=3||alternate.SnapshotABI==proof.SnapshotABI||alternate.GeneratedABI!=proof.GeneratedABI{t.Fatalf("independent field ABI binding: %+v %v",alternate,err)}
	for _,body:=range []string{"return c.visible || c.trouble == nil","return c.visible && c.trouble != nil","return c.trouble == nil && c.visible","c.visible=false; return c.visible && c.trouble == nil","return c.visible && nil == c.trouble"}{
		if candidate,err:=typedIROwnedBoolObserverNeutral(t,body);err==nil||candidate!=nil{t.Fatalf("unproved source accepted %q",body)}
	}
}

// Independently cross-check the checked declaration ID and both candidate
// ABI hashes against the existing ordinary contract constructor.
func TestTypedIROwnedBoolObserverCandidateContractAgreement(t *testing.T){
	dir:=t.TempDir()
	source:=[]byte("package main\ntype Cursor struct { visible bool; trouble error }\nfunc (c *Cursor) Healthy() bool { return c.visible && c.trouble == nil }\nfunc main(){ c:=Cursor{visible:true};println(c.Healthy()) }\n")
	if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/observer-contract\n\ngo 1.26.0\n"),0600);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(filepath.Join(dir,"main.go"),source,0600);err!=nil{t.Fatal(err)}
	p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal(err)}
	pkg:=p.SourcePackage(p.Function(p.Entry).Package)
	owner:=pkg.Type.Scope().Lookup("Cursor").Type().(*types.Named)
	fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
	captured:=map[*ast.File][]byte{}
	for _,f:=range pkg.Files{captured[f]=source}
	candidate,err:=typedIROwnedBoolObserverCandidateFor(pkg,p.Compiler.fs,captured,fn,"generated_healthy","Child","crate::hand_operations::observations")
	if err!=nil{t.Fatal(err)}
	for mode,want:=range map[string]string{"generated_method":candidate.GeneratedABI,"observe_scalar":candidate.RetainedABI}{
		original,err:=typedIROwnedLifecycleContractFor(p,owner,fn,mode,nil)
		if err!=nil||original.Declaration.ID!=candidate.Declaration||original.ABI!=want||original.Declaration.BodySHA256!=candidate.BodySHA256{t.Fatalf("different existing %s contract: %+v %v",mode,original,err)}
	}
}

