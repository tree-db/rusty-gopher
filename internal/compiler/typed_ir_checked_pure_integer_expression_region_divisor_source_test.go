package compiler

import (
    "errors"
    "go/ast"
    "go/constant"
    "go/token"
    "os"
    "path/filepath"
    "testing"
)

// An independently checked, nonzero integer constant is the current
// divisor authority for evaluated index division/remainder. A local
// value, even one initialized to a nonzero value, is not that proof.
// No native or generated command is executed by these source controls.
func TestTypedIRSequentialAtomicPointerComputedIndexCheckedDivisors(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\ntype Holder struct{entries []atomic.Pointer[Entry]}\nfunc cleanup(){println(\"cleanup\")}\n"
    for _,row:=range []struct{name,init,expression,index string;op token.Token;allowed bool}{
        {"constant_quotient","const divisor=2;","h.entries[i/divisor].Load()","i/divisor",token.QUO,true},
        {"folded_constant_remainder","alias:=h.entries;","alias[i%(1+1)].Load()","i%(1+1)",token.REM,true},
        {"zero_local_quotient_with_defer","defer cleanup();d:=0;","h.entries[i/d].Load()","i/d",token.QUO,false},
        {"zero_local_remainder_with_defer","defer cleanup();alias:=h.entries;d:=0;","alias[i%d].Load()","i%d",token.REM,false},
        {"unproved_nonzero_local","defer cleanup();d:=2;","h.entries[i/d].Load()","i/d",token.QUO,false},
        {"unproved_sampled_header_divisor","defer cleanup();alias:=h.entries;","alias[i%len(alias)].Load()","i%len(alias)",token.REM,false},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+"func main(){h:=&Holder{entries:make([]atomic.Pointer[Entry],4)};i:=3;"+row.init+
                "println("+row.expression+"==nil)}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/checkedindexdivisor\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,b,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if !row.allowed{
                var located *irRustError
                if p!=nil||q!=nil||e==nil||!errors.As(e,&located)||located==nil||located.span.File==0||located.span.Start<0||
                    located.span.End<=located.span.Start||located.span.End>len(source)||located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||
                    source[located.span.Start:located.span.End]!=row.index{
                    t.Fatal("expected actual unsupported divisor index span before emission, not an invariant/global refusal",e)
                }
                return
            }
            if e!=nil||p==nil||b==nil||q==nil||stock==nil||stock.atomics==nil{t.Fatal("actual ordinary checked divisor source/IR",e)}
            count:=0
            for _,f:=range p.Functions{
                proof,e:=stock.atomics.pointerSliceFrame(f)
                if e!=nil{t.Fatal(e)}
                if proof==nil{continue}
                for placeID,index:=range proof.indices{
                    span:=p.SpanNode(index.Index)
                    if span.File==0||span.Start<0||span.End<=span.Start||span.End>len(source)||
                        source[span.Start:span.End]!=row.index||placeID==0||int(placeID)>=len(f.Places)||
                        f.Places[placeID].Kind!=IRPlaceIndex{t.Fatal("actual original selected divisor index place")}
                    expr,ok:=ast.Unparen(index.Index).(*ast.BinaryExpr)
                    caller:=b.Graph.Instance(f.Instance)
                    if !ok||expr.Op!=row.op||caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{
                        t.Fatal("actual checked binary source expression")
                    }
                    cv:=caller.Package.Info.Types[ast.Unparen(expr.Y)].Value
                    if cv==nil||cv.Kind()!=constant.Int||constant.Sign(cv)==0{
                        t.Fatal("actual source divisor lacks the exact nonzero checked integer constant")
                    }
                    value:=f.Places[placeID].Index
                    producers:=0
                    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                        if len(i.Results)==1&&i.Results[0]==value{
                            if i.Op!=IRBinary||i.Token!=row.op||i.Span!=span||len(i.Inputs)!=2{
                                t.Fatal("actual selected divisor evaluation has a different typed IR producer")
                            }
                            producers++
                        }
                    }}
                    if producers!=1{t.Fatal("actual unique evaluated divisor index result")}
                    // A structurally valid, same-type zero constant is
                    // not the original checked nonzero source divisor.
                    rhsSpan:=p.SpanNode(ast.Unparen(expr.Y))
                    var divisor *IRInstr
                    for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
                        i:=&block.Instrs[j]
                        if i.Op==IRConst&&i.Span==rhsSpan&&i.Constant!=nil&&
                            i.Constant.Kind()==constant.Int&&constant.Compare(i.Constant,token.EQL,cv){
                            if divisor!=nil{t.Fatal("multiple actual checked divisor constant producers")}
                            divisor=i
                        }
                    }}
                    if divisor==nil{t.Fatal("missing exact evaluated checked constant divisor")}
                    original:=divisor.Constant
                    divisor.Constant=constant.MakeInt64(0)
                    structural:=verifyTypedIRFunction(p,f)
                    _,mismatch:=stock.atomics.pointerSliceFrame(f)
                    divisor.Constant=original
                    if structural!=nil||mismatch==nil{
                        t.Fatal("valid-IR forged zero divisor must fail exact original index source/IR proof",structural,mismatch)
                    }
                    if restored,e:=stock.atomics.pointerSliceFrame(f);e!=nil||restored==nil{
                        t.Fatal("restored original checked divisor proof",e)
                    }
                    count++
                }
            }
            if count!=1{t.Fatal("actual selected checked divisor index census")}
            if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary checked-divisor source emission",e)}
        })
    }
}
