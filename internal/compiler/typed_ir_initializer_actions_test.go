package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func typedIRLargeInitFixture()map[string]string{
	var a,b strings.Builder
	a.WriteString("package main\n")
	b.WriteString("package main\n")
	for n:=0;n<48;n++{
		out:=&a;if n>=24{out=&b}
		fmt.Fprintf(out,"var a%d = [128]int{",n)
		for j:=0;j<128;j++{fmt.Fprintf(out,"%d,",n*128+j)}
		out.WriteString("}\n")
	}
	a.WriteString("type Row struct { V int; W [2]int }\nvar alias = root\nvar root = &Row{V:3,W:[2]int{4,5}}\nvar other = &Row{V:3,W:[2]int{4,5}}\n")
	b.WriteString("var samples = []*Row{root,other}\nvar lookup = map[string]*Row{\"root\":root,\"other\":other}\n")
	b.WriteString("func main(){alias.V=17; println(a0[2],a47[127],samples[0].V,other.V,lookup[\"root\"]==root,root!=other)}\n")
	return map[string]string{"go.mod":"module example.test/largeinit\n\ngo 1.23\n","a.go":a.String(),"b.go":b.String()}
}

// The physical ordinary source is closed for both direct IR and linked
// production tests. No fixture file may be rewritten during translation.
func typedIRLargeInitWriteFixture(t *testing.T,source map[string]string)(string,map[string][]byte,func(*testing.T)){
	t.Helper()
	dir,err:=filepath.EvalSymlinks(t.TempDir())
	if err!=nil||!filepath.IsAbs(dir){t.Fatal("noncanonical large ordinary fixture",dir,err)}
	inputs:=make(map[string][]byte,len(source))
	for name,raw:=range source{
		if !filepath.IsLocal(name)||filepath.Base(name)!=name||raw==""{t.Fatal("different ordinary source input",name)}
		path:=filepath.Join(dir,name);data:=[]byte(raw)
		if err=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
		inputs[path]=data
	}
	verify:=func(t *testing.T){
		t.Helper()
		entries,err:=os.ReadDir(dir)
		if err!=nil||len(entries)!=len(inputs){t.Fatal("different large ordinary source roster",err)}
		for _,entry:=range entries{
			path:=filepath.Join(dir,entry.Name());want,ok:=inputs[path]
			info,err:=os.Lstat(path)
			if err!=nil||!ok||!info.Mode().IsRegular()||info.Mode().Perm()!=0600{t.Fatal("different physical large ordinary source",path,err)}
			raw,err:=os.ReadFile(path)
			if err!=nil||!bytes.Equal(raw,want){t.Fatal("changed large ordinary source",path,err)}
		}
	}
	verify(t)
	t.Cleanup(func(){verify(t)})
	return dir,inputs,verify
}

func typedIRLargeInitLoad(t *testing.T,source map[string]string,readable bool)(*IRProgram,*IRFunction,*typedIRInstanceBindings,*typedIRInterfacePlanner){
	t.Helper()
	dir,_,_:=typedIRLargeInitWriteFixture(t,source)
	p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("ordinary source load",err)}
	p.Compiler.typedIRReadableModules=readable;p.Compiler.typedIRReadableLocals=readable
	b,planner:=typedIRLocalReusablePrepare(t,p)
	var owner *IRFunction
	for _,f:=range p.Functions{if f!=nil&&f.InitOwner{
		if owner!=nil{t.Fatal("more than one ordinary fixture initializer")};owner=f
	}}
	if owner==nil{t.Fatal("missing live checked fixture initializer")}
	return p,owner,b,planner
}

func typedIRLargeInitCopy(p *IRProgram,f *IRFunction)(*IRProgram,*IRFunction){
	q:=*p;g:=*f
	q.Packages=append([]IRPackage(nil),p.Packages...)
	q.Types=append([]IRType(nil),p.Types...)
	q.Functions=append([]*IRFunction(nil),p.Functions...)
	q.funcBySymbol=make(map[IRSymbolID]*IRFunction,len(p.funcBySymbol))
	for id,fn:=range p.funcBySymbol{q.funcBySymbol[id]=fn}
	q.funcBySymbol[f.Symbol]=&g
	for n,fn:=range q.Functions{if fn==f{q.Functions[n]=&g}}
	g.Blocks=append([]IRBlock(nil),f.Blocks...)
	g.Blocks[1].Instrs=append([]IRInstr(nil),f.Blocks[1].Instrs...)
	for n:=range g.Blocks[1].Instrs{
		i:=&g.Blocks[1].Instrs[n]
		i.Inputs=append([]IRValueID(nil),i.Inputs...)
		i.Results=append([]IRValueID(nil),i.Results...)
		i.Places=append([]IRPlaceID(nil),i.Places...)
		i.CompositeKeys=append(i.CompositeKeys[:0:0],i.CompositeKeys...)
		for n:=range i.CompositeKeys{i.CompositeKeys[n]=append([]int(nil),i.CompositeKeys[n]...)}
	}
	g.Values=append([]IRValue(nil),f.Values...)
	g.Places=append([]IRPlace(nil),f.Places...)
	return &q,&g
}

