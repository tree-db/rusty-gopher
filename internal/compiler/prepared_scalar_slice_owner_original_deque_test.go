//go:build rg_original_scalar_slice_owner_deque

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedGammazeroDequeRetainsCompleteTypedRingOwner(t *testing.T) {
	root:=os.Getenv("GO2RUST_PINNED_GAMMAZERO_DEQUE_SOURCE")
	if root==""{t.Fatal("explicit authentic original Deque fixture is required")}
	pins:=map[string]string{
		"deque.go":"9f7e0dd21fc2a69768efff10bc0047557d2282bd6524c1e63e0260717d5a15cd",
		"doc.go":"0a67253319552d8152f3b22bfcc94c9eba06335efaa8bd9e3d2527ed9233ee7b",
		"deque_test.go":"1c76ecaf52d4f8692cdfc28ef4217828a2b73c9fc9b698934d0fdb8c46bfa91f",
	}
	fs:=token.NewFileSet()
	parsed:=map[string]*ast.File{}
	for _,name:=range []string{"deque.go","doc.go","deque_test.go"}{
		path:=filepath.Join(root,name)
		raw,err:=os.ReadFile(path)
		if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=pins[name]{
			t.Fatalf("the unchanged original fixture %s is required: %v",name,err)
		}
		file,err:=parser.ParseFile(fs,path,raw,parser.ParseComments)
		if err!=nil{t.Fatal(err)}
		parsed[name]=file
	}
	info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
		Instances:map[*ast.Ident]types.Instance{},Implicits:map[ast.Node]types.Object{}}
	files:=[]*ast.File{parsed["deque.go"],parsed["doc.go"],parsed["deque_test.go"]}
	cfg:=types.Config{Importer:importer.Default(),Sizes:types.SizesFor("gc","amd64")}
	typed,err:=cfg.Check("github.com/gammazero/deque",fs,files,info)
	if err!=nil{t.Fatal(err)}
	obj,_:=typed.Scope().Lookup("Deque").(*types.TypeName)
	if obj==nil{t.Fatal("authentic named generic record missing")}
	origin,_:=obj.Type().(*types.Named)
	p:=&Package{GoPackage:GoPackage{ImportPath:typed.Path(),Name:typed.Name()},Type:typed,Info:info,Files:files[:2]}
	providers:=map[types.BasicKind]*preparedScalarSliceOwnerModule{}
	for _,kind:=range []types.BasicKind{types.Int,types.String,types.Int32}{
		t.Run(types.Typ[kind].Name(),func(t *testing.T){
			inst,err:=types.Instantiate(nil,origin,[]types.Type{types.Typ[kind]},true)
			if err!=nil{t.Fatal(err)}
			layout:=checkedPreparedScalarSliceOwner(inst)
			if layout==nil||layout.slot.Name()!="buf"||len(layout.ints)!=4{
				t.Fatal("actual generic slice and four integer fields must be retained")
			}
			body:=layout.rustDecl("g_Deque_candidate")
			if !strings.Contains(body,"g_buf: crate::go_slice::Slice<"+layout.rustElement+">")||
				!strings.Contains(body,"g_head: i64")||!strings.Contains(body,"g_tail: i64")||
				!strings.Contains(body,"g_count: i64")||!strings.Contains(body,"g_minCap: i64"){
				t.Fatal("the concrete layout lost real original fields")
			}
			plan:=prepareScalarSliceOwnerModule(p,layout)
			if plan==nil||len(plan.methods)!=25{t.Fatal("the complete actual source method census must be prepared without an omit or runtime substitution")}
			providers[kind]=plan
			byName:=map[string]*scalarSliceOwnerBodyFacts{}
			for f,m:=range plan.methods{byName[f.Name()]=m}
			output:=plan.renderMethods("g_Deque_candidate")
			if len(output)!=25 {t.Fatal("the complete real typed production bodies must render together, without replacing the data structure")}
			rendered:=map[string]string{}
			for f,m:=range plan.methods{
				body:=output[m.decl]
				if body==""||!strings.Contains(body,"fn "+name(f.Name())+"("){t.Fatal("missing exact original rendered source body",f.Name())}
				rendered[f.Name()]=body
			}
			ordered:=func(body string,tokens ...string){
				for _,token:=range tokens {
					i:=strings.Index(body,token)
					if i<0{t.Fatal("missing actual rendered source operation in order",token)}
					body=body[i+len(token):]
				}
			}
			ordered(rendered["PushBack"],"::g_growIfFull(_g_owner.clone())","let _g_target_buf",
				"let _g_target_index",".set(","::g_next(_g_owner.clone()","g_tail =","g_count","wrapping_add(1i64)")
			ordered(rendered["Cap"],"_g_owner.is_nil()","return 0i64","_g_owner.with(|v| v.g_buf.clone())")
			ordered(rendered["Len"],"_g_owner.is_nil()","return 0i64","_g_owner.with(|v| v.g_count)")
			ordered(rendered["Swap"],"::g_checkRange(","::g_checkRange(","let _g_target_buf",
				"let _g_target_index","let _g_target_buf","let _g_target_index","let _g_rhs",
				".get(","let _g_rhs",".get(",".set(",".set(")
			ordered(rendered["Index"],"::g_Len(_g_owner.clone())","loop {","get(","_g_pred.as_deref_mut()")
			if strings.Count(rendered["resize"],".copy_from(")!=3||strings.Count(rendered["resize"],".view(")!=4||
				!strings.Contains(rendered["resize"],"::make(")||!strings.Contains(rendered["Rotate"],".wrapping_rem(")||
				!strings.Contains(rendered["Clear"],"Default::default()")||
				!strings.Contains(rendered["checkRange"],"crate::go_typed_panic::panic_builtin_str("){
				t.Fatal("the original real resize, signed rotation, zero and diagnostic source operations must remain")
			}
			if byName["Cap"].nilComparisons!=1||byName["Len"].nilComparisons!=1||
				byName["Index"].predicateCalls!=1||byName["RIndex"].predicateCalls!=1||
				byName["resize"].copies!=3||byName["resize"].allocations!=1||byName["resize"].subslices!=4||
				byName["Swap"].swaps!=1||byName["Insert"].swaps!=2||byName["Remove"].swaps!=2||
				byName["checkRange"].panicCalls!=1||byName["checkRange"].diagnosticCalls!=1||
				byName["PopFront"].panicCalls!=1||byName["PopBack"].panicCalls!=1||
				byName["Rotate"].loops!=2||byName["Clear"].loops!=1{
				t.Fatal("actual nil, predicate, copying, swap, diagnostic and loop sites must remain distinct")
			}
		})
	}

	// The future first ordinary qualifier selects only these unchanged
	// bounded positive originals. The complete test file and all other
	// originals remain in the typed input; no adverse cases are executed.
	wanted:=map[string][]string{
		"TestEmpty":{"Len","Cap","Index","RIndex"},
		"TestNil":{"Len","Cap","Rotate","Index","RIndex"},
		"TestFrontBack":{"PushBack","Front","Back","PopFront","PopBack"},
		"TestGrowShrinkBack":{"Len","PushBack","PopBack"},
		"TestGrowShrinkFront":{"Len","PushBack","PopFront"},
		"TestSimple":{"PushBack","Front","Back","PopFront","Clear","PushFront"},
		"TestBufferWrap":{"PushBack","PopFront","Front"},
		"TestBufferWrapReverse":{"PushFront","PopBack","Back"},
	}
	tests,selected:=0,0
	for _,raw:=range parsed["deque_test.go"].Decls{
		d,_:=raw.(*ast.FuncDecl)
		if d==nil||!looksLikeGoTest(d.Name.Name,"Test"){continue}
		tests++
		want:=wanted[d.Name.Name]
		if want==nil{continue}
		selected++
		seen:=map[string]bool{}
		ast.Inspect(d.Body,func(n ast.Node)bool{
			call,_:=n.(*ast.CallExpr)
			if call==nil{return true}
			sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if sel==nil{return true}
			pick:=info.Selections[sel]
			if pick==nil||pick.Kind()!=types.MethodVal{return true}
			receiver,_:=mutableNamedRecord(pick.Recv())
			if receiver==nil||receiver.Origin()!=origin{return true}
			f,_:=pick.Obj().(*types.Func)
			if f==nil||f.Pkg()!=typed||receiver.TypeArgs().Len()!=1||len(pick.Index())!=1{
				t.Fatal("actual direct constructor owner method identity lost")
			}
			argument:=receiver.TypeArgs().At(0)
			expected:=types.Typ[types.Int]
			if d.Name.Name=="TestEmpty"||d.Name.Name=="TestFrontBack"{expected=types.Typ[types.String]}
			if !types.Identical(argument,expected){t.Fatal("unexpected first-cohort concrete owner specialization")}
			seen[f.Name()]=true
			return true
		})
		for _,name:=range want{
			if !seen[name]{t.Fatal("missing genuine original call",d.Name.Name,name)}
		}
		kind:=types.Int
		if d.Name.Name=="TestEmpty"||d.Name.Name=="TestFrontBack"{kind=types.String}
		owner,rootBody:=prepareScalarSliceOwnerRoot(providers[kind],parsed["deque_test.go"],d,"g_Deque_candidate")
		if owner==nil||rootBody==""{t.Fatal("the unchanged finite original test root body must prepare",d.Name.Name)}
		for _,token:=range []string{"#[test]","fn "+name(d.Name.Name)+"()","_g_failed.set(true)","})();","assert!(!_g_failed.get()"}{
			if !strings.Contains(rootBody,token){t.Fatal("actual original root lost ordinary failure or harness shape",d.Name.Name,token)}
		}
		if d.Name.Name=="TestNil"{
			if !owner.nilOwner||!strings.Contains(rootBody,"Ptr::<g_Deque_candidate>::default()"){t.Fatal("nil original owner must remain nil")}
		}else if owner.nilOwner||!strings.Contains(rootBody,"Ptr::new(g_Deque_candidate::default())"){
			t.Fatal("ordinarily constructed or addressable local owner must retain one live pointer slot")
		}
		for _,method:=range want{
			if !strings.Contains(rootBody,"::"+name(method)+"("){t.Fatal("missing actual rendered root method",d.Name.Name,method)}
		}
		if d.Name.Name=="TestEmpty"||d.Name.Name=="TestNil"{
			if strings.Count(rootBody,"Some(&mut |_g_pred_item:")!=2{t.Fatal("actual constant predicate literals must be retained, not omitted")}
		}
		if d.Name.Name=="TestGrowShrinkBack"||d.Name.Name=="TestGrowShrinkFront"{
			if !strings.Contains(rootBody,"_g_owner.with(|v| v.g_buf.len())")||strings.Count(rootBody,"while ")!=2{
				t.Fatal("actual growth/shrink roots must observe the real buffer and execute their two counted loops")
			}
		}
	}
	if tests!=29||selected!=len(wanted){t.Fatal("the original unit roster or selected safe finite cohort changed")}
}
