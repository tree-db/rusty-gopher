package compiler

import "testing"

// The measured source-only expansion is distinct from the old Base-only
// role. This unit tests only the explicit plan's operation roster and
// empty provider-observer fence, not any source/effect/provider authority.
func TestTypedIRDependencyCapsuleLexicalExtendedPathSourceOnly(t *testing.T) {
    plan:=func(role,schema string,observers []typedIRDependencyCapsuleProviderSpec,paths ...string)*typedIRDependencyCapsulePlan{
        members:=func(names ...string)[]typedIRDependencyCapsuleMemberSpec{
            out:=[]typedIRDependencyCapsuleMemberSpec{}
            for _,name:=range names{out=append(out,typedIRDependencyCapsuleMemberSpec{Name:name,Kind:"function",Reason:"explicit unit source member"})}
            return out
        }
        p:=&typedIRDependencyCapsulePlan{
            manifest:typedIRDependencyCapsuleManifest{Schema:schema,ProviderObservers:observers,
                Packages:[]typedIRDependencyCapsulePackageSpec{
                    {Path:"path/filepath",Name:"filepath",Role:"stock_checked",Provider:role,Supported:members(paths...)},
                    {Path:"strings",Name:"strings",Role:"stock_checked",Provider:"stock_strings_byte_lexical",
                        Supported:members("TrimSpace","HasPrefix","HasSuffix","TrimSuffix","TrimPrefix","IndexByte")},
                    {Path:"strconv",Name:"strconv",Role:"stock_checked",Provider:"stock_strconv_parse_uint",Supported:members("ParseUint")},
                }},
            specs:map[string]*typedIRDependencyCapsulePackageSpec{},
        }
        for i:=range p.manifest.Packages{r:=&p.manifest.Packages[i];p.specs[r.Path]=r}
        return p
    }
    empty:=[]typedIRDependencyCapsuleProviderSpec{}
    observed:=[]typedIRDependencyCapsuleProviderSpec{{Role:"actual-observer-unit",ObservedPackages:[]string{},Reason:"explicit nonempty unit"}}
    old:="stock_filepath_base_checked"
    extended:="stock_filepath_base_dir_fromslash_checked"
    runtime:=typedIRByteLexicalExtendedPathRuntimeRole
    schema:="go2rust-dependency-capsules/v5"
    for _,tc:=range []struct{name string;p *typedIRDependencyCapsulePlan;ok,ext bool}{
        {"old_base",plan(old,schema,empty,"Base"),true,false},
        {"old_base_observer_shape_unchanged",plan(old,schema,observed,"Base"),true,false},
        {"extended_exact",plan(extended,schema,empty,"Base","Dir","FromSlash"),true,true},
        {"extended_missing_dir",plan(extended,schema,empty,"Base","FromSlash"),false,false},
        {"extended_extra_member",plan(extended,schema,empty,"Base","Dir","FromSlash","Clean"),false,false},
        {"extended_observer_refused",plan(extended,schema,observed,"Base","Dir","FromSlash"),false,false},
        {"extended_nil_observers_refused",plan(extended,schema,nil,"Base","Dir","FromSlash"),false,false},
        {"extended_wrong_schema",plan(extended,"go2rust-dependency-capsules/v4",empty,"Base","Dir","FromSlash"),false,false},
        {"runtime_exact_request",plan(runtime,schema,observed,"Base","Dir","FromSlash"),true,true},
        {"runtime_empty_refused",plan(runtime,schema,empty,"Base","Dir","FromSlash"),false,false},
        {"runtime_nil_refused",plan(runtime,schema,nil,"Base","Dir","FromSlash"),false,false},
        {"runtime_missing_dir",plan(runtime,schema,observed,"Base","FromSlash"),false,false},
        {"runtime_extra_member",plan(runtime,schema,observed,"Base","Dir","FromSlash","Clean"),false,false},
        {"runtime_wrong_schema",plan(runtime,"go2rust-dependency-capsules/v4",observed,"Base","Dir","FromSlash"),false,false},
        {"old_base_cannot_add_dir",plan(old,schema,empty,"Base","Dir"),false,false},
    }{
        t.Run(tc.name,func(t *testing.T){
            ok,err:=tc.p.checkedSelectedLexicalScope()
            wantRuntime:=tc.ok&&tc.p.specs["path/filepath"].Provider==runtime
            if (err==nil&&ok)!=tc.ok||tc.p.selectedLexicalExtendedPath()!=tc.ext||tc.p.selectedLexicalExtendedPathRuntime()!=wantRuntime{t.Fatalf("scope=%v, extended=%v, runtime=%v, error=%v",ok,tc.p.selectedLexicalExtendedPath(),tc.p.selectedLexicalExtendedPathRuntime(),err)}
        })
    }
    mixed:=plan(extended,schema,empty,"Base","Dir","FromSlash")
    mixed.manifest.Packages=append(mixed.manifest.Packages,typedIRDependencyCapsulePackageSpec{Path:"other",Name:"other",Role:"stock_checked",Provider:old})
    for i:=range mixed.manifest.Packages{r:=&mixed.manifest.Packages[i];mixed.specs[r.Path]=r}
    if yes,err:=mixed.checkedSelectedLexicalScope();err==nil||yes||mixed.selectedLexicalExtendedPath(){t.Fatalf("mixed source roles were not refused: %v %v",yes,err)}
    // The shape-only request does not supply a checked provider or any
    // final observer, source effect or linked startup projection.
    for _,row:=range []*typedIRSelectedByteLexicalCalls{nil,{}, {extendedPath:true}, {extendedPath:true,extendedRuntime:true}}{
        if row.extendedRuntimeReady(){t.Fatal("unbound extended lexical runtime emitted authority")}
    }
    for _,row:=range []*typedIRSelectedByteLexicalCalls{{extendedPath:true},{extendedPath:true,extendedRuntime:true}}{
        if assets,err:=row.assets();err==nil||assets!=nil{t.Fatal("unbound extended lexical runtime emitted assets")}
    }
}
