package compiler

import (
 "bytes"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// Ordinary valid scalar encodings and empty/offset views only; the selected
// source proof must preserve the existing first-rune raw decoder and exact
// base asset. No target execution or malformed-input case here.
const typedIRUTF8LastRuneOrdinaryProgram = `package main
import "unicode/utf8"
func show(s string,b []byte){
 r,w:=utf8.DecodeLastRuneInString(s);println(r,w)
 r,w=utf8.DecodeLastRune(b);println(r,w)
}
func main(){
 var nilBytes []byte
 show("",nilBytes)
 show("A",[]byte{65})
 show("猫�🙂",[]byte{0xe7,0x8c,0xab,0xef,0xbf,0xbd,0xf0,0x9f,0x99,0x82})
 backing:=[]byte{65,0xe7,0x8c,0xab,0xef,0xbf,0xbd,0xf0,0x9f,0x99,0x82,90}
 show("A猫",backing[1:4])
 show("�",backing[4:7])
 show("🙂",backing[7:11])
 show("Z",backing[11:])
}
`

func TestTypedIRStockUTF8LastRuneActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 dir:=t.TempDir()
 for n,s:=range map[string]string{"go.mod":"module example.invalid/utf8-last-rune\n\ngo 1.26.3\n","main.go":typedIRUTF8LastRuneOrdinaryProgram}{if err:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);err!=nil{t.Fatal(err)}}
 for _,layout:=range []string{"default","readable"}{
  t.Run(layout,func(t *testing.T){
   out:=filepath.Join(t.TempDir(),"generated");readable:=layout=="readable"
   if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary checked UTF8 last-rune source emission",status)}
   main,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil{t.Fatal(err)}
   for _,marker:=range []string{"crate::go_native_utf8_string::decode_last_string(","crate::go_native_utf8_string::decode_last_bytes("}{if bytes.Count(main,[]byte(marker))!=1{t.Fatal("different exact checked last-rune call census",marker)}}
   asset,err:=os.ReadFile(filepath.Join(out,"src","go_native_utf8_string.rs"));if err!=nil{t.Fatal(err)}
   if !bytes.Equal(asset,[]byte(typedIRUTF8Runtime+typedIRUTF8LastRuneRuntime)){t.Fatal("different exact selected last-rune conditional asset")}
   t.Logf("ACTUAL_UTF8_LAST_RUNE_SOURCE layout=%s two_calls=2 suffix_asset=1",layout)
  })
 }
}

func TestTypedIRStockUTF8LastRuneCopiedControls(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRUTF8LastRuneOrdinaryProgram)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil||q==nil||s==nil||s.utf8==nil||!s.utf8.lastRune||s.utf8.validBytes{t.Fatal("missing actual selected UTF8 last-rune transaction",err)}
 u:=s.utf8
 seen:=map[string]int{}
 for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
  if !u.matchesSymbol(i.Symbol){continue}
  obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func);if !ok{t.Fatal("missing actual canonical UTF8 object")}
  if obj.Name()!="DecodeLastRune"&&obj.Name()!="DecodeLastRuneInString"{continue}
  op,e:=u.operation(f,i);if e!=nil||op==""||len(i.Results)!=2{t.Fatal("different actual two-result last-rune call",e)}
  seen[obj.Name()]++
  copied:=i;copied.Receiver=IRReceiverPointer
  if _,e=u.operation(f,copied);e==nil{t.Fatal("copied receiver accepted",obj.Name())}
  copied=i;copied.Results=append([]IRValueID(nil),i.Results[:1]...)
  if _,e=u.operation(f,copied);e==nil{t.Fatal("copied result arity accepted",obj.Name())}
  copied=i;copied.Inputs=append([]IRValueID(nil),i.Results[:1]...)
  if _,e=u.operation(f,copied);e==nil{t.Fatal("copied input type accepted",obj.Name())}
 }}}
 if seen["DecodeLastRune"]!=1||seen["DecodeLastRuneInString"]!=1{t.Fatal("different actual canonical last-rune call roster",seen)}
 t.Log("ACTUAL_UTF8_LAST_RUNE_COPIED_CONTROLS calls=2 refused=6")
}
