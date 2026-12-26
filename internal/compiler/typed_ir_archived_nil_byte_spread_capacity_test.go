package compiler

import(
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRArchivedDirectNilByteSpreadCheckedLower(t *testing.T){
    const good=`package owned
type View struct{}
var Other error
func (v *View) Lower(key,dst []byte)([]byte,error){
    if len(key)==0{return dst,nil}
    if key[0]==0{return dst,Other}
    raw:=key
    return append(dst,raw...),nil
}
`
    for _,tc:=range []struct{name,old,new,extra string;deny bool}{
        {"exact_direct_source","","","",false},
        {"nonspread","append(dst,raw...)","append(dst,raw[0])","",true},
        {"different_destination","append(dst,raw...)","append([]byte{},raw...)","",true},
        {"escaped_destination","raw:=key","raw:=key;_=&dst","",true},
        {"reassigned_destination","raw:=key","raw:=key;dst=raw","",true},
        {"returned_alias","raw:=key","raw:=dst","",true},
        {"arbitrary_result","append(dst,raw...)","raw","",true},
        {"spread_with_non_nil_error","return append(dst,raw...),nil","return append(dst,raw...),Other","",true},
        {"shadow_builtin","","","
func append(dst []byte,raw ...byte)[]byte{return raw}
",true},
        {"deferred_recovery","raw:=key","raw:=key;defer func(){_ = recover()}()","",true},
        {"named_results","([]byte,error){","(result []byte,err error){","",true},
    }{
        t.Run(tc.name,func(t *testing.T){
            raw:=good
            if tc.old!=""{
                if strings.Count(raw,tc.old)!=1{t.Fatal("different exact source control anchor",tc.name)}
                raw=strings.Replace(raw,tc.old,tc.new,1)
            }
            raw+=tc.extra
            fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,"owned.go",raw,parser.AllErrors);if e!=nil{t.Fatal(e)}
            info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
                Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
            cfg:=types.Config{}
            pkg,e:=cfg.Check("example.test/owned",fs,[]*ast.File{file},info)
            if e!=nil{t.Fatal("actual legal checked lower source",e)}
            fn:=types.NewMethodSet(types.NewPointer(pkg.Scope().Lookup("View").Type().(*types.Named))).Lookup(pkg,"Lower").Obj().(*types.Func)
            var decl *ast.FuncDecl
            for _,node:=range file.Decls{
                if f,ok:=node.(*ast.FuncDecl);ok&&info.Defs[f.Name]==fn{decl=f}
            }
            if decl==nil{t.Fatal("actual checked lower declaration")}
            proof,e:=typedIRArchivedNilAppendDirectLowerSourceFor(info,decl,fn)
            if tc.deny{
                if e==nil||proof!=nil{t.Fatal("unsupported checked direct lower destination behavior admitted")}
            }else if e!=nil||proof==nil||proof.SourceAuthority||proof.NilReturnSites!=2||proof.SpreadReturnSites!=1||proof.origin!=fn{
                t.Fatal("actual direct nil destination source proof",e)
            }
        })
    }
}

// Arithmetic-only controls; the real profile uses independently rehashed
// pinned actual SDK classes. No fabricated source/profile authority.
func TestTypedIRArchivedNilByteSpreadRoundedCapacity(t *testing.T){
    classes:=[]int{0,8,16,24,32,48,64,32768}
    for _,tc:=range []struct{n,want int}{
        {0,0},{1,8},{7,8},{8,8},{9,16},{15,16},{16,16},{17,24},{31,32},{32,32},{33,48},
        {32759,32768},{32760,32768},{32761,32768},{32768,32768},{32769,40960},
    }{
        got,e:=typedIRArchivedNilByteSpreadRoundedCapacity(classes,tc.n)
        if e!=nil||got!=tc.want{t.Fatal(tc.n,got,e,"want",tc.want)}
    }
    for _,n:=range []int{-1,int(^uint(0)>>1)}{
        if _,e:=typedIRArchivedNilByteSpreadRoundedCapacity(classes,n);e==nil{t.Fatal("invalid capacity admitted",n)}
    }
}
