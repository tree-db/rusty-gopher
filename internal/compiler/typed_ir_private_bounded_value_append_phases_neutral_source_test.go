package compiler

// Independent checked-source witnesses for the grouped late-append and
// same-header prefix theorem. Actual Go source parses and type-checks;
// this test creates no mock graph/IR, execution, or old v1 scope change.
import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const typedIRNeutralPrivateAppendPhases = `package neutral

type packet struct {
	priority uint32
	label [2]byte
}

func gatherPair(keep, extra bool) uint32 {
	var (
		left []packet
		right []packet
	)
	for slot := 0; slot < 2; slot++ {
		if keep {
			left = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})
		}
		if slot == 1 || keep {
			right = append(right, packet{priority: uint32(slot+3), label: [2]byte{byte(slot), 2}})
		}
	}
	order := func(items []packet) {
		if len(items) == 2 && items[1].priority > items[0].priority {
			items[0], items[1] = items[1], items[0]
		}
	}
	order(left)
	order(right)
	if extra {
		left = append(left, packet{priority: 9, label: [2]byte{9, 1}})
	}
	if keep {
		right = right[:min(1, len(right))]
	}
	var total uint32
	for _, item := range left {
		total += item.priority
	}
	for _, item := range right {
		total += item.priority
	}
	if left == nil {
		total += 20
	}
	return total
}
`

type typedIRNeutralAppendPhaseChecked struct {
	pkg *Package
	info *types.Info
	decl *ast.FuncDecl
	loop *ast.ForStmt
	left, right *types.Var
	leftSpec, rightSpec *ast.ValueSpec
	calls map[*types.Var][]*ast.CallExpr
}

func typedIRCheckNeutralAppendPhases(t *testing.T, source string) typedIRNeutralAppendPhaseChecked {
	t.Helper()
	fset:=token.NewFileSet()
	file,err:=parser.ParseFile(fset,"paired.go",source,parser.AllErrors)
	if err!=nil { t.Fatal(err) }
	info:=&types.Info{
		Types:map[ast.Expr]types.TypeAndValue{},
		Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},
		Implicits:map[ast.Node]types.Object{},
		Selections:map[*ast.SelectorExpr]*types.Selection{},
		Scopes:map[ast.Node]*types.Scope{},
		Instances:map[*ast.Ident]types.Instance{},
		FileVersions:map[*ast.File]string{},
	}
	checked,err:=(&types.Config{Sizes:types.SizesFor("gc","amd64")}).Check(
		"example.invalid/pairedgather",fset,[]*ast.File{file},info)
	if err!=nil { t.Fatal(err) }
	out:=typedIRNeutralAppendPhaseChecked{
		pkg:&Package{Type:checked,Info:info,Files:[]*ast.File{file}},
		info:info,calls:map[*types.Var][]*ast.CallExpr{},
	}
	for _,n:=range file.Decls{
		f,ok:=n.(*ast.FuncDecl)
		if ok&&f.Name.Name=="gatherPair"{
			if out.decl!=nil { t.Fatal("duplicate original checked gatherPair") }
			out.decl=f
		}
	}
	if out.decl==nil||out.decl.Body==nil||info.Defs[out.decl.Name]!=checked.Scope().Lookup("gatherPair"){
		t.Fatal("missing actual original canonical gatherPair")
	}
	gen:=out.decl.Body.List[0].(*ast.DeclStmt).Decl.(*ast.GenDecl)
	if len(gen.Specs)!=2 { t.Fatal("different actual original nil root declaration group") }
	out.leftSpec=gen.Specs[0].(*ast.ValueSpec)
	out.rightSpec=gen.Specs[1].(*ast.ValueSpec)
	out.left=info.Defs[out.leftSpec.Names[0]].(*types.Var)
	out.right=info.Defs[out.rightSpec.Names[0]].(*types.Var)
	for _,stmt:=range out.decl.Body.List{
		if loop,ok:=stmt.(*ast.ForStmt);ok&&out.loop==nil{out.loop=loop}
	}
	if out.loop==nil||out.left==out.right { t.Fatal("different actual two coherent roots and loop") }
	ast.Inspect(out.decl.Body,func(n ast.Node)bool{
		call,ok:=n.(*ast.CallExpr)
		if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2 { return true }
		f,fok:=call.Fun.(*ast.Ident)
		dst,dok:=call.Args[0].(*ast.Ident)
		if !fok||!dok||info.Uses[f]!=types.Universe.Lookup("append") { return true }
		v,ok:=info.Uses[dst].(*types.Var)
		if ok&&(v==out.left||v==out.right){out.calls[v]=append(out.calls[v],call)}
		return true
	})
	if len(out.calls[out.left])==0||len(out.calls[out.right])==0{
		t.Fatal("missing actual original selected nonspread append roots")
	}
	return out
}

