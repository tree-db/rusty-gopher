package compiler

import (
 "bytes"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Original source custody is unchanged; the prior read-only observer
// established the exact call and fresh local make geometry. The neutral
// valid alias witness below exercises source emission only.
const typedIREncodeRuneMatch = "// Package match provides a simple pattern matcher with unicode support.\npackage match\n\nimport (\n\t\"unicode/utf8\"\n)\n\n// Match returns true if str matches pattern. This is a very\n// simple wildcard match where '*' matches on any number characters\n// and '?' matches on any one character.\n//\n// pattern:\n// \t{ term }\n// term:\n// \t'*'         matches any sequence of non-Separator characters\n// \t'?'         matches any single non-Separator character\n// \tc           matches character c (c != '*', '?', '\\\\')\n// \t'\\\\' c      matches character c\n//\nfunc Match(str, pattern string) bool {\n\tif pattern == \"*\" {\n\t\treturn true\n\t}\n\treturn match(str, pattern, 0, nil, -1) == rMatch\n}\n\n// MatchLimit is the same as Match but will limit the complexity of the match\n// operation. This is to avoid long running matches, specifically to avoid ReDos\n// attacks from arbritary inputs.\n//\n// How it works:\n// The underlying match routine is recursive and may call itself when it\n// encounters a sandwiched wildcard pattern, such as: `user:*:name`.\n// Everytime it calls itself a counter is incremented.\n// The operation is stopped when counter > maxcomp*len(str).\nfunc MatchLimit(str, pattern string, maxcomp int) (matched, stopped bool) {\n\tif pattern == \"*\" {\n\t\treturn true, false\n\t}\n\tcounter := 0\n\tr := match(str, pattern, len(str), &counter, maxcomp)\n\tif r == rStop {\n\t\treturn false, true\n\t}\n\treturn r == rMatch, false\n}\n\ntype result int\n\nconst (\n\trNoMatch result = iota\n\trMatch\n\trStop\n)\n\nfunc match(str, pat string, slen int, counter *int, maxcomp int) result {\n\t// check complexity limit\n\tif maxcomp > -1 {\n\t\tif *counter > slen*maxcomp {\n\t\t\treturn rStop\n\t\t}\n\t\t*counter++\n\t}\n\n\tfor len(pat) > 0 {\n\t\tvar wild bool\n\t\tpc, ps := rune(pat[0]), 1\n\t\tif pc > 0x7f {\n\t\t\tpc, ps = utf8.DecodeRuneInString(pat)\n\t\t}\n\t\tvar sc rune\n\t\tvar ss int\n\t\tif len(str) > 0 {\n\t\t\tsc, ss = rune(str[0]), 1\n\t\t\tif sc > 0x7f {\n\t\t\t\tsc, ss = utf8.DecodeRuneInString(str)\n\t\t\t}\n\t\t}\n\t\tswitch pc {\n\t\tcase '?':\n\t\t\tif ss == 0 {\n\t\t\t\treturn rNoMatch\n\t\t\t}\n\t\tcase '*':\n\t\t\t// Ignore repeating stars.\n\t\t\tfor len(pat) > 1 && pat[1] == '*' {\n\t\t\t\tpat = pat[1:]\n\t\t\t}\n\n\t\t\t// If this star is the last character then it must be a match.\n\t\t\tif len(pat) == 1 {\n\t\t\t\treturn rMatch\n\t\t\t}\n\n\t\t\t// Match and trim any non-wildcard suffix characters.\n\t\t\tvar ok bool\n\t\t\tstr, pat, ok = matchTrimSuffix(str, pat)\n\t\t\tif !ok {\n\t\t\t\treturn rNoMatch\n\t\t\t}\n\n\t\t\t// Check for single star again.\n\t\t\tif len(pat) == 1 {\n\t\t\t\treturn rMatch\n\t\t\t}\n\n\t\t\t// Perform recursive wildcard search.\n\t\t\tr := match(str, pat[1:], slen, counter, maxcomp)\n\t\t\tif r != rNoMatch {\n\t\t\t\treturn r\n\t\t\t}\n\t\t\tif len(str) == 0 {\n\t\t\t\treturn rNoMatch\n\t\t\t}\n\t\t\twild = true\n\t\tdefault:\n\t\t\tif ss == 0 {\n\t\t\t\treturn rNoMatch\n\t\t\t}\n\t\t\tif pc == '\\\\' {\n\t\t\t\tpat = pat[ps:]\n\t\t\t\tpc, ps = utf8.DecodeRuneInString(pat)\n\t\t\t\tif ps == 0 {\n\t\t\t\t\treturn rNoMatch\n\t\t\t\t}\n\t\t\t}\n\t\t\tif sc != pc {\n\t\t\t\treturn rNoMatch\n\t\t\t}\n\t\t}\n\t\tstr = str[ss:]\n\t\tif !wild {\n\t\t\tpat = pat[ps:]\n\t\t}\n\t}\n\tif len(str) == 0 {\n\t\treturn rMatch\n\t}\n\treturn rNoMatch\n}\n\n// matchTrimSuffix matches and trims any non-wildcard suffix characters.\n// Returns the trimed string and pattern.\n//\n// This is called because the pattern contains extra data after the wildcard\n// star. Here we compare any suffix characters in the pattern to the suffix of\n// the target string. Basically a reverse match that stops when a wildcard\n// character is reached. This is a little trickier than a forward match because\n// we need to evaluate an escaped character in reverse.\n//\n// Any matched characters will be trimmed from both the target\n// string and the pattern.\nfunc matchTrimSuffix(str, pat string) (string, string, bool) {\n\t// It's expected that the pattern has at least two bytes and the first byte\n\t// is a wildcard star '*'\n\tmatch := true\n\tfor len(str) > 0 && len(pat) > 1 {\n\t\tpc, ps := utf8.DecodeLastRuneInString(pat)\n\t\tvar esc bool\n\t\tfor i := 0; ; i++ {\n\t\t\tif pat[len(pat)-ps-i-1] != '\\\\' {\n\t\t\t\tif i&1 == 1 {\n\t\t\t\t\tesc = true\n\t\t\t\t\tps++\n\t\t\t\t}\n\t\t\t\tbreak\n\t\t\t}\n\t\t}\n\t\tif pc == '*' && !esc {\n\t\t\tmatch = true\n\t\t\tbreak\n\t\t}\n\t\tsc, ss := utf8.DecodeLastRuneInString(str)\n\t\tif !((pc == '?' && !esc) || pc == sc) {\n\t\t\tmatch = false\n\t\t\tbreak\n\t\t}\n\t\tstr = str[:len(str)-ss]\n\t\tpat = pat[:len(pat)-ps]\n\t}\n\treturn str, pat, match\n}\n\nvar maxRuneBytes = [...]byte{244, 143, 191, 191}\n\n// Allowable parses the pattern and determines the minimum and maximum allowable\n// values that the pattern can represent.\n// When the max cannot be determined, 'true' will be returned\n// for infinite.\nfunc Allowable(pattern string) (min, max string) {\n\tif pattern == \"\" || pattern[0] == '*' {\n\t\treturn \"\", \"\"\n\t}\n\n\tminb := make([]byte, 0, len(pattern))\n\tmaxb := make([]byte, 0, len(pattern))\n\tvar wild bool\n\tfor i := 0; i < len(pattern); i++ {\n\t\tif pattern[i] == '*' {\n\t\t\twild = true\n\t\t\tbreak\n\t\t}\n\t\tif pattern[i] == '?' {\n\t\t\tminb = append(minb, 0)\n\t\t\tmaxb = append(maxb, maxRuneBytes[:]...)\n\t\t} else {\n\t\t\tminb = append(minb, pattern[i])\n\t\t\tmaxb = append(maxb, pattern[i])\n\t\t}\n\t}\n\tif wild {\n\t\tr, n := utf8.DecodeLastRune(maxb)\n\t\tif r != utf8.RuneError {\n\t\t\tif r < utf8.MaxRune {\n\t\t\t\tr++\n\t\t\t\tif r > 0x7f {\n\t\t\t\t\tb := make([]byte, 4)\n\t\t\t\t\tnn := utf8.EncodeRune(b, r)\n\t\t\t\t\tmaxb = append(maxb[:len(maxb)-n], b[:nn]...)\n\t\t\t\t} else {\n\t\t\t\t\tmaxb = append(maxb[:len(maxb)-n], byte(r))\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n\treturn string(minb), string(maxb)\n}\n\n// IsPattern returns true if the string is a pattern.\nfunc IsPattern(str string) bool {\n\tfor i := 0; i < len(str); i++ {\n\t\tif str[i] == '*' || str[i] == '?' {\n\t\t\treturn true\n\t\t}\n\t}\n\treturn false\n}\n"
const typedIREncodeRuneMatchDriver = "package main\n\nimport \"github.com/tidwall/match\"\n\nfunc main() {\n cases := []struct{str, pat string; want bool}{\n  {\"\", \"\", true}, {\"\", \"*\", true}, {\"\", \"?\", false},\n  {\"abc\", \"abc\", true}, {\"abc\", \"abd\", false}, {\"a\", \"a*\", true},\n  {\"abc\", \"a?c\", true}, {\"ac\", \"a?c\", false}, {\"abcd\", \"a?c\", false},\n  {\"hello\", \"*lo\", true}, {\"hello\", \"*ll\", false}, {\"hello\", \"he**o\", true},\n  {\"a*b\", `a\\*b`, true}, {\"a?b\", `a\\?b`, true}, {\"a\\\\b\", `a\\\\b`, true},\n  {\"世界\", \"?界\", true}, {\"世界\", \"?\", false}, {\"🙂\", \"?\", true},\n  {\"a世界\", \"a*界\", true}, {\"a世界\", \"a*海\", false},\n  {\"foo:bar:baz\", \"foo:*:baz\", true}, {\"foo:bar:bat\", \"foo:*:baz\", false},\n  {\"a界b\", \"a?b\", true}, {\"a界b\", \"a*b\", true},\n }\n for i,c := range cases {\n  got := match.Match(c.str,c.pat)\n  limited, stopped := match.MatchLimit(c.str,c.pat,100)\n  println(\"match\",i,got,limited,stopped,got==c.want && limited==c.want && !stopped)\n }\n ranges := []struct{pat,lo,hi string; pattern bool}{\n  {\"\", \"\", \"\", false}, {\"*\", \"\", \"\", true}, {\"abc\", \"abc\", \"abc\", false},\n  {\"a*\", \"a\", \"b\", true}, {\"ab?\", \"ab\\x00\", \"ab\\U0010ffff\", true},\n  {\"世界*\", \"世界\", \"世畍\", true}, {\"?x\", \"\\x00x\", \"\\U0010ffffx\", true},\n }\n for i,c := range ranges {\n  lo,hi := match.Allowable(c.pat)\n  pat := match.IsPattern(c.pat)\n  println(\"range\",i,len(lo),len(hi),pat,lo==c.lo && hi==c.hi && pat==c.pattern)\n }\n}\n"
const typedIREncodeRuneMatchModule = "module github.com/tidwall/match\n\ngo 1.15\n"
const typedIREncodeRuneNeutral = `package main
import "unicode/utf8"
func encode(r rune) {
 b:=make([]byte,4)
 alias:=b
 n:=utf8.EncodeRune(b,r)
 println(n,alias[0],alias[1],alias[2],alias[3])
}
func main(){encode('A');encode('é');encode('猫');encode('🙂')}
`

func TestTypedIRStockUTF8EncodeRuneActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 dir:=t.TempDir()
 for n,s:=range map[string]string{"go.mod":"module example.invalid/encode-rune-geometry\n\ngo 1.26.3\n","main.go":typedIREncodeRuneNeutral}{if err:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);err!=nil{t.Fatal(err)}}
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  out:=filepath.Join(t.TempDir(),"generated");readable:=layout=="readable"
  if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("ordinary checked fresh EncodeRune source emission",status)}
  main,err:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if err!=nil||bytes.Count(main,[]byte("crate::go_native_utf8_string::encode_rune("))!=1{t.Fatal("different exact EncodeRune source call roster",err)}
  asset,err:=os.ReadFile(filepath.Join(out,"src","go_native_utf8_string.rs"));if err!=nil||!bytes.Equal(asset,[]byte(typedIRUTF8Runtime+typedIRUTF8EncodeRuneRuntime)){t.Fatal("different conditional selected EncodeRune asset",err)}
  t.Logf("ACTUAL_UTF8_ENCODE_RUNE_SOURCE layout=%s call=1 shared_asset=1",layout)
 })}
}

