package compiler

import(
 "bytes"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "go/types"
 "strings"
 "io"
 "testing"
)

func TestTypedIRArchivedResourceForeignObjectMetadata(t *testing.T){
    var bounded typedIRArchivedResourceBoundedOutput
    if _,ok:=any(&bounded).(io.ReaderFrom);ok{t.Fatal("unbounded os/exec ReaderFrom bypass")}
    if _,err:=bounded.Write(make([]byte,4<<20));err!=nil{t.Fatal(err)}
    if n,err:=bounded.Write([]byte{0});n!=0||err==nil||bounded.Len()!=4<<20{t.Fatal("unbounded assembly symbol output")}
    // Pure boundary controls: exact 16-byte Go driver member names,
    // complete ar roster, padding and no hidden extra archive member.
    build:=func(entries ...string)[]byte{
        var b bytes.Buffer;b.WriteString("!<arch>\n")
        for _,name:=range entries{
            fmt.Fprintf(&b,"%-16s%-12d%-6d%-6d%-8o%-10d`\n",name,0,0,0,0644,3)
            b.WriteString("abc");b.WriteByte(0)
        }
        return b.Bytes()
    }
    valid:=build("__.PKGDEF","_go_.o","foreign_amd64.o")
    got,err:=typedIRArchivedResourceAssemblyMembers(valid,[]string{"foreign_amd64.s"})
    if err!=nil||len(got)!=3||string(got["foreign_amd64.o"])!="abc"{t.Fatalf("different bounded Go archive roster: %v",err)}
    for _,bad:=range [][]byte{build("__.PKGDEF","_go_.o","extra.o"),build("__.PKGDEF","_go_.o","foreign_amd64.o","extra.o"),
        build("__.PKGDEF","_go_.o","foreign_amd64.o","foreign_amd64.o"),valid[:len(valid)-1]}{
        if _,err:=typedIRArchivedResourceAssemblyMembers(bad,[]string{"foreign_amd64.s"});err==nil{t.Fatal("unproved assembly object archive admitted")}
    }
    if _,err:=typedIRArchivedResourceAssemblyMembers(valid,[]string{"abcdefghijklmnopX.s","abcdefghijklmnopY.s"});err==nil{
        t.Fatal("truncated Go driver archive member collision admitted")
    }
    good:=[]byte("       0 T example.test/foreign.Dormant\n       0 r valueTable<1>\n         U runtime.morestack_noctxt\n         U \n")
    symbols,err:=typedIRArchivedResourceParseNM(good,"example.test/foreign")
    if err!=nil||len(symbols)!=4||symbols[3].Code!="U"||symbols[3].Name!=""{t.Fatalf("different named object source custody: %v",err)}
    for _,bad:=range []string{
        "       0 T elsewhere.Dormant\n","       0 T example.test/foreign.init\n",
        "       0 T example.test/foreign..inittask\n",
        "       0 D example.test/foreign.Seed\n","       0 R table\n",
        "       0 r notStatic\n","       0 ? elsewhere\n",
        "       0 T example.test/foreign.Dormant\n       0 T example.test/foreign.Dormant\n",
    }{
        if _,err:=typedIRArchivedResourceParseNM([]byte(bad),"example.test/foreign");err==nil{t.Fatalf("unknown/implicit foreign linkage admitted: %q",bad)}
    }
    if typedIRArchivedResourceObjectPrefix("example.test/final.part")!="example.test/final%2epart"{
        t.Fatal("different actual pinned Go symbol prefix spelling")
    }
}


