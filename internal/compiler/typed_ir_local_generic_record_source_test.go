package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Independent ordinary source test of source origin, outer instance,
// inner tuple and concrete record identity. No reflection, unsafe,
// native fixture or Rust execution is involved.
func TestTypedIRLocalGenericRecordConcreteIdentitySourceEmission(t *testing.T){
    source:=`package main
func gather[A any](a A) int {
    type First[B any] struct { outer A; inner B }
    type Other[B any] struct { outer A; inner B }
    type Phantom[B any] struct { count int }
    one:=First[A]{outer:a,inner:a}
    two:=First[int]{outer:a,inner:7}
    three:=First[uint16]{outer:a,inner:13}
    distinct:=Other[int]{outer:a,inner:9}
    ghost:=Phantom[int]{count:5}
    ghostTwo:=Phantom[uint16]{count:6}
    two.outer=one.outer
    return two.inner+int(three.inner)+distinct.inner+ghost.count+ghostTwo.count
}
func main(){println(gather[int](3),gather[string]("value"),gather[int](8))}
`
    root:=t.TempDir()
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericidentity\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil||b.Graph==nil||b.Graph.localGenericProgram!=p{
        t.Fatal("actual ordinary local generic source graph and concrete IR",e)
    }
    graph:=b.Graph
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{t.Fatal("actual ordinary checked local generic source owner")}
    outer:=typedIRNamedFunction(t,owner,"gather")
    outerSig:=outer.Type().(*types.Signature)
    checkedOuter:=outerSig.TypeParams().At(0)
    original:=graph.decls[outer].decl
    if original==nil||original.Body==nil{t.Fatal("actual selected original generic source body")}
    origins:=map[string]*types.Named{}
    ast.Inspect(original.Body,func(n ast.Node)bool{
        spec,ok:=n.(*ast.TypeSpec)
        if !ok{return true}
        obj,ok:=owner.Info.Defs[spec.Name].(*types.TypeName)
        if !ok||obj==nil||obj.IsAlias(){t.Fatal("actual original local generic nominal")}
        named,ok:=obj.Type().(*types.Named)
        if !ok||named.Obj()!=obj||named.Origin()!=named||named.TypeParams().Len()!=1||
            named.TypeParams().At(0)==checkedOuter||graph.templateLocalOwners[obj]!=original||origins[obj.Name()]!=nil{
            t.Fatal("actual distinct checked source owner and inner parameter")
        }
        origins[obj.Name()]=named
        return true
    })
    if len(origins)!=3||origins["First"]==nil||origins["Other"]==nil||origins["Phantom"]==nil{
        t.Fatal("actual three independent original local declarations")
    }
    sourceTypes:=map[*ast.CompositeLit]*types.Named{}
    ast.Inspect(original.Body,func(n ast.Node)bool{
        lit,ok:=n.(*ast.CompositeLit)
        if !ok{return true}
        named,ok:=owner.Info.TypeOf(lit).(*types.Named)
        if !ok||origins[named.Origin().Obj().Name()]!=named.Origin()||
            named.TypeArgs().Len()!=1||sourceTypes[lit]!=nil{t.Fatal("actual original local generic record composite")}
        sourceTypes[lit]=named
        return true
    })
    if len(sourceTypes)!=6{t.Fatal("actual six original selected local generic record uses")}
    type observation struct{
        instance IRInstanceID
        origin *types.TypeName
        inner types.Type
        concrete *types.Named
        ir IRTypeID
    }
    observations:=[]observation{}
    instanceIDs:=map[IRInstanceID]bool{}
    physicalIDs:=map[IRTypeID]bool{}
    for _,outerType:=range []types.Type{types.Typ[types.Int],types.Typ[types.String]}{
        instance:=typedIRInstanceByArgs(t,graph,outer,outerType)
        if instance==nil||instance.Decl!=original||instanceIDs[instance.ID]{t.Fatal("actual distinct selected outer instances")}
        instanceIDs[instance.ID]=true
        function:=p.Function(b.functions[instance.ID])
        if function==nil||function.Instance!=instance.ID{t.Fatal("actual lowered concrete outer frame")}
        for lit,sourceType:=range sourceTypes{
            arg,err:=graph.ActualType(instance.ID,sourceType.TypeArgs().At(0))
            if err!=nil{t.Fatal("actual independent concrete inner type argument",err)}
            actual,err:=graph.ActualType(instance.ID,sourceType)
            named,ok:=actual.(*types.Named)
            if err!=nil||!ok||named.Obj()==sourceType.Origin().Obj()||
                named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0{
                t.Fatal("actual materialized distinct concrete local nominal",actual,err)
            }
            again,err:=graph.ActualType(instance.ID,sourceType)
            if err!=nil||again!=named{t.Fatal("actual same source instance reuse",err)}
            record,ok:=named.Underlying().(*types.Struct)
            if !ok{t.Fatal("actual concrete local record")}
            origin:=sourceType.Origin().Obj()
            if origin==origins["Phantom"].Obj(){
                if record.NumFields()!=1||!types.Identical(record.Field(0).Type(),types.Typ[types.Int]){
                    t.Fatal("actual phantom concrete underlying")
                }
            }else{
                if record.NumFields()!=2||!types.Identical(record.Field(0).Type(),outerType)||
                    !types.Identical(record.Field(1).Type(),arg){t.Fatal("actual concrete outer and inner record field types")}
            }
            var id IRTypeID
            for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,named){
                if id!=0{t.Fatal("actual unique concrete nominal IR ID")};id=row.ID
            }}
            if id==0{t.Fatal("actual reached concrete record in typed IR")}
            found:=0
            for _,bb:=range function.Blocks[1:]{for _,i:=range bb.Instrs{
                if i.Op==IRComposite&&i.Span==p.SpanNode(lit){
                    if i.Type!=id||len(i.Results)!=1||function.Values[i.Results[0]].Type!=id{
                        t.Fatal("actual selected concrete record composite identity")
                    }
                    found++
                }
            }}
            if found!=1{t.Fatal("actual exactly one concrete source composite")}
            physicalIDs[id]=true
            observations=append(observations,observation{instance.ID,origin,arg,named,id})
        }
    }
    if len(instanceIDs)!=2||len(observations)!=12||len(physicalIDs)!=11{
        t.Fatal("actual concrete outer/inner identity census; same inner tuple under int must converge",len(physicalIDs))
    }
    for i,a:=range observations{for j,b:=range observations{
        same:=a.instance==b.instance&&a.origin==b.origin&&types.Identical(a.inner,b.inner)
        if same!=types.Identical(a.concrete,b.concrete)||same!=(a.concrete==b.concrete)||same!=(a.ir==b.ir){
            t.Fatal("actual local generic nominal identity is the original outer/origin/inner tuple",i,j)
        }
        if a.origin==origins["Phantom"].Obj()&&b.origin==a.origin&&!types.Identical(a.concrete.Underlying(),b.concrete.Underlying()){
            t.Fatal("actual phantom case must distinguish nominal identity despite identical underlying")
        }
    }}
    // No uninstantiated local generic template becomes a storage row.
    for _,row:=range p.Types[1:]{
        if named,ok:=row.Go.(*types.Named);ok{
            if original:=origins[named.Origin().Obj().Name()];original!=nil&&named.Origin()==original{
                t.Fatal("raw local generic declaration escaped as concrete IR storage")
            }
        }
    }
    // The recursive specialization example is itself rejected by
    // the Go checker (the local declaration is implicitly scoped to
    // its outer generic parameters). Exercise the actual existing
    // graph admission boundary directly instead: a completed caller
    // nominal cannot create even one new specialization of the
    // original generic declaration.
    existing:=append([]IRInstanceID{},graph.byOrigin[outer]...)
    total:=len(graph.Instances())
    for _,actualArg:=range []types.Type{observations[0].concrete,types.NewSlice(observations[0].concrete)}{
        id,err:=graph.intern(outer,[]types.Type{actualArg})
        if id!=0||err==nil||!strings.Contains(err.Error(),typedIRLocalGenericStorageRefusal+": type argument escapes the original outer instance before callee interning"){
            t.Fatal("actual graph cannot intern a caller nominal or containing actual type",id,err)
        }
        after:=graph.byOrigin[outer]
        if len(graph.Instances())!=total||len(after)!=len(existing){t.Fatal("actual rejected graph admission mutated the instance census")}
        for j:=range existing{if after[j]!=existing[j]{t.Fatal("actual rejected graph admission changed the original instances")}}
    }
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary concrete local generic source emission",e)}
    layouts:=string(p.Compiler.files["src/go_memory_types.rs"])
    for id:=range physicalIDs{
        if strings.Count(layouts,fmt.Sprintf("pub struct Record_%d {",id))!=1{
            t.Fatal("actual one emitted physical ordinary record declaration for concrete nominal IR ID",id)
        }
    }
}