func TestTypedIRNeutralPrivateAppendPhasesSource(t *testing.T) {
	actual:=typedIRCheckNeutralAppendPhases(t,typedIRNeutralPrivateAppendPhases)
	loop:=actual.loop
	init:=loop.Init.(*ast.AssignStmt)
	counter:=actual.info.Defs[init.Lhs[0].(*ast.Ident)].(*types.Var)
	firstLeft:=loop.Body.List[0].(*ast.IfStmt).Body.List[0].(*ast.AssignStmt)
	firstRight:=loop.Body.List[1].(*ast.IfStmt).Body.List[0].(*ast.AssignStmt)
	orderAssign:=actual.decl.Body.List[2].(*ast.AssignStmt)
	orderLiteral:=orderAssign.Rhs[0].(*ast.FuncLit)
	orderVar:=actual.info.Defs[orderAssign.Lhs[0].(*ast.Ident)].(*types.Var)
	param:=actual.info.Defs[orderLiteral.Type.Params.List[0].Names[0]].(*types.Var)
	leftSort:=actual.decl.Body.List[3].(*ast.ExprStmt).X.(*ast.CallExpr)
	rightSort:=actual.decl.Body.List[4].(*ast.ExprStmt).X.(*ast.CallExpr)
	lateLeft:=actual.decl.Body.List[5].(*ast.IfStmt).Body.List[0].(*ast.AssignStmt)
	prefix:=actual.decl.Body.List[6].(*ast.IfStmt).Body.List[0].(*ast.AssignStmt)
	view:=prefix.Rhs[0].(*ast.SliceExpr)
	minimum:=view.High.(*ast.CallExpr)
	length:=minimum.Args[1].(*ast.CallExpr)
	if actual.info.Uses[minimum.Fun.(*ast.Ident)]!=types.Universe.Lookup("min")||
		actual.info.Uses[length.Fun.(*ast.Ident)]!=types.Universe.Lookup("len"){
		t.Fatal("different actual checked self prefix builtins")
	}
	for _,tc:=range []struct{
		name string
		root *types.Var
		spec *ast.ValueSpec
		sort *ast.CallExpr
		first *ast.AssignStmt
		maximum int64
	}{
		{"left-loop-and-late",actual.left,actual.leftSpec,leftSort,firstLeft,3},
		{"right-loop-and-prefix",actual.right,actual.rightSpec,rightSort,firstRight,2},
	}{
		t.Run(tc.name,func(t *testing.T){
			// Any original selected append site for the same root must
			// recover its complete coherent phase source proof.
			for _,selected:=range actual.calls[tc.root]{
				proof,err:=typedIRPrivateBoundedValueAppendPhasesSourceFor(actual.pkg,actual.decl,selected)
				if err!=nil||proof==nil||proof.base==nil{t.Fatalf("refused actual ordinary phase source: %v",err)}
				base:=proof.base
				if base.dst!=tc.root||base.counter!=counter||base.spec!=tc.spec||base.loop!=loop||
					base.init!=init||base.cond!=loop.Cond||base.post!=loop.Post||
					base.start!=0||base.bound!=2||proof.maximum!=tc.maximum||
					len(base.postCalls)!=1||base.postCalls[0].call!=tc.sort||
					base.postCalls[0].callee.variable!=orderVar||
					base.postCalls[0].callee.parameter!=param||
					base.postCalls[0].callee.literal!=orderLiteral||
					base.postCalls[0].callee.assign!=orderAssign||
					len(base.postCalls[0].callee.calls)!=2||
					base.postCalls[0].callee.calls[0]!=leftSort||
					base.postCalls[0].callee.calls[1]!=rightSort{
					t.Fatal("different exact checked two roots/loop/same known source callable samples")
				}
				if len(proof.appends)==0||proof.appends[0].assignment!=tc.first||
					proof.appends[0].call!=tc.first.Rhs[0]||proof.appends[0].afterLoop{
					t.Fatal("different actual first bounded loop append")
				}
				if tc.root==actual.left{
					if len(proof.appends)!=2||proof.appends[1].assignment!=lateLeft||
						proof.appends[1].call!=lateLeft.Rhs[0]||!proof.appends[1].afterLoop||
						proof.prefix!=nil{
						t.Fatal("different bounded acyclic later append phase")
					}
				}else{
					p:=proof.prefix
					if len(proof.appends)!=1||p==nil||p.assignment!=prefix||p.view!=view||
						p.minimum!=minimum||p.length!=length||p.ceiling!=1||
						view.Low!=nil||view.Max!=nil||view.Slice3{
						t.Fatal("different exact actual same root min prefix source")
					}
				}
			}
		})
	}
}

