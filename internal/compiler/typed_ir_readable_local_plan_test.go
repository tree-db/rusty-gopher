package compiler

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const readableLocalOrdinaryFixture = `package main
func compute(pc, match int) int {
	total := pc
	total_2 := match
	t_1 := 0
	goDeferred := 0
	helper := 0
	{ total := pc + 1; pc = total }
	return total + total_2 + pc + t_1 + goDeferred + helper
}
func main(){ println(compute(3,5)) }
`

func readableLocalSourceResults(p *IRProgram, names map[IRSymbolID]string) map[string][]string {
	out := make(map[string][]string)
	ids := make([]IRSymbolID, 0, len(names))
	for id := range names {
		s := p.Symbols[id]
		if s.Object != nil && s.Name != "_" && s.Name != "" {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i,j int)bool {
		a,b:=p.Symbols[ids[i]],p.Symbols[ids[j]]
		if a.Span.Start != b.Span.Start { return a.Span.Start < b.Span.Start }
		return a.ID < b.ID // test presentation only; actual fixture source ties absent
	})
	for _, id := range ids {
		s := p.Symbols[id]
		out[s.Name] = append(out[s.Name], names[id])
	}
	return out
}

func TestTypedIRReadableLocalPlanCheckedShadowing(t *testing.T) {
	p, err := lowerOrdinaryIRSource(t, "example/readable/locals", readableLocalOrdinaryFixture)
	if err != nil { t.Fatal(err) }
	fn := ordinaryIRFunction(t, p, "compute")
	// NewTemp is the actual IR's source-less temporary allocator. Its old
	// spelling stays reserved and unchanged; this is a planner unit test,
	// not newly admitted generated code or a runtime claim.
	tmpID := p.NewTemp(fn, p.Symbols[fn.Params[0]].Type, IRSpan{})
	reserved := []string{"go_deferred", "helper"}
	names, err := typedIRReadableLocalNames(p, fn, reserved)
	if err != nil { t.Fatal(err) }
	got := readableLocalSourceResults(p, names)
	want := map[string][]string{
		"pc":{"pc_2"}, "match":{"match_"},
		"total":{"total","total_3"}, "total_2":{"total_2"},
		"t_1":{"t_1_2"}, "goDeferred":{"go_deferred_2"}, "helper":{"helper_2"},
	}
	if !reflect.DeepEqual(got,want) { t.Fatalf("source local names: got %v want %v", got,want) }
	if names[tmpID] != fmt.Sprintf("v_%d_%s",tmpID,name(p.Symbols[tmpID].Name)) {
		t.Fatalf("synthetic slot renamed: %s", names[tmpID])
	}
	unnamed := 0
	for _,id := range fn.Results {
		if p.Symbols[id].Name != "" { continue }
		unnamed++
		if got,want := names[id],fmt.Sprintf("v_%d_%s",id,name(""));got!=want{
			t.Fatalf("unnamed result was promoted: got %s want fallback %s",got,want)
		}
	}
	if unnamed!=1{t.Fatalf("expected actual one unnamed result, got %d",unnamed)}
	seen := map[string]bool{}
	for id,n := range names {
		if seen[n] { t.Fatalf("duplicate Rust local %q at %d",n,id) }
		seen[n]=true
	}
	again, err := typedIRReadableLocalNames(p, fn, []string{"helper","go_deferred"})
	if err!=nil || !reflect.DeepEqual(again,names) {
		t.Fatalf("input reservation order changed names: %v %v",again,err)
	}
}

func TestTypedIRReadableLocalPlanUnrelatedDeclaration(t *testing.T) {
	original,err := lowerOrdinaryIRSource(t,"example/readable/stable",readableLocalOrdinaryFixture)
	if err != nil { t.Fatal(err) }
	modified,err := lowerOrdinaryIRSource(t,"example/readable/stable",`package main
func unrelated(z int)int{return z+3}
`+readableLocalOrdinaryFixture[len("package main\n"):])
	if err != nil { t.Fatal(err) }
	f1:=ordinaryIRFunction(t,original,"compute")
	f2:=ordinaryIRFunction(t,modified,"compute")
	a,err:=typedIRReadableLocalNames(original,f1,nil);if err!=nil{t.Fatal(err)}
	b,err:=typedIRReadableLocalNames(modified,f2,nil);if err!=nil{t.Fatal(err)}
	if !reflect.DeepEqual(readableLocalSourceResults(original,a),readableLocalSourceResults(modified,b)){
		t.Fatal("unrelated source declaration perturbed existing local names")
	}
}