func TestTypedIRLocalGenericRecordAdjacentSourceRefusals(t *testing.T){
    rows:=[]struct{name,source,want string}{
        {"recursive",`package main
func f[A any](a A) int { type Cell[B any] struct{ value B; next *Cell[B] }; x:=Cell[int]{value:3}; return x.value }
func main(){println(f(2))}
`,"recursive local generic record expansion is not yet lowered"},
        {"nonrecord",`package main
func f[A any](a A) int { type Cell[B any] []B; x:=Cell[int]{3}; return x[0] }
func main(){println(f(2))}
`,"local generic nominal requires an ordinary record"},
        {"interface",`package main
func f[A any](a A) bool { type Cell[B any] struct{ value B }; x:=Cell[any]{value:3}; return x.value!=nil }
func main(){println(f(2))}
`,"unproved concrete local generic record type argument"},
        {"closure",`package main
func f[A any](a A) int { run:=func()int{type Cell[B any] struct{ value B };x:=Cell[int]{value:3};return x.value};return run() }
func main(){println(f(2))}
`,"generic local type with its own type parameters is not yet lowered"},
        {"interface_escape",`package main
func f[A any](a A) bool { type Cell[B any] struct{ value B }; x:=Cell[int]{value:3}; var y any=x; return y!=nil }
func main(){println(f(2))}
`,typedIRLocalGenericStorageRefusal},
        {"generic_argument_escape",`package main
func identity[T any](x T) T { return x }
func f[A any](a A) int { type Cell[B any] struct{ value B }; x:=Cell[int]{value:3}; y:=identity(x); return y.value }
func main(){println(f(2))}
`,typedIRLocalGenericStorageRefusal},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        root:=t.TempDir()
        if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericadjacent\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(row.source),0600);e!=nil{t.Fatal(e)}
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal ordinary checked adjacent source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if e==nil{e=lowerTypedIRInstances(p,b)}
        if e==nil||!strings.Contains(e.Error(),row.want)||len(p.Compiler.files["src/go/main.rs"])!=0{
            t.Fatal("actual explicit adjacent source-only refusal before ordinary emission",e)
        }
    })}
}

