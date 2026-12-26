package compiler

import(
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "testing"
)

func TestTypedIRArchivedNilAppendFactoryReaderAndReturnSource(t *testing.T){
    const prefix=`package neutral
type Reader interface{Read()}
type Appender interface{Append()}
type Owner struct{app Appender;reader Reader}
func inspect(r Reader)bool{return r!=nil}
func overwrite(r *Reader){*r=nil}
func prior(p bool,sr Reader)*Owner{return &Owner{reader:sr}}
`
    // Each case is actual checked Go source. The selected ordinary
    // assertion is identified by its real TypeAssertExpr, not its spelling.
    const ordinary=`if app,ok:=sr.(Appender);ok{t.app=app}`
    for _,tc:=range []struct{name,body string;stable,dominates bool}{
        {"unchanged_reader",`t:=&Owner{reader:sr}; _=inspect(sr); `+ordinary+`; return t`,true,true},
        {"nested_return_after_assertion",`t:=&Owner{reader:sr}; `+ordinary+`; if p{return t}; return t`,true,true},
        {"conditional_early_return",`t:=&Owner{reader:sr}; if p{return t}; `+ordinary+`; return t`,true,false},
        {"direct_early_return",`t:=&Owner{reader:sr}; return t; `+ordinary+`; return t`,true,false},
        {"goto_bypasses_assertion",`t:=&Owner{reader:sr}; if p{goto done}; `+ordinary+`; done:return t`,true,false},
        {"reader_reassignment",`t:=&Owner{reader:sr}; sr=nil; `+ordinary+`; return t`,false,true},
        {"reader_address",`t:=&Owner{reader:sr}; overwrite(&sr); `+ordinary+`; return t`,false,true},
        {"reader_derived_address",`t:=&Owner{reader:sr}; x:=&(sr); *x=nil; `+ordinary+`; return t`,false,true},
        {"reader_capture",`t:=&Owner{reader:sr}; func(){sr=nil}(); `+ordinary+`; return t`,false,false},
        {"reader_read_capture",`t:=&Owner{reader:sr}; func(){_ = sr}(); `+ordinary+`; return t`,false,false},
        {"deferred_recovery_control",`t:=&Owner{reader:sr}; defer func(){recover()}(); `+ordinary+`; return t`,true,false},
        {"forward_unchanged",`t:=prior(p,sr); return t`,true,false},
        {"forward_then_reassign",`t:=prior(p,sr); sr=nil; return t`,false,false},
        {"forward_then_address",`t:=prior(p,sr); overwrite(&sr); return t`,false,false},
        {"shadowed_reader_not_actual_slot",`t:=&Owner{reader:sr}; {sr:=1;sr++;_=sr}; `+ordinary+`; return t`,true,true},
    }{
        t.Run(tc.name,func(t *testing.T){
            fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,"ordinary.go",prefix+"func factory(p bool,sr Reader)*Owner{"+tc.body+"}",parser.AllErrors)
            if e!=nil{t.Fatal(e)}
            info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
            conf:=types.Config{}
            if _,e=conf.Check("neutral",fs,[]*ast.File{file},info);e!=nil{t.Fatal("legal checked neutral proof source",e)}
            decl:=file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
            origin:=info.Defs[decl.Name].(*types.Func)
            reader:=origin.Type().(*types.Signature).Params().At(1)
            parents:=typedIRDiagnosticParents(file)
            var assertion *ast.IfStmt
            for _,stmt:=range decl.Body.List{
                branch,ok:=stmt.(*ast.IfStmt)
                if !ok||branch.Init==nil{continue}
                if a,ok:=branch.Init.(*ast.AssignStmt);ok&&len(a.Rhs)==1{
                    if x,ok:=a.Rhs[0].(*ast.TypeAssertExpr);ok&&info.Uses[x.X.(*ast.Ident)]==reader{assertion=branch}
                }
            }
            if got:=typedIRArchivedNilAppendFactoryReaderStable(info,decl,reader,parents);got!=tc.stable{t.Fatalf("incoming interface parameter stability=%t want %t",got,tc.stable)}
            if got:=typedIRArchivedNilAppendFactoryAssertionDominatesReturns(decl,assertion);got!=tc.dominates{t.Fatalf("ordinary assertion dominates return=%t want %t",got,tc.dominates)}
        })
    }
}

