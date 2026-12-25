package compiler

import (
    "go/constant"
    "go/token"
    "go/types"
    "math"
    "strings"
    "testing"
)

func TestTypedIRComplexContainmentVisitsSharedTypesOnce(t *testing.T) {
    // A structurally shared, acyclic type graph; both fields use the same
    // pointer object and subtree. The census must retain visited nodes, not
    // recursively revisit the same type along every path.
    var root types.Type = types.Typ[types.Int]
    const depth = 20
    for level:=0;level<depth;level++ {
        p:=types.NewPointer(root)
        root=types.NewStruct([]*types.Var{
            types.NewField(token.NoPos,nil,"Left",p,false),
            types.NewField(token.NoPos,nil,"Right",p,false),
        },nil)
    }
    visited:=map[types.Type]bool{}
    if typedIRContainsComplex(root,visited)||len(visited)!=1+2*depth {
        t.Fatalf("wrong shared no-complex graph census: visited %d",len(visited))
    }
    // A false cycle edge is not a globally memoizable result. Either
    // independent root can still reach the complex field through its peer.
    p:=diagnosticCheckedCommand(t,`package main
type A struct { B *B; Z complex64 }
type B struct { A *A }
type N struct { Next *N }
func main(){}
`)
    scope:=p.SourcePackage(1).Type.Scope()
    for _,name:=range []string{"A","B"} {
        if !typedIRContainsComplex(scope.Lookup(name).Type(),map[types.Type]bool{}) {
            t.Fatalf("missed complex field from recursive root %s",name)
        }
    }
    if typedIRContainsComplex(scope.Lookup("N").Type(),map[types.Type]bool{}) {
        t.Fatal("invented complex containment for noncomplex cycle")
    }
}

func TestTypedIRComplexNamedFloatComponentsRetainCheckedType(t *testing.T) {
    p:=diagnosticCheckedCommand(t,`package main
type F32 float32
type F64 float64
func c32(x F32) complex64 { return complex(x,x) }
func c64(x F64) complex128 { return complex(x,x) }
func mixed(x float32) complex64 { return complex(x,1+1.0/(1<<24)+1.0/(1<<60)) }
func main(){println(c32(F32(0.1)),c64(F64(0.2)),mixed(0))}
`)
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil{t.Fatal(err)}
    if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
    scope:=p.SourcePackage(1).Type.Scope()
    found:=map[string]bool{}
    for _,f:=range p.Functions{
        if f.Decl==nil||f.Decl.Name==nil{continue}
        name:=f.Decl.Name.Name
        if name!="c32"&&name!="c64"&&name!="mixed"{continue}
        e:=irRustEmitter{p:p,fn:f,complexScalars:true}
        for _,block:=range f.Blocks{
            for _,ins:=range block.Instrs{
                if ins.Op!=IRCall||ins.Symbol==0||p.Symbols[ins.Symbol].Object!=types.Universe.Lookup("complex"){continue}
                if found[name]||len(ins.Inputs)!=2||len(ins.Results)!=1{t.Fatalf("different complex builtin call in %s",name)}
                found[name]=true
                width:=types.Float32
                representation:="C64::new("
                want:=types.Type(types.Typ[types.Float32])
                if name=="c32"{want=scope.Lookup("F32").Type()}
                if name=="c64"{want=scope.Lookup("F64").Type();width=types.Float64;representation="C128::new("}
                for _,value:=range ins.Inputs{
                    got:=p.Types[f.Values[value].Type].Go
                    if !types.Identical(got,want)||got.Underlying().(*types.Basic).Kind()!=width{
                        t.Fatalf("lost actual checked %s component type: %s",name,got)
                    }
                }
                code,err:=e.complexBuiltin(ins,p.Symbols[ins.Symbol])
                if err!=nil||!strings.Contains(code,representation){t.Fatalf("actual checked %s builtin renderer: %s %v",name,code,err)}
                if name=="mixed"{
                    var producer constant.Value
                    for _,bb:=range f.Blocks{
                        for _,i:=range bb.Instrs{
                            if i.Op==IRConst&&len(i.Results)==1&&i.Results[0]==ins.Inputs[1]{producer=i.Constant}
                        }
                    }
                    if producer==nil{t.Fatal("missing exact checked midpoint constant producer")}
                    got,_:=constant.Float32Val(producer)
                    if math.Float32bits(got)!=0x3f800001{t.Fatalf("midpoint complex component did not round directly to exact f32: %08x",math.Float32bits(got))}
                }
            }
        }
    }
    if len(found)!=3{t.Fatalf("missing checked scalar construction calls: %v",found)}
}
