package compiler

import (
	"fmt"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func readableLocalTemplateFixture(t *testing.T) (*IRProgram,*IRFunction,[]IRSymbolID) {
	t.Helper()
	p,err:=lowerOrdinaryIRSource(t,"example/readable/template",`package main
func combine(helper int) int { return helper + 1 }
func main(){println(combine(5))}
`)
	if err!=nil{t.Fatal(err)}
	fn:=ordinaryIRFunction(t,p,"combine")
	plan,err:=typedIRReadableLocalNames(p,fn,nil)
	if err!=nil{t.Fatal(err)}
	ids:=make([]IRSymbolID,0,len(plan))
	for id:=range plan{ids=append(ids,id)}
	sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
	return p,fn,ids
}

func TestReadableLocalTemplateRegisteredOccurrencesOnly(t *testing.T){
	p,fn,ids:=readableLocalTemplateFixture(t)
	template:=&typedIRReadableLocalTemplate{owner:fn}
	var body strings.Builder
	body.WriteString("fn existing() { let helper = 1;\n")
	for _,id:=range ids{fmt.Fprintf(&body,"let %s = 0;\n",template.issue(fn,id))}
	// All authored text, including old-name spellings and the printable
	// shape of a marker inside escaped literal data, must stay identical.
	literal:="let _ = b\"\\x00rg_local:1:1\\x00 v_4_g_helper\";\nlet _ = r#\"rg_local:1:1\"#;\nlet _ = '\\x00';\nlet _: &'static str = \"helper\";\n"
	if len(fn.Results)!=1||p.Symbols[fn.Results[0]].Name!=""{t.Fatal("expected actual unnamed result")}
	fallback:=fmt.Sprintf("v_%d_%s",fn.Results[0],name(""))
	literal+=fmt.Sprintf("let _ = b\"%s\";\nlet _ = br#\"%s\"#;\n",fallback,fallback)
	comment:=fmt.Sprintf("// rg_local:1:1 helper %s\n/* nested /* literal */ comment */\n",fallback)
	body.WriteString(literal)
	body.WriteString(comment)
	body.WriteString("}\n")
	got,err:=template.finish(p,fn,body.String())
	if err!=nil{t.Fatal(err)}
	if !strings.Contains(got,"let helper_2 = 0;")||
		!strings.Contains(got,literal)||!strings.Contains(got,comment)||readableLocalRawControl(got){
		t.Fatalf("readable template failed exact name/literal preservation: %q",got)
	}
}

func TestReadableLocalTemplateHardFallbackReservation(t *testing.T){
	p,fn,ids:=readableLocalTemplateFixture(t)
	if len(fn.Results)!=1||p.Symbols[fn.Results[0]].Name!=""{t.Fatal("expected actual unnamed result")}
	fallback:=fmt.Sprintf("v_%d_%s",fn.Results[0],name(""))
	for _,extra:=range []string{fmt.Sprintf("let %s = 1;\n",fallback),fmt.Sprintf("let _ = format!(\"{%s}\");\n",fallback)}{
		template:=&typedIRReadableLocalTemplate{owner:fn}
		var body strings.Builder
		for _,id:=range ids{fmt.Fprintf(&body,"let %s = 0;\n",template.issue(fn,id))}
		body.WriteString(extra)
		if _,err:=template.finish(p,fn,body.String());err==nil||!strings.Contains(err.Error(),"retained fallback"){
			t.Fatalf("hard template reservation did not reject retained fallback: %v",err)
		}
	}
}

func TestReadableLocalTemplateRejectsInvalidTransport(t *testing.T){
	p,fn,ids:=readableLocalTemplateFixture(t)
	id:=fn.Params[0]
	for _,tc:=range []struct{name string; rewrite func(string)string; want string}{
		{"duplicate",func(m string)string{return m+" "+m},"duplicated"},
		{"missing",func(m string)string{return "unused"},"discarded"},
		{"unissued",func(m string)string{return "\x00rg_local:999999:1\x00"},"unissued"},
		{"noncanonical",func(m string)string{return "\x00rg_local:01:1\x00"},"noncanonical"},
		{"quoted",func(m string)string{return "\""+m+"\""},"literal or comment"},
		{"raw",func(m string)string{return "r##\" "+m+" \"##"},"literal or comment"},
		{"comment",func(m string)string{return "/* "+m+" */"},"literal or comment"},
		{"line-comment",func(m string)string{return "// "+m+"\n"},"literal or comment"},
		{"partial",func(m string)string{return "prefix_"+m},"standalone"},
		{"raw-id",func(m string)string{return "r#"+m},"standalone"},
		{"control",func(m string)string{return m+" \x01"},"raw control"},
	}{
		t.Run(tc.name,func(t *testing.T){
			template:=&typedIRReadableLocalTemplate{owner:fn}
			var body strings.Builder
			body.WriteString("fn existing(){\n")
			for _,other:=range ids{
				m:=template.issue(fn,other)
				if other==id{m=tc.rewrite(m)}
				fmt.Fprintf(&body,"let %s = 0;\n",m)
			}
			body.WriteString("}\n")
			if _,err:=template.finish(p,fn,body.String());err==nil||!strings.Contains(err.Error(),tc.want){
				t.Fatalf("invalid marker transport got %v want %q",err,tc.want)
			}
		})
	}
	// Both actual distinct occurrences are individually valid and each
	// issued exactly once, but they would fuse into one identifier after
	// removing their adjacent delimiters. A whitespace-delimited positive
	// template is covered by TestReadableLocalTemplateRegisteredOccurrencesOnly.
	if len(ids)<2||ids[0]==ids[1]{t.Fatal("expected two actual distinct local identities")}
	adjacent:=&typedIRReadableLocalTemplate{owner:fn}
	var joined strings.Builder
	fmt.Fprintf(&joined,"fn existing(){ let %s%s = 0;\n",adjacent.issue(fn,ids[0]),adjacent.issue(fn,ids[1]))
	for _,other:=range ids[2:]{fmt.Fprintf(&joined,"let %s = 0;\n",adjacent.issue(fn,other))}
	joined.WriteString("}\n")
	if _,err:=adjacent.finish(p,fn,joined.String());err==nil||!strings.Contains(err.Error(),"adjacent readable local frames"){
		t.Fatalf("distinct adjacent issued local frames accepted: %v",err)
	}
	// A frame directly after the end of an actual quoted/raw/character
	// literal is an identifier suffix after interpolation, not a new token.
	// Whitespace and comments must continue separating those token kinds.
	for _,literal:=range []string{`"text"`,`b"byte"`,`c"c string"`,`r"raw"`,`r##"raw # text"##`,`br#"byte raw"#`,`cr#"c raw"#`,`'a'`,`b'a'`}{
		for _,separator:=range []string{""," ","/* separator */"}{
			template:=&typedIRReadableLocalTemplate{owner:fn}
			var body strings.Builder
			body.WriteString("fn boundary(){\n")
			body.WriteString(literal)
			body.WriteString(separator)
			body.WriteString(template.issue(fn,id))
			body.WriteString(";\n")
			for _,other:=range ids{if other!=id{fmt.Fprintf(&body,"let %s = 0;\n",template.issue(fn,other))}}
			body.WriteString("}\n")
			got,err:=template.finish(p,fn,body.String())
			if separator==""{
				if err==nil||!strings.Contains(err.Error(),"Rust literal suffix"){t.Fatalf("literal suffix boundary %q accepted: %v",literal,err)}
			}else if err!=nil||!strings.Contains(got,literal+separator)||readableLocalRawControl(got){
				t.Fatalf("separated literal boundary %q %q changed: %q %v",literal,separator,got,err)
			}
		}
	}
	// The opposite direction is a Rust 2021 reserved identifier prefix:
	// slot followed immediately by a quote or hash. A separated token
	// sequence is valid transport (these are lexical unit templates).
	for _,suffix:=range []string{`"text"`,`#"text"`}{
		for _,separator:=range []string{""," ","/* separator */"}{
			template:=&typedIRReadableLocalTemplate{owner:fn}
			var body strings.Builder
			body.WriteString("fn boundary(){\n")
			body.WriteString(template.issue(fn,id))
			body.WriteString(separator)
			body.WriteString(suffix)
			body.WriteString(";\n")
			for _,other:=range ids{if other!=id{fmt.Fprintf(&body,"let %s = 0;\n",template.issue(fn,other))}}
			body.WriteString("}\n")
			got,err:=template.finish(p,fn,body.String())
			if separator==""{
				if err==nil||!strings.Contains(err.Error(),"not a standalone identifier"){t.Fatalf("reserved identifier prefix %q accepted: %v",suffix,err)}
			}else if err!=nil||!strings.Contains(got,separator+suffix)||readableLocalRawControl(got){
				t.Fatalf("separated following literal boundary %q %q changed: %q %v",suffix,separator,got,err)
			}
		}
	}
	unfinished:=&typedIRReadableLocalTemplate{owner:fn}
	broken:=strings.TrimSuffix(unfinished.issue(fn,id),"\x00")
	if _,err:=unfinished.finish(p,fn,broken);err==nil||!strings.Contains(err.Error(),"unclosed"){t.Fatalf("incomplete frame: %v",err)}
	missing:=&typedIRReadableLocalTemplate{owner:fn}
	var missingBody strings.Builder
	for _,other:=range ids{
		if other==id{continue}
		fmt.Fprintf(&missingBody,"let %s = 0;\n",missing.issue(fn,other))
	}
	if _,err:=missing.finish(p,fn,missingBody.String());err==nil||!strings.Contains(err.Error(),"missing readable local declaration"){
		t.Fatalf("missing function binding: %v",err)
	}
	outside:=&typedIRReadableLocalTemplate{owner:fn}
	var outsideBody strings.Builder
	for _,other:=range ids{fmt.Fprintf(&outsideBody,"let %s = 0;\n",outside.issue(fn,other))}
	fmt.Fprintf(&outsideBody,"let %s = 0;\n",outside.issue(fn,IRSymbolID(len(p.Symbols))))
	if _,err:=outside.finish(p,fn,outsideBody.String());err==nil||!strings.Contains(err.Error(),"not an actual function binding"){
		t.Fatalf("out-of-function binding: %v",err)
	}
	wrong:=&typedIRReadableLocalTemplate{owner:fn}
	_ = wrong.issue(nil,id)
	if _,err:=wrong.finish(p,fn,"");err==nil{t.Fatal("wrong emitted function owner accepted")}
}

func TestTypedIRReadableLocalTemplateActualOrdinaryBody(t *testing.T){
	p,err:=lowerOrdinaryIRSource(t,"example/readable/emitted",readableLocalOrdinaryFixture)
	if err!=nil{t.Fatal(err)}
	fn:=ordinaryIRFunction(t,p,"compute")
	e:=irRustEmitter{p:p,interfaces:newTypedIRInterfacePlanner(p)}
	legacy,err:=e.function(fn)
	if err!=nil{t.Fatal(err)}
	e.readableLocals=true
	e.readableStatics,err=prepareTypedIRReadableStaticNames(p);if err!=nil{t.Fatal(err)}
	readable,err:=e.function(fn)
	if err!=nil{t.Fatal(err)}
	for _,part:=range []string{"mut pc_2: i64","mut match_: i64","let mut total: i64","let mut total_2: i64","let mut total_3: i64","let mut t_1_2: i64","let mut go_deferred_2: i64"}{
		if !strings.Contains(readable,part){t.Fatalf("missing actual readable local %q in %s",part,readable)}
	}
	if readableLocalRawControl(readable){t.Fatal("final Rust body retains a local frame")}
	if !strings.Contains(readable,"pub fn "+e.unqualified(fn.Symbol)+"(")||
		!strings.Contains(legacy,"pub fn "+e.unqualified(fn.Symbol)+"("){t.Fatal("ordinary callable ABI changed")}
	e.readableLocals=false
	after,err:=e.function(fn)
	if err!=nil||after!=legacy{t.Fatal("opting in perturbed default typed emission")}
}

const readableLocalModuleStaticFixture = `package main
var counter int
func target(placeholderSlot int) int { return placeholderSlot+1 }
func main(){println(target(4))}
`

func readableLocalFixtureStatic(t *testing.T,p *IRProgram)(IRSymbolID,string){
	t.Helper()
	for _,id:=range p.Packages[1].Globals{
		s:=p.Symbols[id]
		if s.Name=="counter"{
			if !s.Global||s.Kind!=IRSymbolVar||s.Package!=1||s.Span.File!=1{t.Fatal("different actual global source identity")}
			return id,(irRustEmitter{p:p}).unqualified(id)
		}
	}
	t.Fatal("missing actual static declaration")
	return 0,""
}

// Source-only full ordinary emission following the existing checked command
// graph/stock setup. Nothing runs the input or builds generated Rust.
func readableLocalStaticOutput(t *testing.T,source string,readable bool)(*IRProgram,map[string][]byte){
	t.Helper()
	p:=diagnosticCheckedCommand(t,source)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("different actual ordinary static graph: %v",err)}
	q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("different actual ordinary static dynamic graph: %v",err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	p.Compiler.typedIRReadableLocals=readable
	if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
	return p,p.Compiler.files
}

func TestTypedIRReadableLocalTemplateReservesActualModuleStatic(t *testing.T){
	probe:=diagnosticCheckedCommand(t,readableLocalModuleStaticFixture)
	globalID,globalName:=readableLocalFixtureStatic(t,probe)
	// Deliberately use the exact actual emitted global identifier as a
	// Go parameter, not a guessed ID based on a source fixture.
	source:=strings.ReplaceAll(readableLocalModuleStaticFixture,"placeholderSlot",globalName)
	p,readable:=readableLocalStaticOutput(t,source,true)
	id,staticName:=readableLocalFixtureStatic(t,p)
	if id!=globalID||staticName!=globalName{t.Fatal("actual static identity changed under local-only source rename")}
	fn:=ordinaryIRFunction(t,p,"target")
	if fn.File!=p.Symbols[id].Span.File||len(fn.Params)!=1||p.Symbols[fn.Params[0]].Name!=staticName{
		t.Fatal("expected actual same-module local/static spelling collision")
	}
	for _,place:=range fn.Places{
		if place.Symbol==id{t.Fatal("fixture unexpectedly references the static")}
	}
	file:=string(readable["src/go/program.rs"])
	if !strings.Contains(file,"pub static "+staticName+":")||
		!strings.Contains(file,"mut "+staticName+"_2: i64"){
		t.Fatalf("actual readable emitted module did not reserve static name: %s",file)
	}
	plainP,plain:=readableLocalStaticOutput(t,source,false)
	_,plainStatic:=readableLocalFixtureStatic(t,plainP)
	plainFn:=ordinaryIRFunction(t,plainP,"target")
	fallback:=(irRustEmitter{p:plainP}).local(plainFn.Params[0])
	plainFile:=string(plain["src/go/program.rs"])
	if plainStatic!=staticName||!strings.Contains(plainFile,"pub static "+staticName+":")||
		!strings.Contains(plainFile,"mut "+fallback+": i64"){
		t.Fatal("default emitted module/static ABI changed")
	}
	if string(readable["src/main.rs"])!=string(plain["src/main.rs"])||
		string(readable["src/"+(irRustEmitter{p:p}).packageName(fn.Package)+".rs"])!=string(plain["src/"+(irRustEmitter{p:plainP}).packageName(plainFn.Package)+".rs"]){
		t.Fatal("readable local static protection changed package ABI")
	}
}

func TestTypedIRReadableLocalStaticsSharedActualPackageSet(t *testing.T){
	probe:=diagnosticCheckedCommand(t,readableLocalModuleStaticFixture)
	_,globalName:=readableLocalFixtureStatic(t,probe)
	p,_:=readableLocalStaticOutput(t,strings.ReplaceAll(readableLocalModuleStaticFixture,"placeholderSlot",globalName),true)
	cache,err:=prepareTypedIRReadableStaticNames(p);if err!=nil{t.Fatal(err)}
	target,main:=ordinaryIRFunction(t,p,"target"),ordinaryIRFunction(t,p,"main")
	a,err:=cache.forFunction(p,target);if err!=nil{t.Fatal(err)}
	b,err:=cache.forFunction(p,main);if err!=nil{t.Fatal(err)}
	if a!=b||!a.names[globalName]{t.Fatal("actual emitted package static set was not shared")}
	size:=len(a.names)
	plan,err:=typedIRReadableLocalNamesWithStatics(p,target,nil,a.names)
	if err!=nil||plan[target.Params[0]]!=globalName+"_2"{t.Fatalf("actual shared static reservation: %v %v",plan,err)}
	if len(a.names)!=size||!a.names[globalName]{t.Fatal("local allocation mutated shared static ownership")}
	// Shared hard reservations have the same collision semantics as the
	// explicit caller set, including an exact retained fallback.
	unnamed:=target.Results[0]
	fallback:=fmt.Sprintf("v_%d_%s",unnamed,name(p.Symbols[unnamed].Name))
	if _,err=typedIRReadableLocalNamesWithStatics(p,target,nil,map[string]bool{fallback:true});err==nil||!strings.Contains(err.Error(),"retained fallback"){
		t.Fatalf("shared reserved retained fallback accepted: %v",err)
	}
}