func TestTypedIRReadableLocalPlanCapturedSlot(t *testing.T) {
	p:=lowerConcreteIRSource(t,`package main
func counter(n int)func()int {
	return func()int{
		n++
		{ n:=3; println(n) }
		return n
	}
}
func main(){ f:=counter(4); println(f(),f()) }
`)
	outer:=ordinaryIRFunction(t,p,"counter")
	for _,fn:=range p.Functions {
		if fn.Closure==0 || len(fn.Captures)!=1 { continue }
		if fn.Captures[0]!=outer.Params[0] {t.Fatal("expected original parameter capture")}
		caller,err:=typedIRReadableLocalNames(p,outer,nil);if err!=nil{t.Fatal(err)}
		callee,err:=typedIRReadableLocalNames(p,fn,nil);if err!=nil{t.Fatal(err)}
		if caller[outer.Params[0]]!="n" || callee[fn.Captures[0]]!="n" {
			t.Fatal("actual capture slot did not receive its function-local spelling")
		}
		if got:=readableLocalSourceResults(p,callee)["n"];!reflect.DeepEqual(got,[]string{"n","n_2"}){
			t.Fatalf("capture and shadow not distinct %v",got)
		}
		return
	}
	t.Fatal("missing checked closure capture")
}

func TestTypedIRReadableLocalPlanCaseAndReservedSuffix(t *testing.T) {
	p, err := lowerOrdinaryIRSource(t, "example/readable/cases", `package main
func aliases(A,a,a_2 int) int { return A+a+a_2 }
func main(){println(aliases(1,2,3))}
`)
	if err != nil { t.Fatal(err) }
	fn := ordinaryIRFunction(t,p,"aliases")
	plan,err := typedIRReadableLocalNames(p,fn,nil)
	if err != nil { t.Fatal(err) }
	want := map[string][]string{"A":{"a"}, "a":{"a_3"}, "a_2":{"a_2"}}
	if got:=readableLocalSourceResults(p,plan);!reflect.DeepEqual(got,want){
		t.Fatalf("case-folding and existing suffix conflict: got %v want %v",got,want)
	}
}

func TestTypedIRReadableLocalPlanInvalidBinding(t *testing.T) {
	p,err:=lowerOrdinaryIRSource(t,"example/readable/invalid",readableLocalOrdinaryFixture)
	if err!=nil{t.Fatal(err)}
	original:=ordinaryIRFunction(t,p,"compute")
	fn:=*original
	fn.Locals=append(append([]IRSymbolID(nil),fn.Locals...),IRSymbolID(len(p.Symbols)))
	if _,err:=typedIRReadableLocalNames(p,&fn,nil);err==nil{
		t.Fatal("invalid unowned binding accepted")
	}
}

func TestTypedIRReadableLocalPlanExternalAndMismatchedFile(t *testing.T) {
	p,err:=lowerOrdinaryIRSource(t,"example/readable/invalidowner",readableLocalOrdinaryFixture)
	if err!=nil{t.Fatal(err)}
	fn:=ordinaryIRFunction(t,p,"compute")
	id:=fn.Params[0]
	p.Symbols[id].External=true
	if _,err:=typedIRReadableLocalNames(p,fn,nil);err==nil{
		t.Fatal("external row accepted as local binding")
	}
	p.Symbols[id].External=false
	p.Files[p.Symbols[id].Span.File].ID=0
	plan,err:=typedIRReadableLocalNames(p,fn,nil)
	if err!=nil{t.Fatal(err)}
	if got,want:=plan[id],fmt.Sprintf("v_%d_%s",id,name(p.Symbols[id].Name));got!=want{
		t.Fatalf("mismatched source file promoted: got %s want fallback %s",got,want)
	}
}

func TestTypedIRReadableLocalPlanReservedFallback(t *testing.T){
	p,err:=lowerOrdinaryIRSource(t,"example/readable/reservedfallback",readableLocalOrdinaryFixture)
	if err!=nil{t.Fatal(err)}
	fn:=ordinaryIRFunction(t,p,"compute")
	var unnamed IRSymbolID
	for _,id:=range fn.Results{
		if p.Symbols[id].Name==""{
			if unnamed!=0{t.Fatal("unexpected multiple unnamed results")}
			unnamed=id
		}
	}
	if unnamed==0{t.Fatal("missing actual unnamed result")}
	fallback:=fmt.Sprintf("v_%d_%s",unnamed,name(p.Symbols[unnamed].Name))
	if _,err:=typedIRReadableLocalNames(p,fn,[]string{fallback});err==nil||!strings.Contains(err.Error(),"retained fallback"){
		t.Fatalf("explicit reserved unnamed fallback accepted: %v",err)
	}
	// A source-backed slot whose old internal spelling is reserved can
	// still be promoted: its resulting name, not its old fallback, is
	// the actual binding to check against the caller reservation.
	named:=fn.Params[0]
	reservedOld:=fmt.Sprintf("v_%d_%s",named,name(p.Symbols[named].Name))
	plan,err:=typedIRReadableLocalNames(p,fn,[]string{reservedOld})
	if err!=nil||plan[named]!="pc_2"||plan[unnamed]!=fallback{
		t.Fatalf("source name promotion rejected unnecessarily: %v (%v)",plan,err)
	}
}
