package compiler

import(
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

type typedIRCheckedConstantEarlyReturnTestImporter map[string]*types.Package
func(i typedIRCheckedConstantEarlyReturnTestImporter)Import(path string)(*types.Package,error){
    if p:=i[path];p!=nil{return p,nil}
    return nil,fmt.Errorf("unexpected neutral source import %s",path)
}

func typedIRCheckedConstantEarlyReturnTestPackage(t *testing.T,path,raw string,imports types.Importer)(*types.Package,*types.Info,*ast.File){
    t.Helper()
    fs:=token.NewFileSet()
    file,e:=parser.ParseFile(fs,"original.go",raw,parser.AllErrors)
    if e!=nil{t.Fatal(e)}
    info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
        Selections:map[*ast.SelectorExpr]*types.Selection{},Types:map[ast.Expr]types.TypeAndValue{}}
    conf:=types.Config{Importer:imports}
    pkg,e:=conf.Check(path,fs,[]*ast.File{file},info)
    if e!=nil{t.Fatal("actual legal neutral checked Go source",e)}
    return pkg,info,file
}

func TestTypedIRCheckedConstantEarlyReturnSource(t *testing.T){
    // Real independently checked imported constant source; no synthetic
    // check info or retrospective call graph. Tests execute no source body.
    flags,_,_:=typedIRCheckedConstantEarlyReturnTestPackage(t,"example.test/flags",`package flags
const Enabled=false
`,nil)
    imports:=typedIRCheckedConstantEarlyReturnTestImporter{flags.Path():flags}
    for _,tc:=range []struct{name,raw string;deny bool;tail,uses int}{
        {"local_const_disabled_instrumentation",`package example
const Enabled=false
func hidden(n int)
func run(n int){
    if !Enabled {return}
    hidden(n)
    defer hidden(n)
    go hidden(n)
}
`,false,3,1},
        {"cross_package_checked_const",`package example
import config "example.test/flags"
func hidden(n int)
func run(n int){
    if !config.Enabled {return}
    hidden(n)
}
`,false,1,1},
        {"checked_constant_arithmetic_and_boolean",`package example
const Disabled=false
func hidden(n int)
func run(n int){
    if (2*3 == 6) && !Disabled {return}
    hidden(n)
}
`,false,1,1},
        {"receiver_method_same_generic_rule",`package example
type Owner struct{}
const Disabled=false
func hidden(n int)
func(o *Owner) run(n int){
    if !Disabled {return}
    hidden(n)
}
`,false,1,1},
        {"literal_guard",`package example
func hidden(n int)
func run(n int){
    if true {return}
    hidden(n)
}
`,false,1,1},
        {"constant_false",`package example
const Enabled=false
func hidden(n int)
func run(n int){
    if Enabled {return}
    hidden(n)
}
`,true,0,0},
        {"nonconstant_same_spelling",`package example
var Enabled=false
func hidden(n int)
func run(n int){
    if !Enabled {return}
    hidden(n)
}
`,true,0,0},
        {"local_parameter_guard",`package example
func hidden(n int)
func run(n int,enabled bool){
    if !enabled {return}
    hidden(n)
}
`,true,0,0},
        {"runtime_call_condition",`package example
func hidden(n int)
func enabled() bool{return false}
func run(n int){
    if !enabled() {return}
    hidden(n)
}
`,true,0,0},
        {"short_circuit_call_not_constant_syntax",`package example
func hidden(n int)
func enabled() bool{return false}
func run(n int){
    if true || enabled() {return}
    hidden(n)
}
`,true,0,0},
        {"constant_builtin_call_deliberately_outside_grammar",`package example
func hidden(n int)
func run(n int){
    if len([1]byte{0})==1 {return}
    hidden(n)
}
`,true,0,0},
        {"constant_named_boolean_deliberately_outside_grammar",`package example
type Flag bool
const Disabled Flag=false
func hidden(n int)
func run(n int){
    if !Disabled {return}
    hidden(n)
}
`,true,0,0},
        {"effect_before_return",`package example
func hidden(n int)
func run(n int){
    hidden(n)
    if true {return}
    hidden(n)
}
`,true,0,0},
        {"effect_in_true_branch",`package example
func hidden(n int)
func run(n int){
    if true {hidden(n);return}
    hidden(n)
}
`,true,0,0},
        {"if_init_not_admitted",`package example
func hidden(n int)
func sample() int{return 1}
func run(n int){
    if x:=sample();true {_=x;return}
    hidden(n)
}
`,true,0,0},
        {"else_not_admitted",`package example
func hidden(n int)
func run(n int){
    if true {return}else{hidden(n)}
    hidden(n)
}
`,true,0,0},
        {"named_result",`package example
func hidden(n int)
func run(n int)(out int){
    if true {return}
    hidden(n)
    out=n
    return
}
`,true,0,0},
        {"explicit_result",`package example
func hidden(n int)
func run(n int)int{
    if true {return n}
    hidden(n)
    return 0
}
`,true,0,0},
        {"generic_source",`package example
func run[T any](n T){
    if true {return}
    _=n
}
`,true,0,0},
        {"unentered_tail_label_goto_conservative_refusal",`package example
func hidden(n int)
func run(n int){
    if true {return}
    goto done
done:
    hidden(n)
}
`,true,0,0},
        {"no_tail_to_account",`package example
func run(){
    if true {return}
}
`,true,0,0},
    }{
        t.Run(tc.name,func(t *testing.T){
            _,info,file:=typedIRCheckedConstantEarlyReturnTestPackage(t,"example.test/constreturn",tc.raw,imports)
            var decl *ast.FuncDecl
            var origin,other *types.Func
            for _,d:=range file.Decls{
                if f,ok:=d.(*ast.FuncDecl);ok{
                    fn,_:=info.Defs[f.Name].(*types.Func)
                    if f.Name.Name=="run"{decl,origin=f,fn}else if other==nil{other=fn}
                }
            }
            if decl==nil||origin==nil{t.Fatal("actual checked neutral function")}
            proof,e:=typedIRCheckedConstantEarlyReturnSourceFor(info,decl,origin)
            if tc.deny{
                if e==nil||proof!=nil{t.Fatal("unsupported checked source prefix admitted")}
                return
            }
            if e!=nil||proof==nil||proof.SourceAuthority||!proof.ConditionTrue||
                proof.Status!="checked_original_constant_true_early_return_source_only_no_graph_ir_authority"||
                proof.TailStatements!=tc.tail||proof.TailNodes<=0||proof.ConstantUses!=tc.uses||
                proof.declaration!=decl||proof.origin!=origin||proof.info!=info||
                !proof.matchesCheckedSource(info,decl,origin){
                t.Fatal("actual checked constant early-return source proof",e)
            }
            guard,ok:=decl.Body.List[0].(*ast.IfStmt)
            if !ok||proof.guard!=guard||proof.returned!=guard.Body.List[0]||len(proof.tail)!=len(decl.Body.List)-1{
                t.Fatal("different exact original if, return and tail identities")
            }
            for i,s:=range proof.tail{if s!=decl.Body.List[i+1]{t.Fatal("different original tail statement pointer")}}
            if other!=nil&&proof.matchesCheckedSource(info,decl,other){t.Fatal("different source origin admitted")}
        })
    }
}
