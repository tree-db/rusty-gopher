package compiler

// Actual neutral fixture entrypoint for the dedicated bridge-codegen
// qualification. This does not compile or run the Go application.
// Normal unit suite exercises unrelated checked source independently;
// this entrypoint is activated only with an explicit frozen source
// directory and fresh evidence destination.
import (
	"encoding/json"
	"go/types"
	"os"
	"path/filepath"
	"testing"
)

func TestTypedIROwnedLifecycleActualNeutralBridgeArtifact(t *testing.T){
	root:=os.Getenv("RUSTY_GOPHER_OWNED_BRIDGE_SOURCE")
	out:=os.Getenv("RUSTY_GOPHER_OWNED_BRIDGE_EVIDENCE")
	if root==""&&out==""{return}
	if root==""||out==""||!filepath.IsAbs(root)||!filepath.IsAbs(out){t.Fatal("explicit exact neutral source and evidence paths required")}
	for _,d:=range []string{root,out}{
		physical,err:=filepath.EvalSymlinks(d)
		info,e:=os.Stat(d)
		if err!=nil||physical!=d||e!=nil||!info.IsDir(){t.Fatal("different canonical source/evidence directory")}
	}
	if in(root,out)||in(out,root){t.Fatal("source and evidence must be disjoint")}
	pins:=map[string]string{
		"go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
		"roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
		"roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
		"cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
	}
	check:=func(){
		t.Helper()
		for name,sha:=range pins{
			path:=filepath.Join(root,filepath.FromSlash(name))
			info,err:=os.Lstat(path);canonical,e:=filepath.EvalSymlinks(path)
			raw,rerr:=os.ReadFile(path)
			if err!=nil||e!=nil||rerr!=nil||!info.Mode().IsRegular()||canonical!=path||typedIRManualDigest(raw)!=sha{
				t.Fatalf("different exact neutral original physical source %s",name)
			}
		}
	}
	check()
	p,err:=loadTypedIR(root,"./cmd/probe","omit")
	if err!=nil{t.Fatal(err)}
	pkg:=p.Compiler.pkgs["example.com/rosterprobe/roster"]
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.State!=2{t.Fatal("missing actual checked neutral roster")}
	scope:=pkg.Type.Scope()
	owner:=scope.Lookup("Roster").Type().(*types.Named)
	child:=scope.Lookup("RosterCursor").Type().(*types.Named)
	opts:=scope.Lookup("Options").Type().(*types.Named)
	input:=typedIROwnedLifecycleWrapperInput{Owner:owner,Child:child,HandModule:"crate::hand_operations",
		OwnerState:"crate::hand_operations::Roster",ChildState:"crate::hand_operations::Cursor",
		RecordCarriers:map[*types.Named]string{opts:"crate::hand_operations::Options"}}
	type row struct{
		Declaration typedIRDiagnosticDeclaration `json:"declaration"`
		ABI string `json:"abi_sha256"`
		Mode string `json:"mode"`
		Wrapper string `json:"wrapper,omitempty"`
		Hand string `json:"hand,omitempty"`
	}
	var rows []row
	for _,r:=range []struct{owner *types.Named;name,mode,role,hand string;derived *types.Named}{
		{owner,"Open","construct_owned","open","open",nil},
		{owner,"Read","read_owned","read","read",nil},
		{owner,"Has","read_owned","has","has",nil},
		{owner,"Cursor","derive_owned_interface","cursor","derive",child},
		{owner,"Close","retire_idempotent","close","close",nil},
		{child,"Read","read_owned","","",nil}, // delegated parent return, not rendered
		{child,"Has","read_owned","","",nil}, // delegated parent return, not rendered
		{child,"View","read_view","","",nil}, // no checked borrow proof yet
		{child,"Copy","generated_method","","",nil}, // no hand wrapper
		{child,"Next","write_error","next","next",nil},
		{child,"Seek","write_error","seek","seek",nil},
		{child,"Close","retire_idempotent","close_cursor","close_cursor",nil},
	}{
		var fn *types.Func
		if r.mode=="construct_owned"{fn=scope.Lookup(r.name).(*types.Func)}else{
			sel:=types.NewMethodSet(types.NewPointer(r.owner)).Lookup(r.owner.Obj().Pkg(),r.name)
			if sel==nil{t.Fatal("missing actual checked fixture method")};fn=sel.Obj().(*types.Func)
		}
		c,err:=typedIROwnedLifecycleContractFor(p,r.owner,fn,r.mode,r.derived)
		if err!=nil{t.Fatal(err)}
		input.Contracts=append(input.Contracts,c)
		rows=append(rows,row{c.Declaration,c.ABI,c.Mode,r.role,r.hand})
		if r.role!=""{input.Wrappers=append(input.Wrappers,typedIROwnedLifecycleWrapperSpec{c,r.role,r.hand})}
	}
	artifact,err:=typedIROwnedLifecycleRenderCandidate(p,input)
	if err!=nil{t.Fatal(err)}
	if len(artifact.DeclarationIDs)!=8||len(artifact.Roots)!=2{t.Fatal("different actual neutral bridge scope")}
	if err=p.checkSourceSnapshot();err!=nil{t.Fatal(err)}
	check()
	receipt,err:=json.MarshalIndent(struct{
		Schema string `json:"schema"`
		Source map[string]string `json:"source_sha256"`
		Roots []string `json:"source_error_roots"`
		Rows []row `json:"checked_contracts"`
		Emitted []string `json:"emitted_declarations"`
		RustSHA256 string `json:"rust_sha256"`
		OrdinaryCallerEmitted bool `json:"ordinary_caller_emitted"`
		InterfaceEmitted bool `json:"interface_emitted"`
		RootInitializationEmitted bool `json:"root_initialization_emitted"`
	}{"go2rust-owned-resource-wrapper-candidate/v1",pins,artifact.Roots,rows,artifact.DeclarationIDs,typedIRManualDigest(artifact.Rust),false,false,false},"","  ")
	if err!=nil{t.Fatal(err)}
	for name,raw:=range map[string][]byte{"generated_resource.rs":artifact.Rust,"wrapper-receipt.json":append(receipt,'\n')}{
		f,err:=os.OpenFile(filepath.Join(out,name),os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600)
		if err!=nil{t.Fatal(err)}
		n,werr:=f.Write(raw);cerr:=f.Close()
		if n!=len(raw)||werr!=nil||cerr!=nil{t.Fatal("incomplete exact candidate artifact")}
	}
}
