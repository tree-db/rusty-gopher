package compiler

import (
	"fmt"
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