func TestTypedIRLocalGenericRecordMemoIndependentActiveOriginSource(t *testing.T){
    for _,row:=range []struct{name,prior,inner string}{
        {"cold-direct","","Cell[int]"},
        {"warm-direct","var warm Cell[int]; println(warm.value);","Cell[int]"},
        {"cold-contained","","[]Cell[int]"},
        {"warm-contained","var warm []Cell[int]; println(len(warm));","[]Cell[int]"},
    }{t.Run(row.name,func(t *testing.T){
        src:="package main\nfunc f[A any](a A) int { type Cell[B any] struct{ value B }; "+row.prior+" var nested Cell["+row.inner+"]; _=nested; return 1 }\nfunc main(){println(f(2))}\n"
        root:=t.TempDir()
        if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericmemo\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(src),0600);e!=nil{t.Fatal(e)}
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal checked nested ordinary source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if e==nil{e=lowerTypedIRInstances(p,b)}
        if e==nil||!strings.Contains(e.Error(),"recursive local generic record expansion is not yet lowered")||len(p.Compiler.files["src/go/main.rs"])!=0{
            t.Fatal("actual same-origin refusal independent of prior memo order",e)
        }
    })}
}

// Checked compile-time type observations only. No evaluated unsafe
// operation, address calculation, generated binary or runtime.
func TestTypedIRLocalGenericRecordCheckedLayoutObservationSource(t *testing.T){
    rows:=[]struct{name,prior,query string;refuse bool}{
        {"query-only","","unsafe.Sizeof(Cell[int]{})",true},
        {"other-origin-only","type Other[B any] struct{ value B }; x:=Other[int]{value:3}; println(x.value);","unsafe.Sizeof(Cell[int]{})",true},
        {"align-query-only","","unsafe.Alignof(Cell[int]{})",true},
        {"offset-query-only","","unsafe.Offsetof(Cell[int]{}.value)",true},
        {"nested-array-bound-query-only","","unsafe.Sizeof([unsafe.Sizeof(Cell[int]{})]byte{})",true},
        {"nested-array-element-bound","","unsafe.Sizeof([2][unsafe.Sizeof(Cell[int]{})]byte{})",true},
        {"inferred-array-maximum-key","","unsafe.Sizeof([...]byte{unsafe.Sizeof(Cell[int]{}):0})",true},
        {"inferred-array-maximum-following-run","","unsafe.Sizeof([...]byte{unsafe.Sizeof(Cell[int]{}):0,1,2})",true},
        {"unrelated-inferred-smaller-key","","unsafe.Sizeof([...]byte{unsafe.Sizeof(Cell[int]{}):0,40:1})",false},
        {"unrelated-explicit-array-key","","unsafe.Sizeof([40]byte{unsafe.Sizeof(Cell[int]{}):0})",false},
        {"unrelated-inferred-array-value","","unsafe.Sizeof([...]uintptr{unsafe.Sizeof(Cell[int]{})})",false},
        {"unrelated-fixed-aggregate-call-argument","","unsafe.Sizeof(fixed([unsafe.Sizeof(Cell[int]{})]byte{}))",false},
        {"unrelated-fixed-generic-result-argument","","unsafe.Sizeof(fixedGeneric[[unsafe.Sizeof(Cell[int]{})]byte]([unsafe.Sizeof(Cell[int]{})]byte{}))",false},
        {"generic-dependent-result-bound","","unsafe.Sizeof(identity([unsafe.Sizeof(Cell[int]{})]byte{}))",true},
        {"generic-explicit-dependent-result-bound","","unsafe.Sizeof(identity[[unsafe.Sizeof(Cell[int]{})]byte]([unsafe.Sizeof(Cell[int]{})]byte{}))",true},
        {"generic-inferred-array-result-key","","unsafe.Sizeof(identity([...]byte{unsafe.Sizeof(Cell[int]{}):0}))",true},
        {"generic-indexed-inferred-outer-key-irrelevant","","unsafe.Sizeof(identity([...][1]byte{unsafe.Sizeof(Cell[int]{}):[1]byte{}})[0])",false},
        {"dereferenced-typed-pointer-array-bound","","unsafe.Sizeof(*(*[unsafe.Sizeof(Cell[int]{})]byte)(nil))",true},
        {"indexed-outer-bound-irrelevant","","unsafe.Sizeof([unsafe.Sizeof(Cell[int]{})][1]byte{}[0])",false},
        {"indexed-element-bound","","unsafe.Sizeof([1][unsafe.Sizeof(Cell[int]{})]byte{}[0])",true},
        {"selected-other-field-bound-irrelevant","","unsafe.Sizeof(struct{skip [unsafe.Sizeof(Cell[int]{})]byte; selected [1]byte}{}.selected)",false},
        {"selected-field-bound","","unsafe.Sizeof(struct{skip [1]byte; selected [unsafe.Sizeof(Cell[int]{})]byte}{}.selected)",true},
        {"unrelated-containing-pointer-field","","unsafe.Sizeof(struct{p *[unsafe.Sizeof(Cell[int]{})]byte}{})",false},
        {"explicit-function-result-bound","","unsafe.Sizeof(func() [unsafe.Sizeof(Cell[int]{})]byte { return [unsafe.Sizeof(Cell[int]{})]byte{} }())",true},
        {"offset-containing-field-bound","","unsafe.Offsetof(struct{padding [unsafe.Sizeof(Cell[int]{})]byte; value int}{}.value)",true},
        {"offset-typed-pointer-containing-field-bound","","unsafe.Offsetof((*struct{padding [unsafe.Sizeof(Cell[int]{})]byte; value int})(nil).value)",true},
        {"unrelated-typed-pointer-layout","","unsafe.Sizeof((*[unsafe.Sizeof(Cell[int]{})]byte)(nil))",false},
        {"unrelated-scalar-unevaluated-body","x:=Cell[int]{value:3}; println(x.value);","unsafe.Sizeof(func() int { return len([]Cell[int]{}) }())",false},
        {"unrelated-scalar-array-argument","x:=Cell[int]{value:3}; println(x.value);","unsafe.Sizeof(func(_ [unsafe.Sizeof(Cell[int]{})]byte) int { return 3 }([unsafe.Sizeof(Cell[int]{})]byte{}))",false},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        src:="package main\nimport \"unsafe\"\nfunc fixed(any) [1]byte {return [1]byte{1}}\nfunc fixedGeneric[T any](T) [1]byte {return [1]byte{1}}\nfunc identity[T any](x T) T {return x}\nfunc f[A any](a A) uintptr { type Cell[B any] struct{ value B }; "+row.prior+" return "+row.query+" }\nfunc main(){println(f(2))}\n"
        root:=t.TempDir()
        if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericlayoutquery\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(src),0600);e!=nil{t.Fatal(e)}
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual legal checked layout source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual selected source query graph",e)}
        e=lowerTypedIRInstances(p,b)
        if row.refuse{
            if e==nil||!strings.Contains(e.Error(),typedIRLocalGenericStorageRefusal)||len(p.Compiler.files["src/go/main.rs"])!=0{
                t.Fatal("actual checked layout type observation refused before emission",e)
            }
            return
        }
        if e!=nil{t.Fatal("actual unrelated layout result type remains supported",e)}
    })}
}

