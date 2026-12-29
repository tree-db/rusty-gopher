package compiler

import "testing"

// Distinct neutral: ordinary nonnil callable values passed by checked
// direct calls, with the existing literal defer observing only the
// actual invocation's string panic. The third target returns normally.
func TestTypedIRRecoverFiniteCallableFormalOwnership(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func observe(task func()){
 spare:=quiet
 if spare!=nil{println("ready")}
 defer func(){
  if recover()==nil{println("normal")}else{println("caught")}
 }()
 task()
}
func alpha(){panic("alpha")}
func beta(){panic("beta")}
func quiet(){println("quiet")}
func main(){observe(alpha);observe(beta);observe(quiet);println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-finite-callable-formal",func(*testing.T)string{return source},"","ready\ncaught\nready\ncaught\nready\nquiet\nnormal\ndone\n")

 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary callable-formal source preparation",e)}
 formal,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||formal==nil||len(formal.owners)!=1||len(formal.calls)!=1||len(formal.incoming)!=3||len(formal.formations)!=3||
    len(formal.loads)!=1||!formal.current(p,q){t.Fatal("different exact live formal transfer roster")}
 recovery:=prepareTypedIRRecover(p,q)
 if recovery==nil||recovery.formals==nil||len(recovery.nilCalls)!=0{t.Fatal("actual formal acquired no checked recovery owner or became nil signal")}
 main:=readableStraightActualFunction(t,p,"main")
 observe:=readableStraightActualFunction(t,p,"observe")
 owner,ok:=formal.owners[observe]
 if !ok||len(formal.targets[observe])!=3{t.Fatal("different actual target edge roster")}
 var first,second typedIRRecoverSite
 for _,block:=range main.Blocks[1:]{for j:=range block.Instrs{
    k:=typedIRRecoverSite{main,block.ID,j};if _,ok:=formal.incoming[k];!ok{continue}
    if first.owner==nil{first=k}else if second.owner==nil{second=k}
 }}
 if first.owner==nil||second.owner==nil||first.block!=second.block||first.index>=second.index{t.Fatal("different actual direct transfer chronology")}
 f1,f2:=main.Blocks[first.block].Instrs[first.index],main.Blocks[second.block].Instrs[second.index]
 d1,k1:=typedIRRecoverFormalUniqueDef(main,f1.Inputs[owner.ordinal])
 d2,k2:=typedIRRecoverFormalUniqueDef(main,f2.Inputs[owner.ordinal])
 if !k1||!k2||d1.block!=d2.block||d1.index>=d2.index{t.Fatal("different actual paired callable formations")}
 check:=func(label string,restore func()){
    t.Helper()
    ordinary:=verifyTypedIR(p)
    copy,admitted:=prepareTypedIRRecoverFormal(p,q)
    stale:=formal.current(p,q)
    restoredRecovery:=prepareTypedIRRecover(p,q)
    restore()
    if ordinary!=nil||admitted||copy!=nil||stale||restoredRecovery!=nil||
       verifyTypedIR(p)!=nil||!formal.current(p,q)||prepareTypedIRRecover(p,q)==nil{
       t.Fatalf("%s: incorrect copied/restored formal custody ordinary=%v copied=%v stale=%v",label,ordinary,admitted,stale)
    }
 }
 firstFormation:=main.Blocks[d1.block].Instrs[d1.index]
 secondFormation:=main.Blocks[d2.block].Instrs[d2.index]
 if firstFormation.Op!=IRFuncRef||secondFormation.Op!=IRFuncRef||firstFormation.Symbol==secondFormation.Symbol{t.Fatal("different actual distinct callable targets")}
 wrong:=typedIRRecoverCopiedInstruction(firstFormation)
 wrong.Symbol,wrong.Instance,wrong.Type=secondFormation.Symbol,secondFormation.Instance,secondFormation.Type
 main.Blocks[d1.block].Instrs[d1.index]=wrong
 check("same-type callable formation target",func(){main.Blocks[d1.block].Instrs[d1.index]=firstFormation})
 wrong=typedIRRecoverCopiedInstruction(f2)
 wrong.Inputs[owner.ordinal]=f1.Inputs[owner.ordinal]
 main.Blocks[second.block].Instrs[second.index]=wrong
 check("same-type earlier direct argument",func(){main.Blocks[second.block].Instrs[second.index]=f2})
 // Move the entire independently sampled direct-call pairs as units.
 // Every target and argument remains exact, but the source statements
 // execute in reversed order. Ordinary SSA permits this copied shape.
 if d1.index+1!=first.index||first.index+1!=d2.index||d2.index+1!=second.index{
    t.Fatal("different actual direct argument sample/call pair chronology")
 }
 rows:=main.Blocks[first.block].Instrs
 rows[d1.index],rows[first.index],rows[d2.index],rows[second.index]=secondFormation,f2,firstFormation,f1
 check("same exact callable transfer pairs reversed",func(){
    rows[d1.index],rows[first.index],rows[d2.index],rows[second.index]=firstFormation,f1,secondFormation,f2
 })
 var spare IRSymbolID
 for _,id:=range observe.Locals{if p.Symbols[id].Name=="spare"{spare=id}}
 if spare==0||p.Symbols[spare].Type!=p.Symbols[owner.slot].Type{t.Fatal("missing actual private same-type adjacent callable slot")}
 var place IRPlaceID
 for site,op:=range formal.loads{if site.owner==observe{place=op.Places[0]}}
 if place==0{t.Fatal("missing actual formal load place")}
 oldPlace:=observe.Places[place];copiedPlace:=oldPlace;copiedPlace.Symbol=spare
 observe.Places[place]=copiedPlace
 check("same-type ordinary local substituted formal load",func(){observe.Places[place]=oldPlace})

 for _,adjacent:=range []string{
 `package main
func run(task func()){defer func(){recover()}();task()}
func main(){run(nil)}`,
 `package main
func run(task func()){defer func(){recover()}();copy:=task;copy()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 `package main
func run(task func()){defer func(){recover()}();defer task()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 `package main
var saved func()
func run(task func()){defer func(){recover()}();saved=task;task()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 }{
    candidate:=readableStraightActualSource(t,adjacent)
    aq,_,err:=typedIRErrorsJoinPrepareOrdinary(candidate)
    if err==nil&&aq!=nil{
       if verifyTypedIR(candidate)!=nil{t.Fatal("adjacent actual ordinary checked fixture invalid")}
       if fp,admitted:=prepareTypedIRRecoverFormal(candidate,aq);admitted||fp!=nil||prepareTypedIRRecover(candidate,aq)!=nil{
          t.Fatal("unproved nil/alias/deferred/escaped formal gained recovery authority",adjacent)
       }
    }
 }
}
