package compiler
import (
 "bytes"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Actual ordinary valid source and checked pointer-field samples in both
// standard layouts. Copied physical controls are restored before emission.
func TestTypedIRStockSampledPointerFieldHasPrefixSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 fixture:=`package main
import "strings"
type node struct{prefix string}
func plain(s,prefix string) bool{return strings.HasPrefix(s,prefix)}
func value(s string,n node) bool{return strings.HasPrefix(s,n.prefix)}
func pointer(s string,n,m *node) bool{return strings.HasPrefix(s,n.prefix)}
func reverse(s string,n *node) bool{return strings.HasPrefix(n.prefix,s)}
func(n *node) receiver(s string) bool{return strings.HasPrefix(s,n.prefix)}
func main(){n:=node{prefix:"pre"};m:=node{prefix:"different"};println(plain("prefix","pre"),value("prefix",n),pointer("prefix",&n,&m),reverse("pre",&n),n.receiver("prefix"))}
`
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   dir:=t.TempDir()
   for name,body:=range map[string]string{"go.mod":"module example.org/affixsource\n\ngo 1.26.3\n","main.go":fixture}{
    if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
   }
   p,err:=loadTypedIR(dir,".","omit")
   if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary pointer-field source",err)}
   owner:=stock.stringIndex
   if owner.hasPrefix==nil||owner.source==nil||!owner.source.hasPrefix||owner.indexActive||owner.split!=nil||owner.hasSuffix!=nil{t.Fatal("different actual operation source owner")}
   b:=owner.bindings
   total,fields,pointers,copies:=0,0,0,0
   sameTypeControl:=false
   for _,f:=range p.Functions{
    if f==nil||len(f.Blocks)<2{continue}
    for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
     if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=owner.hasPrefix{continue}
     total++
     site,e:=typedIRCheckedDirectDependencyFunctionCall(b,f,block.ID,index,owner.hasPrefix)
     if e!=nil||site==nil||owner.checkSplitAffixArguments(site)!=nil{t.Fatal("missing actual accepted source argument proof",e)}
     source:=site.source
     for j,arg:=range site.expression.Args{
      sel,ok:=ast.Unparen(arg).(*ast.SelectorExpr)
      if !ok{continue}
      fields++
      selection:=source.Info.Selections[sel]
      if selection==nil||selection.Kind()!=types.FieldVal{t.Fatal("different checked field")}
      if !selection.Indirect(){continue}
      pointers++
      frame:=typedIRStockScalarProducerFrame(p,f,nil)
      at:=typedIRFormatFloatPoint{block:block.ID,row:index}
      v:=i.Inputs[j]
      op,point,ok:=frame.producer(f,v,at)
      if !ok||len(op.Places)!=1{t.Fatal("missing real field load")}
      fieldID:=op.Places[0];field:=f.Places[fieldID];derefID:=field.Parent;deref:=f.Places[derefID]
      load,first,ok:=frame.producer(f,deref.Base,point)
      if !ok||len(load.Places)!=1||first.block!=point.block||first.row>=point.row{t.Fatal("different real pointer sample")}
      rootID:=load.Places[0];root:=f.Places[rootID]
      // A different scalar input cannot stand in for the lexical pointer.
      f.Places[derefID].Base=i.Inputs[1-j]
      e=owner.checkSplitAffixArguments(site)
      f.Places[derefID]=deref
      if e==nil||owner.checkSplitAffixArguments(site)!=nil{t.Fatal("different copied/restored dereference proof")}
      copies++
      // The exact field ordinal is part of the source/physical binding.
      f.Places[fieldID].Field=[]int{1}
      e=owner.checkSplitAffixArguments(site)
      f.Places[fieldID]=field
      if e==nil||owner.checkSplitAffixArguments(site)!=nil{t.Fatal("different copied/restored field identity")}
      copies++
      // A cursor already at the pointer sample must refuse even though
      // the final scalar load is later. No sibling can overlap the range.
      _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,i,at,sel,v,types.Typ[types.String],false)
      if !ok{t.Fatal("missing real basic field sample")}
      budget,last:=256,first.row
      if typedIRStockSampledScalarDynamicArgument(p,b,f,frame,at,sample,sel,v,types.Typ[types.String],0,&budget,&last){t.Fatal("pointer sampling cursor overlap accepted")}
      copies++
      // The pointer() fixture has an independent same-typed pointer
      // formal. A changed physical symbol cannot inherit lexical authority.
      for _,slot:=range f.Params{
       if slot==root.Symbol||slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Type!=root.Type{continue}
       f.Places[rootID].Symbol=slot
       e=owner.checkSplitAffixArguments(site)
       f.Places[rootID]=root
       if e==nil||owner.checkSplitAffixArguments(site)!=nil{t.Fatal("different copied/restored same-typed lexical root")}
       sameTypeControl=true;copies++
      }
     }
    }}
   }
   if total!=5||fields!=4||pointers!=3||copies!=10||!sameTypeControl{t.Fatal("different actual field/copy roster",total,fields,pointers,copies,sameTypeControl)}
   if err=owner.revalidate();err!=nil{t.Fatal("actual restored source proof",err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary final IR",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary source emission",err)}
   count:=0
   for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs"){count+=bytes.Count(raw,[]byte(".starts_with(&("))}}
   if count!=5||len(p.Compiler.files["go2rust-manifest.json"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("different actual emitted HasPrefix count",count)}
   t.Logf("EXACT_POINTER_FIELD_HASPREFIX_SOURCE layout=%s calls=%d fields=%d pointer=%d copied=%d emitted=%d",layout,total,fields,pointers,copies,count)
  })
 }
}