func TestTypedIRLocalGenericRecordCalleeAdmissionSource(t *testing.T){
    rows:=[]struct{name,source string;refusal bool}{
        {"acyclic-direct",`package main
func consume[T any](x T) int { return 1 }
func f[A any](a A) int {
    type Cell[B any] struct{ value B }
    x:=Cell[int]{value:3}
    return consume[Cell[int]](x)
}
func main(){println(f[int](2))}
`,true},
        {"acyclic-containing",`package main
func consume[T any](x T) int { return 1 }
func f[A any](a A) int {
    type Cell[B any] struct{ value B }
    var x []Cell[int]
    return consume[[]Cell[int]](x)
}
func main(){println(f[int](2))}
`,true},
        {"acyclic-alias",`package main
func consume[T any](x T) int { return 1 }
func f[A any](a A) int {
    type Cell[B any] struct{ value B }
    type Alias = Cell[int]
    x:=Alias{value:3}
    return consume[Alias](x)
}
func main(){println(f[int](2))}
`,true},
        {"same-ordinary-callee-argument",`package main
func f[A any](a A,n int) int {
    type Cell[B any] struct{ value B }
    x:=Cell[int]{value:3}
    if n==0{return x.value}
    return f[A](a,n-1)
}
func main(){println(f[int](2,1))}
`,false},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        root:=t.TempDir()
        if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/localgenericcallee\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(row.source),0600);e!=nil{t.Fatal(e)}
        p,e:=loadTypedIR(root,".","omit")
        if e!=nil||p==nil||p.Compiler==nil{t.Fatal("actual checked ordinary local generic callee source",e)}
        b,e:=prepareTypedIRReachableFunctions(p)
        if row.refusal{
            if e==nil||!strings.Contains(e.Error(),typedIRLocalGenericStorageRefusal+": type argument escapes the original outer instance before callee interning")||
                len(p.Compiler.files["src/go/main.rs"])!=0{
                t.Fatal("actual pre-intern source graph refusal, not delayed lowering",e)
            }
            return
        }
        if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary recursive instance graph",e)}
        if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("ordinary recursive call with unchanged scalar actual type remains supported",e)}
    })}
}