func TestTypedIRStockUTF8EncodeRuneOriginalAndCopiedControls(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,world:=range []struct{name string;files map[string]string;entry string}{
  {"original",map[string]string{"go.mod":typedIREncodeRuneMatchModule,"match.go":typedIREncodeRuneMatch,"cmd/probe/main.go":typedIREncodeRuneMatchDriver},"./cmd/probe"},
  {"neutral",map[string]string{"go.mod":"module example.invalid/encode-rune-geometry\n\ngo 1.26.3\n","main.go":typedIREncodeRuneNeutral},"."},
  {"copy-rune",map[string]string{"go.mod":"module example.invalid/encode-rune-geometry\n\ngo 1.26.3\n","main.go":strings.Replace(strings.Replace(typedIREncodeRuneNeutral," n:=utf8.EncodeRune(b,r)"," other:=r\n n:=utf8.EncodeRune(b,r)",1),"alias[3])","alias[3],other)",1)},"."},
 }{t.Run(world.name,func(t *testing.T){
  dir:=t.TempDir();for name,source:=range world.files{p:=filepath.Join(dir,name);if err:=os.MkdirAll(filepath.Dir(p),0700);err!=nil{t.Fatal(err)};if err:=os.WriteFile(p,[]byte(source),0600);err!=nil{t.Fatal(err)}}
  p,e:=loadTypedIR(dir,world.entry,"omit");if e!=nil{t.Fatal(e)}
  b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil{t.Fatal("actual checked graph",e)}
  if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)};if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
  // Directly check the exact actual physical frame and graph receipt, not
  // product source emission of a whole dependency with other operations.
  seen:=0
  for _,f:=range p.Functions{for bi:=1;bi<len(f.Blocks);bi++{bb:=&f.Blocks[bi];for ri:=range bb.Instrs{
   i:=bb.Instrs[ri];if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue};obj,_:=p.Symbols[i.Symbol].Object.(*types.Func);if obj==nil||obj.Pkg()==nil||obj.Pkg().Path()!="unicode/utf8"||obj.Name()!="EncodeRune"{continue}
   u:=&typedIRUTF8Provider{transaction:&preparedTypedIRStock{program:p,bindings:b},owner:obj.Pkg()}
   if op,err:=u.operation(f,i);err!=nil||op!="encode_rune"{t.Fatal("actual exact fresh declaration/physical EncodeRune proof",err)}
   seen++
   copied:=i;copied.Inputs=append([]IRValueID(nil),i.Inputs...);copied.Inputs[0]=i.Inputs[1];if _,err:=u.operation(f,copied);err==nil{t.Fatal("different copied buffer input")}
   copied=i;copied.Receiver=IRReceiverPointer;if _,err:=u.operation(f,copied);err==nil{t.Fatal("different copied receiver")}
   copied=i;copied.Results=nil;if _,err:=u.operation(f,copied);err==nil{t.Fatal("different copied result arity")}
   copied=i;copied.Instance=0;if _,err:=u.operation(f,copied);err==nil{t.Fatal("different copied external instance")}
   // The physical length is changed to another valid visible size,
   // while checked source and proof are unchanged. No invalid execution.
   constRow:=-1
   for row:=0;row<ri;row++{op:=bb.Instrs[row];if op.Op==IRMake&&len(op.Inputs)==1{_,pos,ok:=typedIRStockSearchProducer(f,op.Inputs[0]);if ok&&pos.block==bb.ID{constRow=pos.index}}}
   if constRow<0{t.Fatal("missing actual fresh length producer")}
   old:=bb.Instrs[constRow].Constant;bb.Instrs[constRow].Constant=constant.MakeInt64(5)
   if _,err:=u.operation(f,i);err==nil{t.Fatal("copied different physical allocation length")}
   bb.Instrs[constRow].Constant=old
   if world.name=="copy-rune"{
    rune,_,ok:=typedIRStockSearchProducer(f,i.Inputs[1]);if !ok||len(rune.Places)!=1{t.Fatal("missing actual sampled rune")}
    pid:=rune.Places[0];original:=f.Places[pid].Symbol;other:=IRSymbolID(0)
    for _,slot:=range f.Locals{v,ok:=p.Symbols[slot].Object.(*types.Var);if ok&&v.Name()=="other"&&types.Identical(v.Type(),types.Typ[types.Int32]){other=slot}}
    if other==0||other==original{t.Fatal("missing distinct actual same-type rune slot")}
    f.Places[pid].Symbol=other
    if _,err:=u.operation(f,i);err==nil{t.Fatal("copied same-type rune retarget accepted")}
    f.Places[pid].Symbol=original
   }
  }}}
  if seen!=1{t.Fatal("different actual original/neutral direct call census",seen)}
  copies:=5;if world.name=="copy-rune"{copies=6};t.Logf("ACTUAL_UTF8_ENCODE_RUNE_PROOF case=%s actual=1 copiedRefusals=%d no_runtime",world.name,copies)
 })}
}

