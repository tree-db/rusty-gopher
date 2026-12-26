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

// The actual builtin call accepts a sole checked two-result expression.
// Its evaluation is one concrete direct call and both ordered result IDs
// are passed to the existing scalar complex renderer without erasing
// defined floating-point component identity.
func TestTypedIRComplexTupleComponentsEvaluatedOnce(t *testing.T) {
    p:=diagnosticCheckedCommand(t,`package main
type F32 float32
var calls int
func pair32()(F32,F32){calls++;return F32(0.25),F32(-0.5)}
func pair64()(float64,float64){calls++;return 1.125,-2.25}
func c32()complex64{return complex(pair32())}
func c64()complex128{return complex(pair64())}
func main(){println(c32(),c64(),calls)}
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
        if name!="c32"&&name!="c64"{continue}
        pair:=scope.Lookup("pair32")
        component:=scope.Lookup("F32").Type()
        width:=types.Float32
        representation:="C64::new("
        if name=="c64"{pair=scope.Lookup("pair64");component=types.Typ[types.Float64];width=types.Float64;representation="C128::new("}
        var outputs []IRValueID
        calls,complexCalls:=0,0
        e:=irRustEmitter{p:p,fn:f,complexScalars:true}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                if i.Op!=IRCall||i.Symbol==0{continue}
                object:=p.Symbols[i.Symbol].Object
                if object==pair{
                    calls++
                    if len(i.Inputs)!=0||len(i.Results)!=2||i.Callee!=0||i.Instance==0{t.Fatal("different actual pair call shape")}
                    outputs=append([]IRValueID(nil),i.Results...)
                }
                if object!=types.Universe.Lookup("complex"){continue}
                complexCalls++
                if calls!=1||len(outputs)!=2||len(i.Inputs)!=2||len(i.Results)!=1||
                    i.Inputs[0]!=outputs[0]||i.Inputs[1]!=outputs[1]{
                    t.Fatalf("complex did not consume one exact checked pair invocation: %s",name)
                }
                for _,v:=range i.Inputs{
                    typ:=p.Types[f.Values[v].Type].Go
                    basic,ok:=typ.Underlying().(*types.Basic)
                    if !ok||basic.Kind()!=width||!types.Identical(typ,component){t.Fatalf("different tuple component %s: %s",name,typ)}
                }
                code,err:=e.complexBuiltin(i,p.Symbols[i.Symbol])
                if err!=nil||!strings.Contains(code,representation){t.Fatalf("actual tuple-fed complex renderer %s: %q %v",name,code,err)}
            }
        }
        if calls!=1||complexCalls!=1{t.Fatalf("pair/complex invocation census %s: %d/%d",name,calls,complexCalls)}
        found[name]=true
    }
    if len(found)!=2{t.Fatalf("missing actual tuple constructors: %v",found)}
}

// Named result slots are ordinary no-defer value storage. Exercise
// both bare/explicit source returns, including a noncomplex function in
// the same actual program, with the unchanged scalar renderer.
func TestTypedIRComplexNoDeferNamedResultSlots(t *testing.T) {
    t.Setenv("GOCOMPILEDEBUG","")
    t.Setenv("GOEXPERIMENT","")
    check:=func(source string)*IRProgram{
        t.Helper()
        p:=diagnosticCheckedCommand(t,source)
        p.StockProfile=&typedIRStockProfile{GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
        b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
        if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
        return p
    }
    p:=check(`package main
func plain(v int)(out int){out=v+1;return}
func explicit(v int)(out int,ok bool){return v,true}
func c32(x float32)(z complex64){z=complex(x,x);return}
func c64(x float64)(z complex128,n int){return complex(x,-x),plain(2)}
func main(){println(plain(1));a,b:=explicit(3);println(a,b);println(c32(1));z,n:=c64(2);println(z,n)}
`)
    if ok,err:=prepareTypedIRComplexScalars(p,nil);err!=nil||!ok{t.Fatalf("actual no-defer named result profile refused: %v",err)}
    seen:=map[string]bool{}
    for _,f:=range p.Functions{
        if f.Decl==nil||f.Decl.Name==nil{continue}
        name:=f.Decl.Name.Name
        if name!="plain"&&name!="explicit"&&name!="c32"&&name!="c64"{continue}
        e:=irRustEmitter{p:p,fn:f,complexScalars:true}
        for _,block:=range f.Blocks{
            term:=block.Term
            if !term.UseResultSlots{continue}
            if seen[name]||!typedIRComplexNamedResultReturn(p,f,term)||e.functionHasDefer(){t.Fatalf("different checked no-defer named return %s",name)}
            seen[name]=true
            code,err:=e.terminator(term)
            if err!=nil||code!="return "+e.namedResultExpression()+";\n"||code=="return ();\n"{t.Fatalf("different actual named value return %s: %q %v",name,code,err)}
            malformed:=term;malformed.Inputs=[]IRValueID{1}
            if typedIRComplexNamedResultReturn(p,f,malformed){t.Fatal("malformed slot return with value input admitted")}
            if len(f.Results)==2{
                f.Results[0],f.Results[1]=f.Results[1],f.Results[0]
                if typedIRComplexNamedResultReturn(p,f,term){t.Fatal("reordered original result slots admitted")}
                f.Results[0],f.Results[1]=f.Results[1],f.Results[0]
            }
        }
    }
    if len(seen)!=4{t.Fatalf("missing actual named-result returns: %v",seen)}
    q:=check(`package main
func note(){println(1)}
func c(x float32)(z complex64){defer note();z=complex(x,x);return}
func main(){println(c(2))}
`)
    if ok,err:=prepareTypedIRComplexScalars(q,nil);ok||err==nil||!strings.Contains(err.Error(),"ordinary finite-storage and scalar-map ownership profile"){
        t.Fatalf("actual defer entered complex named result scope: %v",err)
    }
}
