package compiler

import (
    "crypto/sha1"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Portable maintained ordinary source/IR/emitter regression for the two
// authored local interface controls. Their historical native and Rust
// qualifications remain separate; this test never builds or runs them.
func TestTypedIRConditionalLocalInterfaceDispatchSourceEmission(t *testing.T){
    raw,e:=typedIRGoOutput(t.TempDir(),"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary canonical stock errors profile not selected")
    }
    for _,row:=range []struct{name,file,git string; size int}{
        {"all_shapes","main.go.txt","ee2fa7f6e3b6e5ee06a935168d7dc2abea8d467e",3918},
        {"changed_concrete_primary","review-main.go.txt","461ac3473144d248775e05227b07b1a6d8583c56",2824},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            base:=filepath.Join("..","..","testdata","typed_ir","conditional_interface_dispatch_neutral")
            for _,input:=range []struct{name,source,git string; size int}{
                {"go.mod","go.mod.txt","92c2e1a1984ef36b4fb5e903c576a77ce2dbf108",51},
                {"main.go",row.file,row.git,row.size},
            }{
                data,e:=os.ReadFile(filepath.Join(base,input.source))
                if e!=nil||len(data)!=input.size||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(data))),data...)))!=input.git{
                    t.Fatal("different exact authored ordinary dispatch source",input.source,e)
                }
                if e=os.WriteFile(filepath.Join(root,input.name),data,0600);e!=nil{t.Fatal(e)}
            }
            p,e:=loadTypedIR(root,".","omit")
            if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
                t.Fatal("actual ordinary checked source",e)
            }
            b,e:=prepareTypedIRReachableFunctions(p)
            if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{t.Fatal("actual ordinary graph",e)}
            // Same ordinary loader interface demand fixed point, with
            // the actual checked fixture's local dynamic receiver bodies.
            var q *typedIRInterfacePlanner
            complete:=false
            for attempt:=0;attempt<16;attempt++{
                if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
                inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
                roots,e:=inventory.localRoots();if e!=nil{t.Fatal(e)}
                ni,nc:=len(b.Graph.Instances()),len(b.Graph.Closures())
                if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
                if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{
                    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
                    continue
                }
                q,e=inventory.finish();if e!=nil{t.Fatal(e)}
                if _,e=prepareTypedIRStock(q,b);e!=nil{t.Fatal(e)}
                roots,e=q.dynamicMethodRoots();if e!=nil{t.Fatal(e)}
                ni,nc=len(b.Graph.Instances()),len(b.Graph.Closures())
                if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
                if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
                if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{continue}
                if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
                if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
                complete=true
                break
            }
            if !complete||q==nil{t.Fatal("actual ordinary dynamic graph did not reach fixed point")}
            pkg:=p.Compiler.pkgs["example.test/conditionaldispatch"]
            if pkg==nil||pkg.Type==nil||pkg.Info==nil{t.Fatal("actual checked local package")}
            named:=func(name string)*types.Named{
                obj,ok:=pkg.Type.Scope().Lookup(name).(*types.TypeName)
                if !ok||obj.IsAlias(){t.Fatal("actual source nominal type",name)}
                n,ok:=obj.Type().(*types.Named)
                if !ok{t.Fatal("actual named source type",name)}
                return n
            }
            method:=func(recv types.Type,name string)*types.Func{
                sel:=types.NewMethodSet(recv).Lookup(pkg.Type,name)
                if sel==nil{t.Fatal("actual checked method selection",name)}
                origin,ok:=sel.Obj().(*types.Func)
                if !ok{t.Fatal("actual checked method identity",name)}
                return origin
            }
            frame:=func(origin *types.Func)*IRFunction{
                ids:=b.Graph.byOrigin[origin]
                if len(ids)!=1{t.Fatal("actual unique demanded method frame",origin.Name())}
                f:=p.Function(b.functions[ids[0]])
                if f==nil||f.Decl==nil||f.Body!=f.Decl.Body||f.ManualAdapter!=0{t.Fatal("actual generated local method",origin.Name())}
                return f
            }
            store:=types.NewPointer(named("Store"))
            alternate:=named("Alternate")
            owner:=types.NewPointer(named("Owner"))
            fetch:=frame(method(owner,"Fetch"))
            expected:=map[string]string{"keyed":"ReadKey","primary":"Read","fallback":"Read"}
            sourceCalls:=map[string]*ast.CallExpr{}
            ast.Inspect(fetch.Body,func(n ast.Node)bool{
                call,ok:=n.(*ast.CallExpr);if !ok{return true}
                selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
                field,ok:=ast.Unparen(selector.X).(*ast.SelectorExpr);if !ok{return true}
                selection:=pkg.Info.Selections[field]
                if selection==nil||selection.Kind()!=types.FieldVal{return true}
                name:=selection.Obj().Name()
                want,ok:=expected[name];if !ok{return true}
                if selector.Sel.Name!=want||sourceCalls[name]!=nil{t.Fatal("different exact checked conditional call site",name)}
                sourceCalls[name]=call
                return true
            })
            if len(sourceCalls)!=len(expected){t.Fatal("actual three conditional interface call sites")}
            keys:=map[string]typedIRMethodID{}
            snippets:=[]string{}
            emitter:=irRustEmitter{p:p,fn:fetch,interfaces:q}
            for name,call:=range sourceCalls{
                ref,ok:=b.Graph.Resolve(fetch.Instance,call.Fun)
                if !ok||!ref.DynamicInterface||ref.Origin==nil{t.Fatal("actual original dynamic source call",name)}
                count:=0
                for _,bb:=range fetch.Blocks[1:]{for _,i:=range bb.Instrs{
                    if i.Op!=IRCallInterface||i.Span!=p.SpanNode(call){continue}
                    count++
                    if len(i.Inputs)==0||len(i.Results)!=3{t.Fatal("actual original interface tuple",name)}
                    recv:=typedIRMethodSiteValueType(p,fetch,i.Inputs[0])
                    obj,e:=irInterfaceMethodObject(p,i.Symbol)
                    if e!=nil||obj==nil||obj.Origin()!=ref.Origin.Origin(){t.Fatal("actual interface method symbol",name,e)}
                    plan,e:=q.MethodFor(recv,obj)
                    if e!=nil||plan==nil||plan.Method==0||plan.Signature.Results().Len()!=3{t.Fatal("actual dynamic invocation",name,e)}
                    keys[name]=plan.Method
                    code,handled,e:=emitter.interfaceInstruction(i)
                    if e!=nil||!handled||!strings.Contains(code,fmt.Sprintf("MethodKey(%d)",plan.Method))||!strings.Contains(code,"bind_method"){t.Fatal("actual common dynamic emitter",name,e)}
                    snippets=append(snippets,code)
                }}
                if count!=1{t.Fatal("actual unique source-spanned interface call",name,count)}
            }
            if keys["primary"]==0||keys["primary"]!=keys["fallback"]||keys["keyed"]==0||keys["keyed"]==keys["primary"]{t.Fatal("actual checked interface method keys")}
            // Both concrete types enter the same checked primary Reader
            // method key. The focused source also changes the same owner
            // field between calls; the emitted call must remain dynamic.
            checkDynamic:=func(recv types.Type,name string,key typedIRMethodID){
                origin:=method(recv,name)
                count:=0
                for _,d:=range q.dynamic{
                    if !types.Identical(d.Go,recv)||!q.boxed[d.ID]{continue}
                    for _,m:=range d.Methods{
                        if m.ID!=key{continue}
                        symbol:=q.methodSymbols[m.Selection]
                        f:=p.Function(symbol)
                        if symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=origin||f==nil||f!=frame(origin){
                            t.Fatal("actual concrete dynamic method binding",name)
                        }
                        count++
                    }
                }
                if count!=1{t.Fatal("actual distinct boxed receiver method",name,count)}
            }
            checkDynamic(store,"Read",keys["primary"])
            checkDynamic(alternate,"Read",keys["primary"])
            checkDynamic(store,"ReadKey",keys["keyed"])
            countOp:=func(f *IRFunction,op IROp)int{
                n:=0
                for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{if i.Op==op{n++}}}
                return n
            }
            if countOp(fetch,IRIsNil)!=4||countOp(frame(method(store,"Read")),IRIsNil)!=1||
                countOp(frame(method(store,"ReadKey")),IRIsNil)!=2||countOp(frame(method(store,"finish")),IRCopy)!=1{
                t.Fatal("actual nil owner/field/receiver/key guards and ordinary alias/copy branch")
            }
            if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual common ordinary dispatch Rust emission",e)}
            if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0||len(p.Compiler.files["src/go_interface.rs"])==0{t.Fatal("actual generated crate and interface runtime")}
            for _,code:=range snippets{
                found:=false
                for path,data:=range p.Compiler.files{
                    if strings.HasSuffix(path,".rs")&&strings.Contains(string(data),code){found=true;break}
                }
                if !found{t.Fatal("actual generated Rust lost checked dynamic call")}
            }
        })
    }
}
