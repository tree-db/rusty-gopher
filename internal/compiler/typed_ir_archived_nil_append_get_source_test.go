package compiler

import(
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

// Real checked Go source only. The lower operation is present and typed,
// but neither it nor the original Get body is executed or emitted here.
func TestTypedIRArchivedNilAppendGetCheckedSource(t *testing.T){
    const source=`package owned
type Owner struct{}
func (o *Owner) Lower(key,dst []byte)([]byte,error){return append(dst,key...),nil}
func (o *Owner) Other(key,dst []byte)([]byte,error){return append(dst,key...),nil}
func (o *Owner) Read(key []byte)([]byte,error){
    out,err:=o.Lower(key,nil)
    if err!=nil{return nil,err}
    if len(out)==0{return []byte{},nil}
    if cap(out)==len(out){return out,nil}
    owned:=make([]byte,len(out))
    copy(owned,out)
    return owned,nil
}
`
    for _,tc:=range []struct{name,old,new,extra string;deny bool}{
        {"exact_original_shape","","","",false},
        {"different_lower","o.Lower(key,nil)","o.Other(key,nil)","",true},
        {"non_nil_empty_dst","o.Lower(key,nil)","o.Lower(key,[]byte{})","",true},
        {"different_source_key","o.Lower(key,nil)","o.Lower([]byte{},nil)","",true},
        {"error_non_nil_bytes","if err!=nil{return nil,err}","if err!=nil{return out,err}","",true},
        {"error_identity_erased","if err!=nil{return nil,err}","if err!=nil{return nil,nil}","",true},
        {"empty_nil","return []byte{},nil","return nil,nil","",true},
        {"different_empty_condition","len(out)==0","len(out)==1","",true},
        {"wrong_capacity_branch","cap(out)==len(out)","cap(out)>=len(out)","",true},
        {"wrong_capacity_return","if cap(out)==len(out){return out,nil}","if cap(out)==len(out){return nil,nil}","",true},
        {"explicit_extra_capacity","make([]byte,len(out))","make([]byte,len(out),cap(out))","",true},
        {"reverse_copy","copy(owned,out)","copy(out,owned)","",true},
        {"different_final_slice","return owned,nil","return out,nil","",true},
        {"extra_source_statement","copy(owned,out)","copy(owned,out);out=out[:0]","",true},
        {"shadow_checked_len","","","
func len(x []byte)int{return 0}
",true},
        {"shadow_checked_copy","","","
func copy(dst,src []byte)int{return 0}
",true},
    }{
        t.Run(tc.name,func(t *testing.T){
            raw:=source
            if tc.old!=""{
                if strings.Count(raw,tc.old)!=1{t.Fatal("different exact source control anchor",tc.name)}
                raw=strings.Replace(raw,tc.old,tc.new,1)
            }
            raw+=tc.extra
            fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,"owned.go",raw,parser.AllErrors)
            if e!=nil{t.Fatal(e)}
            info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},
                Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
            conf:=types.Config{}
            pkg,e:=conf.Check("example.test/owned",fs,[]*ast.File{file},info)
            if e!=nil{t.Fatal("actual legal checked source control",e)}
            owner:=pkg.Scope().Lookup("Owner").Type().(*types.Named)
            set:=types.NewMethodSet(types.NewPointer(owner))
            origin:=set.Lookup(pkg,"Read").Obj().(*types.Func)
            lower:=set.Lookup(pkg,"Lower").Obj().(*types.Func)
            var decl *ast.FuncDecl
            for _,d:=range file.Decls{
                if f,ok:=d.(*ast.FuncDecl);ok&&info.Defs[f.Name]==origin{decl=f}
            }
            if decl==nil{t.Fatal("actual checked method declaration")}
            proof,e:=typedIRArchivedNilAppendGetSourceFor(info,decl,origin,lower)
            if tc.deny{
                if e==nil||proof!=nil{t.Fatal("unsupported checked source shape admitted")}
                return
            }
            if e!=nil||proof==nil||proof.Status!="checked_original_nil_append_owned_byte_result_source_only_no_provider_authority"||
                proof.SourceAuthority||!proof.NilDestination||!proof.ErrorReturnNil||!proof.EmptyReturnNonNil||
                !proof.ExactCapacityReturn||!proof.ExactOwnedCopyReturn||proof.origin!=origin||proof.operation!=lower||
                proof.appendLocal==proof.ownedLocal||proof.appendCall==nil||proof.copyCall==nil||proof.makeCall==nil{
                t.Fatal("actual exact checked nil-append owned byte result source proof",e)
            }
        })
    }
}
