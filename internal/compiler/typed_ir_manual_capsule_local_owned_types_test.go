package compiler

// Actual ordinary checked-source/graph qualification of the generic
// capsule candidate census and pure dormant-declaration observer
// boundary. No capsule plan, resource shell, opaque terminal, provider
// or final no-independent-private-layout receipt is manufactured.

import (
	"go/ast"
	"runtime"
	"strings"
	"testing"
)

func typedIRManualCapsuleLocalOwnedNeutralProgram(t *testing.T,tail string)(
	*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,*typedIRManualCapsuleLocalOwnedTypes){
	t.Helper()
	src:=strings.Replace(typedIRManualOrdinaryOwnedNeutralSource,"package cabinet","package main",1)+
		"\nfunc(s *shelf) peek(id uint32)uint32 { v:=s.entries[id];return uint32(len(v.bytes)) }\n"+
		"func main(){s:=allocate();println(s.add(1));"+tail+";println(s.finish()==nil)}\n"
	p:=diagnosticCheckedCommand(t,src)
	if len(p.Packages)!=2||len(p.Files)!=2{t.Fatal("different actual neutral original owner")}
	pkg:=p.SourcePackage(p.Packages[1].ID)
	file:=p.Files[1]
	if pkg==nil||file.AST==nil||file.Source==nil{t.Fatal("missing actual checked neutral owner source")}
	c:=p.Compiler
	raw:=file.Source
	digest:=typedIRManualDigest(raw)
	pin:=func(n ast.Node)string{
		_,_,hash,err:=typedIRManualResourceRegion(c,file.AST,raw,n)
		if err!=nil{t.Fatal(err)}
		return hash
	}
	decls:=map[string]*ast.FuncDecl{}
	specs:=map[string]*ast.TypeSpec{}
	for _,node:=range file.AST.Decls{
		switch x:=node.(type){
		case *ast.FuncDecl:decls[x.Name.Name]=x
		case *ast.GenDecl:for _,entry:=range x.Specs{if ts,ok:=entry.(*ast.TypeSpec);ok{specs[ts.Name.Name]=ts}}
		}
	}
	rows:=[]typedIRManualOrdinaryOwnedTypeSpec{{Type:"packet",GoFile:file.Path,GoSHA256:digest,TypeSHA256:pin(specs["packet"])}}
	spec:=typedIRManualLocalResourceSpec{Kind:typedIRManualLocalResourceKind,Package:pkg.ImportPath,Type:"shelf",
		GoFile:file.Path,GoSHA256:digest,TypeSHA256:pin(specs["shelf"]),OwnedTypes:rows,
		Callbacks:[]typedIRManualLocalResourceSourceMemberSpec{},CallbackCalls:[]typedIRManualLocalResourceCallbackCallSpec{}}
	for _,v:=range []struct{role,mode string}{{"allocate","construct"},{"add","operation"},{"finish","retire"}}{
		d:=decls[v.role]
		if d==nil{t.Fatal("missing actual selected source declaration")}
		spec.Operations=append(spec.Operations,typedIRManualLocalResourceOperationSpec{
			Role:v.role,Mode:v.mode,Function:v.role,GoFile:file.Path,GoSHA256:digest,
			DeclarationSHA256:pin(d),BodySHA256:pin(d.Body),RustFile:v.role+".rs",RustSHA256:strings.Repeat("1",64)})
	}
	sub:=decls["insert"]
	spec.OwnedBodies=[]typedIRManualLocalResourceSourceMemberSpec{{Role:"insert",Function:"insert",GoFile:file.Path,
		GoSHA256:digest,DeclarationSHA256:pin(sub),BodySHA256:pin(sub.Body)}}
	files:=map[*ast.File]typedIRManualResourceSourceFile{file.AST:{Path:file.Path,Source:raw}}
	source,err:=typedIRManualLocalResourceCheckedOwner(c,pkg,spec,files)
	if err!=nil{t.Fatal(err)}
	candidate,err:=typedIRManualCapsuleLocalOwnedTypesCheckedSource(c,nil,source,rows,files)
	if err!=nil||candidate==nil||len(candidate.candidates)!=1||candidate.candidates[0].decl!=decls["peek"]||
		len(candidate.candidates[0].uses)==0||!candidate.ownedTypeSpec(specs["packet"])||
		candidate.containsNode(decls["peek"])||candidate.verifiedProgram!=nil{
		t.Fatalf("different exact neutral private type/dormant source candidate: %v",err)
	}
	// Ordinary original code remains ordinary code, including the
	// actual shelf/packet layout and chosen operations. Only the
	// independent no-entry declaration fence below is qualified.
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inv,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inv.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected actual neutral dynamic roots: %v",err)}
	q,err:=inv.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected actual neutral method roots: %v",err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	if p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualResourcePlan!=nil||
		candidate.source.program!=nil||candidate.verifiedProgram!=nil{t.Fatal("ordinary test unexpectedly received resource authority")}
	return p,b,q,candidate
}

func TestTypedIRManualCapsuleOwnedPrivateLayoutActualCandidateGraph(t *testing.T){
	for _,row:=range []struct{name,tail string;want bool}{
		{"unentered_original_observer","println(0)",true},
		{"entered_original_observer","println(s.peek(1))",false},
	}{
		t.Run(row.name,func(t *testing.T){
			p,b,q,candidate:=typedIRManualCapsuleLocalOwnedNeutralProgram(t,row.tail)
			if _,err:=candidate.receipt();err==nil{t.Fatal("source-only candidate fabricated final capsule layout receipt")}
			err:=candidate.verifyDormantOriginalObservers(p,b,q)
			if row.want!=(err==nil){t.Fatalf("different actual original candidate graph refusal: %v",err)}
			_,entered:=b.Graph.concreteOrigin(candidate.candidates[0].origin,nil)
			if entered==row.want{t.Fatal("different actual ordinary candidate instance census")}
		})
	}
}

func TestTypedIRManualCapsuleOwnedPrivateLayoutRefusesOtherSourceMetadata(t *testing.T){
	for _,tail:=range []string{"\nvar dormant *packet\n","\ntype wrapper struct { p *packet }\n"}{
		c,s,rows,files:=typedIRManualOrdinaryOwnedNeutralChecked(t,typedIRManualOrdinaryOwnedNeutralSource+tail,"packet")
		if got,err:=typedIRManualCapsuleLocalOwnedTypesCheckedSource(c,nil,s,rows,files);got!=nil||err==nil{
			t.Fatal("unrelated original global/type metadata was classified as dormant private resource layout")
		}
	}
}