func TestTypedIRArchivedNilAppendFreshLiteralAndWholeChildAccessSource(t *testing.T){
    const prefix=`package neutral
type Reader interface{Read()}
type Appender interface{Append()}
type Child struct{reader Reader; app Appender; keyApp Appender; keyReader Reader}
type Other struct{n int}
`
    setup:=func(t *testing.T,raw string)(*types.Info,*ast.File,*types.Named){
        t.Helper()
        fs:=token.NewFileSet()
        file,e:=parser.ParseFile(fs,"ordinary.go",prefix+raw,parser.AllErrors)
        if e!=nil{t.Fatal(e)}
        info:=&types.Info{Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Types:map[ast.Expr]types.TypeAndValue{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
        conf:=types.Config{}
        pkg,e:=conf.Check("neutral",fs,[]*ast.File{file},info)
        if e!=nil{t.Fatal("actual legal source",e)}
        return info,file,pkg.Scope().Lookup("Child").Type().(*types.Named)
    }
    for _,tc:=range []struct{name,literal string;good bool}{
        {"checked_keyed_omission",`&Child{reader:r}`,true},
        {"checked_empty_omission",`&Child{}`,true},
        {"positional_nonzero_selected",`&Child{r,a,nil,nil}`,false},
        {"positional_zero_selected_conservatively_refused",`&Child{r,nil,nil,nil}`,false},
        {"explicit_selected_appender",`&Child{reader:r,app:a}`,false},
        {"explicit_selected_keyaware",`&Child{reader:r,keyReader:r}`,false},
        {"explicit_selected_zero_conservatively_refused",`&Child{reader:r,keyApp:nil}`,false},
    }{
        t.Run(tc.name,func(t *testing.T){
            info,file,child:=setup(t,"func factory(r Reader,a Appender)*Child{t:="+tc.literal+";return t}")
            st:=child.Underlying().(*types.Struct)
            fields:=[]*types.Var{st.Field(1),st.Field(2),st.Field(3)}
            decl:=file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
            a:=decl.Body.List[0].(*ast.AssignStmt)
            if got:=typedIRArchivedNilAppendFreshSelectedInterfacesZero(info,a,child,fields);got!=tc.good{t.Fatalf("checked fresh literal selected field omission=%t want %t",got,tc.good)}
        })
    }
    for _,tc:=range []struct{name,body string;effect bool}{
        {"nonreceiver_whole_child_write",`*p=*q`,true},
        {"nonreceiver_whole_child_zero",`*p=Child{}`,true},
        {"nonreceiver_alias_whole_child_write",`r:=p;*r=*q`,true},
        {"whole_child_address_escape",`_ = &*p`,true},
        {"derived_selected_field_write",`(*p).app=nil`,true},
        {"same_nominal_read",`_ = *p`,false},
        {"other_nominal_write",`*other=Other{}`,false},
    }{
        t.Run(tc.name,func(t *testing.T){
            info,file,child:=setup(t,"func mutate(p,q *Child,other *Other){"+tc.body+"}")
            parents:=typedIRDiagnosticParents(file)
            decl:=file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
            got:=false
            ast.Inspect(decl.Body,func(n ast.Node)bool{
                if star,ok:=n.(*ast.StarExpr);ok&&typedIRArchivedNilAppendWholeChildAccess(info,star,child,parents){got=true}
                return true
            })
            if got!=tc.effect{t.Fatalf("checked actual whole-child pointer access=%t want %t",got,tc.effect)}
        })
    }
}
