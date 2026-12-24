package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const diagnosticRustSourceFixture = `package main
func add(v int) int { return v+2 }
func apply(v int) int {
	f := func() int { return add(v) }
	return f()
}
func main(){ println(apply(4)) }
`

// Check the real emitter, without executing the valid input program or
// building generated Rust. The normal no-map path must emit identical
// ordinary project bytes, with only the optional receipt added.
func diagnosticRustSourceOutput(t *testing.T,wantMap bool)(*IRProgram,map[string][]byte){
	t.Helper()
	p:=diagnosticCheckedCommand(t,diagnosticRustSourceFixture)
	// This source has no external/stock imports. The ordinary stock
	// transaction still receives the actual running Go toolchain
	// profile and an empty selected stock import graph.
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("different ordinary diagnostic test graph: %v",err)}
	q,err:=inventory.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("different ordinary diagnostic test dynamic graph: %v",err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	if wantMap{
		capture,err:=newTypedIRRustSourceMapCapture(p,b)
		if err!=nil{t.Fatal(err)}
		if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
	}else if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
	return p,p.Compiler.files
}

func TestTypedIRRustSourceMapActualEmitterAndPhysicalCustody(t *testing.T){
	p,mapped:=diagnosticRustSourceOutput(t,true)
	_,plain:=diagnosticRustSourceOutput(t,false)
	raw,ok:=mapped[typedIRRustSourceMapPath]
	if !ok||len(mapped)!=len(plain)+1{t.Fatal("different optional Rust source-map outputs")}
	if _,exists:=plain[typedIRRustSourceMapPath];exists{t.Fatal("default output contains optional Rust source map")}
	for path,want:=range plain{
		if !bytes.Equal(mapped[path],want){t.Fatalf("ordinary output changed with source map: %s",path)}
	}
	m,err:=typedIRRustSourceMapDecode(raw)
	if err!=nil{t.Fatal(err)}
	if m.Scope!="emitted"||len(m.Files)!=1||len(m.Files[0].Ranges)!=3||len(m.Unmapped)!=1||
		m.Unmapped[0].Reason!="synthetic_lexical_frame"||len(m.Ownership.Files)!=len(plain){
		t.Fatalf("different actual original and synthetic emitted function census: %+v",m)
	}
	file:=m.Files[0]
	if file.Bytes!=nil||file.Path!="src/go/program.rs"||
		file.SHA256!=typedIRManualDigest(mapped[file.Path]){
		t.Fatal("different actual final emitted Rust source map identity")
	}
	for _,row:=range file.Ranges{
		if row.Ownership!=typedIRRustDiagnosticGeneratedBody||row.GoFile!="program.go"||row.GoSHA256!=typedIRManualDigest(p.Files[1].Source){
			t.Fatal("different actual checked Go source mapping")
		}
		name:=strings.TrimPrefix(row.DeclarationID,"go.func/v1:arbitrary/diagnostics#")
		if name=="add"||name=="apply"||name=="main"{
			original:=p.Files[1].Source[row.GoStart:row.GoEnd]
			rendered:=mapped[file.Path][row.Start:row.End]
			if !bytes.HasPrefix(original,[]byte("func "+name+"("))||
				!bytes.Contains(rendered,[]byte("_g_"+name+"(")){
				t.Fatalf("different actual emitted and original declaration bytes: %s",name)
			}
		}else{t.Fatalf("unexpected mapped original declaration: %s",row.DeclarationID)}
	}
	root:=t.TempDir()
	for path,body:=range mapped{
		name:=filepath.Join(root,filepath.FromSlash(path))
		if err=os.MkdirAll(filepath.Dir(name),0o755);err!=nil{t.Fatal(err)}
		if err=os.WriteFile(name,body,0o600);err!=nil{t.Fatal(err)}
	}
	checked,actual,err:=typedIRReadRustSourceMap(root)
	if err!=nil||len(checked.Files)!=1||len(actual)!=len(mapped)||
		!bytes.Equal(checked.Files[0].Bytes,mapped[file.Path]){
		t.Fatalf("different actual immutable Rust source-map snapshot: %v",err)
	}
	for path,body:=range actual{
		if !bytes.Equal(body,mapped[path]){t.Fatalf("different actual physical snapshot: %s",path)}
	}
	// A new unowned file or a changed mapped file is not the emitted
	// project. Verification observes it without deleting or repairing it.
	extra:=filepath.Join(root,"unowned.txt")
	if err=os.WriteFile(extra,[]byte("user file"),0o600);err!=nil{t.Fatal(err)}
	if _,_,err=typedIRReadRustSourceMap(root);err==nil{t.Fatal("accepted unowned project file")}
	if err=os.Remove(extra);err!=nil{t.Fatal(err)}
	path:=filepath.Join(root,filepath.FromSlash(file.Path))
	edited:=append(append([]byte(nil),mapped[file.Path]...),[]byte("// edit\n")...)
	if err=os.WriteFile(path,edited,0o600);err!=nil{t.Fatal(err)}
	if _,_,err=typedIRReadRustSourceMap(root);err==nil{t.Fatal("accepted stale physical Rust ranges")}
	live,err:=os.ReadFile(path)
	if err!=nil||!bytes.Equal(live,edited){t.Fatal("source-map verification changed edited source")}
}