func TestTypedIRLargeOrdinaryInitializerActionEmission(t *testing.T){
	t.Setenv("CGO_ENABLED","0")
	typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
	source:=typedIRLargeInitFixture()
	var manifest []byte
	for _,readable:=range []bool{false,true}{
		t.Run(fmt.Sprintf("readable_%t",readable),func(t *testing.T){
			p,f,b,planner:=typedIRLargeInitLoad(t,source,readable)
			e:=irRustEmitter{p:p,fn:f,interfaces:planner}
			actions:=planTypedIRInitializerActions(e,f)
			if actions==nil||len(actions.actions)!=53||len(f.Values)-1<typedIRInitializerActionThreshold{
				t.Fatalf("actual large source owner not eligible: values=%d init=%d",len(f.Values)-1,len(p.Packages[f.Package].InitOrder))
			}
			// The fixture deliberately declares alias before root. The checked
			// dependency order, rather than lexical declaration order, must
			// initialize root first; the actual linked mutation through alias
			// in the other test observes the resulting shared pointer.
			pkg:=p.Packages[f.Package]
			alias,aliasOK:=pkg.Source.Type.Scope().Lookup("alias").(*types.Var)
			root,rootOK:=pkg.Source.Type.Scope().Lookup("root").(*types.Var)
			if !aliasOK||!rootOK||alias==nil||root==nil||!alias.Pos().IsValid()||!root.Pos().IsValid()||alias.Pos()>=root.Pos(){t.Fatal("fixture lost lexical alias-before-root order")}
			aliasIndex,rootIndex:=-1,-1
			for index,init:=range pkg.Source.Info.InitOrder{
				if init==nil||len(init.Lhs)!=1{t.Fatal("different checked fixture initializer",index)}
				if init.Lhs[0]==alias{aliasIndex=index}
				if init.Lhs[0]==root{rootIndex=index}
			}
			if rootIndex<0||aliasIndex<=rootIndex||aliasIndex>=len(actions.actions)||
				actions.actions[rootIndex].symbol!=p.symbolIDs[root]||actions.actions[aliasIndex].symbol!=p.symbolIDs[alias]{t.Fatal("actual checked dependency order not preserved in helper plan",rootIndex,aliasIndex)}
			maxValues,total:=0,0
			for _,a:=range actions.actions{
				total+=len(a.values);if len(a.values)>maxValues{maxValues=len(a.values)}
			}
			if total!=len(f.Values)-1||maxValues>150||maxValues*20>=total{
				t.Fatalf("actual action split geometry total=%d max=%d",total,maxValues)
			}
			// Copied source/physical controls keep the actual compiler graph
			// intact; no malformed copy is executed or emitted.
			original:=append([]IRInstr(nil),f.Blocks[1].Instrs...)
			q,g:=typedIRLargeInitCopy(p,f)
			copiedEmitter:=e;copiedEmitter.p,copiedEmitter.fn=q,g
			intact:=planTypedIRInitializerActions(copiedEmitter,g)
			if intact==nil||!reflect.DeepEqual(intact.actions,actions.actions){t.Fatal("intact detached ordinary initializer changed action geometry")}
			first,second:=actions.actions[0],actions.actions[1]
			controls:=map[string]func(*IRProgram,*IRFunction){
				"cross_action":func(_ *IRProgram,g *IRFunction){
					i:=&g.Blocks[1].Instrs[second.end-1];i.Inputs[0]=first.values[len(first.values)-1]
				},
				"duplicate_definition":func(_ *IRProgram,g *IRFunction){
					g.Blocks[1].Instrs[second.start].Results[0]=first.values[0]
				},
				"wrong_root":func(_ *IRProgram,g *IRFunction){
					g.Blocks[1].Instrs[second.end-1].Places[0]=g.Blocks[1].Instrs[first.end-1].Places[0]
				},
				"hidden_place_operand":func(_ *IRProgram,g *IRFunction){
					id:=g.Blocks[1].Instrs[second.end-1].Places[0];g.Places[id].Base=first.values[0]
				},
				"hidden_callee":func(_ *IRProgram,g *IRFunction){g.Blocks[1].Instrs[second.start].Callee=first.values[0]},
				"hidden_capture":func(_ *IRProgram,g *IRFunction){g.Captures=[]IRSymbolID{first.symbol}},
				"example_capture_mode":func(q *IRProgram,_ *IRFunction){q.exampleSourceProofMode=true},
				"hidden_select":func(_ *IRProgram,g *IRFunction){g.Blocks[1].Instrs[second.start].SelectCases=[]IRSelectionCase{{Channel:first.values[0]}}},
				"stale_composite_key":func(_ *IRProgram,g *IRFunction){
					for k:=second.start;k<second.end;k++{i:=&g.Blocks[1].Instrs[k];if i.Op==IRComposite&&len(i.CompositeKeys)>1{i.CompositeKeys[1][0]=i.CompositeKeys[0][0];return}}
					t.Fatal("missing actual neutral second composite")
				},
				"typed_nil_registry":func(q *IRProgram,g *IRFunction){
					id:=g.Values[g.Blocks[1].Instrs[second.start].Results[0]].Type;q.Types[id].Go=(*types.Basic)(nil)
				},
				"unsupported_effect":func(_ *IRProgram,g *IRFunction){g.Blocks[1].Instrs[second.start].Op=IRCall},
				"branch":func(_ *IRProgram,g *IRFunction){g.Blocks[1].Term.Kind=IRJump;g.Blocks[1].Term.Targets=[]IRBlockID{1}},
				"source_order":func(q *IRProgram,g *IRFunction){
					pkg:=&q.Packages[g.Package];order:=append(pkg.InitOrder[:0:0],pkg.InitOrder...);order[0],order[1]=order[1],order[0];pkg.InitOrder=order
				},
				"unused_value":func(_ *IRProgram,g *IRFunction){
					v:=g.Values[len(g.Values)-1];v.ID=IRValueID(len(g.Values));g.Values=append(g.Values,v)
				},
			}
			for name,mutate:=range controls{
				q,g:=typedIRLargeInitCopy(p,f);mutate(q,g)
				c:=e;c.p,c.fn=q,g
				if planTypedIRInitializerActions(c,g)!=nil{t.Fatalf("accepted copied %s",name)}
			}
			if !reflect.DeepEqual(original,f.Blocks[1].Instrs)||planTypedIRInitializerActions(e,f)==nil{t.Fatal("actual owner changed during copied controls")}
			var modules *typedIRReadableModulePlan
			if readable{
				var err error
				modules,err=planTypedIRReadableModules(p,b,nil,nil);if err!=nil||modules==nil{t.Fatal("actual readable package mapping",err)}
			}
			if err:=emitTypedIR(p,planner);err!=nil{t.Fatal("actual ordinary large initializer source emission",err)}
			if p.readableModulePlan!=nil{t.Fatal("readable mapping leaked")}
			path:="src/go/"+strings.TrimSuffix(p.Files[f.File].Path,".go")+".rs"
			raw:=string(p.Compiler.files[path])
			var wrapper strings.Builder
			fmt.Fprintf(&wrapper,"pub fn %s() -> () {\n",e.unqualified(f.Symbol))
			for n:=range actions.actions{fmt.Fprintf(&wrapper,"%s();\n",typedIRInitializerActionName(f,n))}
			wrapper.WriteString("}\n")
			if strings.Count(raw,wrapper.String())!=1{t.Fatal("actual wrapper calls or chronological order changed")}
			// Rejoin each actual emitted helper to original physical
			// instruction rows and all ordinary value declarations. The
			// normal readable package planner is temporarily reinstalled
			// only for this exact comparison of the ordinary operands.
			p.readableModulePlan=modules
			defer func(){p.readableModulePlan=nil}()
			for n,a:=range actions.actions{
				name:=typedIRInitializerActionName(f,n)
				if strings.Count(raw,name+"(")!=2{t.Fatalf("different wrapper/definition count for %s",name)}
				var exact strings.Builder
				fmt.Fprintf(&exact,"fn %s() -> () {\n",name)
				for _,id:=range a.values{
					typ:=f.Values[id].Type;rt,err:=e.rustType(typ);if err!=nil{t.Fatal(err)}
					z,err:=e.zero(typ);if err!=nil{t.Fatal(err)}
					fmt.Fprintf(&exact,"let mut %s: %s = %s;\n",e.value(id),rt,z)
				}
				for index:=a.start;index<a.end;index++{
					e.block,e.instructionIndex=f.Entry,index
					code,err:=e.instruction(f.Blocks[1].Instrs[index]);if err!=nil{t.Fatal(err)}
					exact.WriteString(code)
				}
				exact.WriteString("}\n")
				if strings.Count(raw,exact.String())!=1{t.Fatalf("actual helper does not contain exact ordinary rows %s",name)}
			}
			if manifest==nil{manifest=append([]byte(nil),p.Compiler.files["go2rust-manifest.json"]...)}else if !bytes.Equal(manifest,p.Compiler.files["go2rust-manifest.json"]){t.Fatal("source mapping manifest changed")}
			t.Logf("INITIALIZER_ACTION_EMISSION readable=%t values=%d max=%d actions=%d copied=%d",readable,total,maxValues,len(actions.actions),len(controls))
		})
	}
	// Small ordinary initializers retain the original presentation.
	p,f,_,planner:=typedIRLargeInitLoad(t,map[string]string{"go.mod":"module example.test/largeinit\n\ngo 1.23\n","main.go":"package main\nvar a=[2]int{1,2};var b=[2]int{3,4};func main(){println(a[0],b[0])}\n"},false)
	if planTypedIRInitializerActions(irRustEmitter{p:p,fn:f,interfaces:planner},f)!=nil{t.Fatal("small ordinary path became segmented")}
	if err:=emitTypedIR(p,planner);err!=nil{t.Fatal(err)}
	raw:=string(p.Compiler.files["src/go/main.rs"])
	if strings.Contains(raw,"__rg_init_action_")||!strings.Contains(raw,"invalid Go IR program counter"){t.Fatal("small original initializer lost baseline presentation")}
}


