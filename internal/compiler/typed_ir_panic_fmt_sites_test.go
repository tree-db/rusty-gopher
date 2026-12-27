package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

// Independently prove a complete entered-context graph with three
// physically distinct format families. No application is built or
// executed; the source may contain a fatal branch but it is never run.
func TestTypedIRPanicEnteredFmtSitesActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,format,main string;leaf,active,admit bool}{
        {"completed","%q",`func main(){work();check(false)}`,true,false,true},
        {"active-ancestor","%q",`func main(){defer add(7);defer collect(8,9);check(false);work()}`,true,true,false},
        {"unproved-verb","%v",`func main(){work();check(false)}`,false,false,false},
    }{
        t.Run(row.name,func(t *testing.T){
            source:=`package main
import "fmt"
var history string
func add(n int){history+=fmt.Sprint(n)}
func collect(v ...any){history+=fmt.Sprint(v...)}
func render(n int)string{return fmt.Sprintf("%d",n)}
func work(){defer add(1);defer collect(2,3);history+=render(4)}
func check(bad bool){if bad{fmt.Printf("actual result: `+row.format+`\n",history);panic("checked branch")}}
`+row.main+"\n"
            dir:=t.TempDir()
            for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-entered-fmt-sites\n\ngo 1.23\n","main.go":source}{
                if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(dir,".","omit")
            if err!=nil||p==nil{t.Fatal("actual checked complete source",err)}
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||q.familyBindings==nil{
                t.Fatal("actual ordinary source/formatter/stock inventory",err)
            }
            b:=q.familyBindings
            pkg:=p.SourcePackage(p.Function(p.Entry).Package)
            if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual source fmt import")}
            imported:=pkg.Type.Imports()[0]
            if imported.Path()!="fmt"||typedIRPlainPanicFmtLeaf(p,q,pkg.Type,imported){t.Fatal("old integer-only fmt package proof unexpectedly admitted mixed families")}
            frames:=map[string]*IRFunction{}
            var owner *IRFunction;var panicOp IRInstr
            var printfSite typedIRPanicFmtSiteKey
            var printfOp IRInstr
            sites:=map[string]int{}
            for _,f:=range p.Functions{
                if f.Decl!=nil&&f.Decl.Name!=nil{frames[f.Decl.Name.Name]=f}
                for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
                    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                    object:=p.Symbols[i.Symbol].Object
                    if object==types.Universe.Lookup("panic"){
                        if owner!=nil||i.Op!=IRCall{t.Fatal("actual unique builtin panic")}
                        owner,panicOp=f,i
                    }
                    fn,ok:=object.(*types.Func)
                    if !ok||fn.Pkg()!=imported{continue}
                    if i.Op!=IRCall{t.Fatal("actual direct format site roster")}
                    name:=fn.Name()
                    if i.Ellipsis{name+="..."}
                    sites[name]++
                    if name=="Printf"{printfSite=typedIRPanicFmtSiteKey{f,block.ID,j};printfOp=i}
                }}
            }
            if owner!=frames["check"]||owner==nil||sites["Sprint"]!=1||sites["Sprint..."]!=1||
                sites["Sprintf"]!=1||sites["Printf"]!=1||len(sites)!=4||printfSite.f!=owner{
                t.Fatal("actual separate source/format/owner site census",sites)
            }
            if proof,ok:=prepareTypedIRPanicDeferContexts(p,b);ok||proof!=nil{t.Fatal("unprepared import-free entry gained mixed format authority")}
            tx:=&typedIRPanicDeferContextTransaction{program:p,bindings:b,planner:q}
            proof:=tx.get(p,b)
            if !tx.attempted||tx.get(p,b)!=proof{t.Fatal("actual transaction memoization")}
            if row.leaf{
                if proof==nil||proof.fmtReceipt==nil||len(proof.fmtReceipt.calls)!=4||
                    !proof.fmtReceipt.ownsImport(p,q,b,pkg.Type,imported)||proof.active[owner]!=row.active||
                    !proof.active[frames["add"]]||!proof.active[frames["collect"]]||!proof.active[frames["render"]]{
                    t.Fatal("different exact mixed format leaf/entered context receipt")
                }
                nilKeys:=0
                for site,saved:=range proof.fmtReceipt.calls{
                    actual:=site.f.Blocks[site.block].Instrs[site.index]
                    if !reflect.DeepEqual(saved,actual)||!proof.fmtReceipt.allows(p,q,b,site.f,site.block,site.index,actual){
                        t.Fatal("unchanged raw format site lost exact receipt")
                    }
                    if actual.CompositeKeys==nil{
                        nilKeys++
                        changed:=actual;changed.CompositeKeys=make([][]int,0)
                        site.f.Blocks[site.block].Instrs[site.index]=changed
                        admitted:=proof.fmtReceipt.allows(p,q,b,site.f,site.block,site.index,changed)
                        site.f.Blocks[site.block].Instrs[site.index]=actual
                        if admitted||!proof.fmtReceipt.allows(p,q,b,site.f,site.block,site.index,actual){
                            t.Fatal("nil/empty physical composite metadata identity changed")
                        }
                    }
                }
                if nilKeys==0{t.Fatal("no actual nil metadata site")}
                if !proof.fmtReceipt.allows(p,q,b,owner,printfSite.block,printfSite.index,printfOp){t.Fatal("actual physical Printf receipt missing")}
                wrong:=printfOp;wrong.Span=panicOp.Span
                if proof.fmtReceipt.allows(p,q,b,owner,printfSite.block,printfSite.index,wrong)||
                    proof.fmtReceipt.allows(p,q,b,owner,printfSite.block,printfSite.index+1,printfOp){
                    t.Fatal("wrong source span or physical position reused format receipt")
                }
                // A prepared site is necessary but cannot by itself
                // authorize a different unprepared transaction.
                copyQ:=*q
                if proof.fmtReceipt.ownsImport(p,&copyQ,b,pkg.Type,imported){t.Fatal("foreign planner borrowed fmt receipt")}
                key:=typedIRFmtSite{fn:owner,format:printfOp.Inputs[0],pack:printfOp.Inputs[1],symbol:printfOp.Symbol}
                pieces,ok:=q.fmtPieces[key];if !ok{t.Fatal("actual prepared quoted string site")}
                delete(q.fmtPieces,key)
                missing:=&typedIRPanicDeferContextTransaction{program:p,bindings:b,planner:q}
                if missing.get(p,b)!=nil{q.fmtPieces[key]=pieces;t.Fatal("missing exact prepared quoted string site admitted")}
                q.fmtPieces[key]=pieces
                if restored,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,b,q);!ok||restored==nil{t.Fatal("restored complete source receipt")}
            }else if proof!=nil{t.Fatal("unproved formatted verb gained entered-context authority")}
            const deferReason="builtin panic with an actual deferred registration requires the unwind owner"
            const opaqueReason="builtin panic with opaque imported package fmt requires the unwind owner"
            err=typedIRPlainStringPanicScopeWithTransaction(p,q,tx,owner)
            if row.admit{
                if err!=nil{t.Fatal("completed deferred helpers and actual distinct format sites refused",err)}
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual source-only ordinary emission",err)}
                raw:=string(p.Compiler.files["src/go/main.rs"])
                if strings.Count(raw,"std::process::exit(2)")!=1||
                    strings.Count(raw,"crate::go_interface_std::print_bytes(")!=2||
                    !strings.Contains(raw,"crate::go_fmt_scalar::render(")||
                    !strings.Contains(raw,"crate::go_fmt_scalar::print_discard(")||
                    !strings.Contains(raw,"crate::typed_ir_goexit::with_defers"){
                    t.Fatal("actual mixed format and separate deferred/fatal source bodies")
                }
                return
            }
            want:=opaqueReason;if row.leaf{want=deferReason}
            if err==nil||err.Error()!=want{t.Fatal("different actual entered context refusal",err)}
            err=emitTypedIR(p,q)
            got,ok:=err.(*irRustError)
            if !ok||got.message!=want||got.span!=panicOp.Span||len(p.Compiler.files)!=0{
                t.Fatalf("different actual ordinary source refusal: %v",err)
            }
        })
    }
}