func TestTypedIRNeutralPrivateAppendPhasesSourceRefusesUnproved(t *testing.T) {
	type edit struct{old,next string}
	for _,tc:=range []struct{name,target string;edits []edit}{
		{"capacity_after_growth", "left", []edit{{"order(left)\n\torder(right)", "order(left)\n\torder(right)\n\t_ = cap(left)"}}},
		{"late_append_in_second_loop", "left", []edit{{"if extra {\n\t\tleft = append(left, packet{priority: 9, label: [2]byte{9, 1}})\n\t}", "if extra {\n\t\tfor j := 0; j < 2; j++ {\n\t\t\tleft = append(left, packet{priority: 9, label: [2]byte{9, 1}})\n\t\t}\n\t}"}}},
		{"late_append_backedge", "left", []edit{{"if extra {\n\t\tleft = append(left, packet{priority: 9, label: [2]byte{9, 1}})\n\t}", "again:\n\tif extra {\n\t\tleft = append(left, packet{priority: 9, label: [2]byte{9, 1}})\n\t\textra = false\n\t\tgoto again\n\t}"}}},
		{"prefix_capacity", "right", []edit{{"right = right[:min(1, len(right))]", "right = right[:min(1, cap(right))]"}}},
		{"prefix_cross_root_length", "right", []edit{{"right = right[:min(1, len(right))]", "right = right[:min(1, len(left))]"}}},
		{"prefix_nonzero_low", "right", []edit{{"right = right[:min(1, len(right))]", "right = right[1:min(1, len(right))]"}}},
		{"prefix_full_slice", "right", []edit{{"right = right[:min(1, len(right))]", "right = right[:min(1, len(right)):len(right)]"}}},
		{"later_growth_after_prefix", "right", []edit{{"right = right[:min(1, len(right))]", "right = right[:min(1, len(right))]\n\t\tright = append(right, packet{})"}}},
		{"callback_capacity", "both", []edit{{"order := func(items []packet) {", "order := func(items []packet) {\n\t\t_ = cap(items)"}}},
		{"callback_capture", "both", []edit{{"order := func(items []packet) {", "order := func(items []packet) {\n\t\tif extra { _ = len(items) }"}}},
		{"retained_header_during_growth","left",[]edit{
			{"\tfor slot := 0;", "\tvar saved []packet\n\tfor slot := 0;"},
			{"left = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})",
			 "left = append(left, packet{priority: uint32(slot+1), label: [2]byte{byte(slot), 1}})\n\t\t\tsaved = left"},
			{"\treturn total", "\tif len(saved)>0 { total += saved[0].priority }\n\treturn total"},
		}},
	}{
		t.Run(tc.name,func(t *testing.T){
			source:=typedIRNeutralPrivateAppendPhases
			for _,e:=range tc.edits{
				if strings.Count(source,e.old)!=1 { t.Fatal("different exact neutral negative source edit") }
				source=strings.Replace(source,e.old,e.next,1)
			}
			actual:=typedIRCheckNeutralAppendPhases(t,source)
			roots:=[]*types.Var{}
			if tc.target=="left"||tc.target=="both" { roots=append(roots,actual.left) }
			if tc.target=="right"||tc.target=="both" { roots=append(roots,actual.right) }
			for _,root:=range roots{
				proof,err:=typedIRPrivateBoundedValueAppendPhasesSourceFor(actual.pkg,actual.decl,actual.calls[root][0])
				if err==nil||proof!=nil{
					t.Fatal("unproved actual ordinary source received grouped phase/private prefix classification")
				}
			}
		})
	}
}