func TestTypedIRStockUTF8EncodeRuneRefusesUnprovedBuffer(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,c:=range []struct{name,body string}{
  {"formal",`func f(b []byte,r rune){n:=utf8.EncodeRune(b,r);println(n)};func main(){f(make([]byte,4),'A')}`},
  {"dynamic-length",`func f(n int,r rune){b:=make([]byte,n);w:=utf8.EncodeRune(b,r);println(w)};func main(){f(4,'A')}`},
  {"descriptor-rebind",`func f(r rune){b:=make([]byte,4); b=make([]byte,5);n:=utf8.EncodeRune(b,r);println(n)};func main(){f('A')}`},
  {"view",`func f(r rune){back:=make([]byte,5);b:=back[1:];n:=utf8.EncodeRune(b,r);println(n)};func main(){f('A')}`},
  {"retained",`func f(r rune){b:=make([]byte,4); encode:=utf8.EncodeRune;n:=encode(b,r);println(n)};func main(){f('A')}`},
 }{t.Run(c.name,func(t *testing.T){
  for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
   dir:=t.TempDir();for n,s:=range map[string]string{"go.mod":"module example.invalid/encode-rune-refusal\n\ngo 1.26.3\n","main.go":"package main\nimport \"unicode/utf8\"\n"+c.body+"\n"}{if e:=os.WriteFile(filepath.Join(dir,n),[]byte(s),0600);e!=nil{t.Fatal(e)}}
   out:=filepath.Join(t.TempDir(),"generated");readable:=layout=="readable"
   var refusal *Reject
   func(){
    defer func(){if x:=recover();x!=nil{v,ok:=x.(Reject);if !ok{panic(x)};refusal=&v}}()
    status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable)
    t.Fatalf("ordinary valid but unproved EncodeRune returned without structured Reject: %s %s status %d",c.name,layout,status)
   }()
   if refusal==nil||refusal.Code!="typed-ir-unsupported"||!strings.Contains(refusal.Detail,"unicode/utf8")||!strings.Contains(refusal.Detail,"EncodeRune"){t.Fatal("different actual ordinary EncodeRune refusal",refusal)}
   t.Logf("actual checked EncodeRune refusal: %s",refusal.Detail)
   if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unproved EncodeRune has emitted footprint",err)}
   t.Logf("ACTUAL_UTF8_ENCODE_RUNE_REFUSAL case=%s layout=%s no_runtime",c.name,layout)
  })}
 })}
}