// Both ordinary production layout paths must produce and link the actual
// same two source counterparts, with the segmented initializer present.
// The existing parity harness builds fresh native Go and standard offline
// Rust Debug/Release, runs all three in isolation and compares exact streams.
func TestTypedIRLargeOrdinaryInitializerLinkedParity(t *testing.T){
	t.Setenv("CGO_ENABLED","0")
	typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
	const expected = "2 6143 17 3 true true\n"
	for _,readable:=range []bool{false,true}{
		t.Run(fmt.Sprintf("readable_%t",readable),func(t *testing.T){
			source:=typedIRLargeInitFixture()
			want:=expected
			typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,1,"",&want,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
				dir,inputs,verifyInput:=typedIRLargeInitWriteFixture(t,source)
				linked:=[]string{"src/go/a.rs","src/go/b.rs"}
				return typedIRNumericParityLinkedFixture{root:dir,inputs:inputs,mainRust:linked[1],linkedRust:linked,verifyEmission:func(t *testing.T,generated string){
					t.Helper()
					verifyInput(t)
					raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
					var m struct{Schema,Backend string;Files []Entry}
					if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=2{t.Fatal("different actual large ordinary source manifest",err)}
					expectedPaths:=map[string]string{"a.go":linked[0],"b.go":linked[1]}
					seen:=map[string]bool{}
					helpers,occurrences,owners:=0,0,0
					for _,row:=range m.Files{
						rust,ok:=expectedPaths[row.Go]
						if !ok||seen[row.Go]||row.Rust!=rust||row.Package!="example.test/largeinit"||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(source[row.Go])){t.Fatal("different actual large ordinary source counterpart",row)}
						seen[row.Go]=true
						path:=filepath.Join(generated,filepath.FromSlash(rust));info,err:=os.Lstat(path)
						if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing regular ordinary emitted counterpart",rust,err)}
						body,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
						n:=bytes.Count(body,[]byte("fn __rg_init_action_"));if n>0{owners++}
						helpers+=n
						occurrences+=bytes.Count(body,[]byte("__rg_init_action_"))
					}
					if owners!=1||helpers!=53||occurrences!=106{t.Fatal("actual ordinary linked fixture not segmented in one physical source owner",owners,helpers,occurrences)}
					if _,err=os.Lstat(filepath.Join(generated,"go2rust-sdk-source-spec.json"));!os.IsNotExist(err){t.Fatal("ordinary source must not acquire SDK source selection authority",err)}
				}}
			},"",readable)
		})
	}
}