// The original checked source is independent of the hand-cut demand graph.
// Private and imported wrappers can still reach a selected bodyless source
// declaration. Exercise the proof-only closure without adding a single IR
// instance, compiling assembly, or executing an original application.
type selectedSourceV2TestImporter map[string]*types.Package
func(i selectedSourceV2TestImporter) Import(path string)(*types.Package,error){
	if p:=i[path];p!=nil{return p,nil}
	return nil,fmt.Errorf("unselected test source package %s",path)
}
func TestTypedIRSelectedSourceV2ReplacedClosure(t *testing.T){
	for _,tc:=range []struct{name,donor,root string;deny bool;want int}{
		{"direct-private","func Helper(){}","func hidden(){foreign.Helper()};func replaced(){hidden()}",false,3},
		{"direct-imported-private","func Helper(){private()};func private(){}","func replaced(){foreign.Helper()}",false,3},
		{"cycle","func Helper(){private()};func private(){Helper()}","func replaced(){foreign.Helper()}",false,3},
		{"concrete-method","type Item struct{};func (Item) Method(){}","func replaced(){var v foreign.Item;v.Method()}",false,2},
		{"conversion-builtin","func Helper(){}","func replaced(){_ = len([]byte{byte(1)})}",false,1},
		{"callable-reference","func Helper(){private()};func private(){}","func replaced(){_ = foreign.Helper}",false,3},
		{"bodyless-private","func Helper(){};func Dormant()","func hidden(){foreign.Dormant()};func replaced(){hidden()}",true,0},
		{"bodyless-imported-private","func Helper(){private()};func private(){Dormant()};func Dormant()","func replaced(){foreign.Helper()}",true,0},
		{"bodyless-callable-reference","func Helper(){_ = Dormant};func Dormant()","func replaced(){_ = foreign.Helper}",true,0},
		{"indirect-variable","func Helper(){}","func replaced(){f:=foreign.Helper;f()}",true,0},
		{"interface-dispatch","type Item struct{};func (Item) Method(){}","func replaced(){var x interface{Method()}=foreign.Item{};x.Method()}",true,0},
		{"unselected-target","func Helper(){}","func replaced(){foreign.Helper()}",true,0},
		{"immediate-literal","func Helper(){}","func replaced(){func(){foreign.Helper()}()}",true,0},
		{"implicit-callable-range","func Helper(){}","func replaced(){var f func(func(int)bool);for range f{}}",true,0},
		{"unproved-generic","func Helper[T any](v T){}","func replaced(){foreign.Helper(1)}",true,0},
		{"unproved-generic-method","type Box[T any] struct{};func (Box[T]) Method(){}","func replaced(){var v foreign.Box[int];v.Method()}",true,0},
		{"panic-basic-literal","func Helper(){}","func replaced(){panic(42);panic(\"plain\")}",false,1},
		{"panic-basic-nested-source","func Helper() string{return \"plain\"}","func replaced(){panic(foreign.Helper())}",false,2},
		{"bodyless-primitive-panic-helper","func Helper() string{Dormant();return \"plain\"};func Dormant()","func replaced(){panic(foreign.Helper())}",true,0},
		{"panic-named-error","type Payload struct{};func (Payload) Error() string{Dormant();return \"err\"};func Dormant()","func replaced(){panic(foreign.Payload{})}",true,0},
		{"panic-named-basic-stringer","type Payload string;func (Payload) String() string{Dormant();return \"err\"};func Dormant()","func replaced(){panic(foreign.Payload(\"value\"))}",true,0},
		{"panic-interface-payload","type Payload struct{};func (Payload) Error() string{Dormant();return \"err\"};func Dormant()","func replaced(){var x any=foreign.Payload{};panic(x)}",true,0},
	}{
		t.Run(tc.name,func(t *testing.T){
			const donorPath="example.test/foreign"
			const consumerPath="example.test/consumer"
			fs:=token.NewFileSet()
			imp:=selectedSourceV2TestImporter{}
			g:=&typedIRInstanceGraph{decls:map[*types.Func]typedIRDeclaration{},packages:map[*types.Package]*Package{}}
			load:=func(path,body string)*Package{
				file,err:=parser.ParseFile(fs,path+".go",body,parser.AllErrors)
				if err!=nil{t.Fatal(err)}
				info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
					Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
				conf:=types.Config{Importer:imp}
				checked,err:=conf.Check(path,fs,[]*ast.File{file},info)
				if err!=nil{t.Fatal(err)}
				p:=&Package{Type:checked,Info:info,Files:[]*ast.File{file}}
				imp[path]=checked
				g.packages[checked]=p
				for _,raw:=range file.Decls{
					if d,ok:=raw.(*ast.FuncDecl);ok{
						fn,ok:=info.Defs[d.Name].(*types.Func)
						if !ok||fn==nil{t.Fatal("missing checked source declaration")}
						g.decls[fn]=typedIRDeclaration{p:p,decl:d}
					}
				}
				return p
			}
			donor:=load(donorPath,"package foreign\n"+tc.donor)
			source:="package consumer\n"
			if strings.Contains(tc.root,"foreign."){source+="import \""+donorPath+"\"\n"}
			consumer:=load(consumerPath,source+tc.root)
			foreignObject,_:=donor.Type.Scope().Lookup("Dormant").(*types.Func)
			root:=consumer.Type.Scope().Lookup("replaced").(*types.Func)
			if tc.name=="unselected-target"{
				delete(g.decls,donor.Type.Scope().Lookup("Helper").(*types.Func))
			}
			checked:=map[*ast.BlockStmt]bool{}
			err:=typedIRSelectedSourceV2ReplacedClosure(g,consumer,g.decls[root].decl,root,func(pkg *Package,n ast.Node)error{
				body,ok:=n.(*ast.BlockStmt)
				if !ok||checked[body]{t.Fatal("source closure loses exact body identity or repeats a cycle")}
				checked[body]=true
				return typedIRSelectedVisitSourceObjects(pkg.Info,n,func(obj types.Object,_ ast.Node)error{
					if foreignObject!=nil&&obj==foreignObject{return fmt.Errorf("selected bodyless source declaration reached")}
					return nil
				})
			})
			if tc.deny{
				if err==nil{t.Fatal("unproved replacement source closure accepted")}
				if strings.HasPrefix(tc.name,"bodyless-")&&!strings.Contains(err.Error(),"selected bodyless source declaration reached"){t.Fatalf("different selected bodyless refusal: %v",err)}
			}else if err!=nil||len(checked)!=tc.want{
				t.Fatalf("exact original checked source closure: bodies=%d want=%d err=%v",len(checked),tc.want,err)
			}
			if len(g.instances)!=0||len(g.refs)!=0{t.Fatal("source-only traversal created actual instance demand")}
		})
	}
}
