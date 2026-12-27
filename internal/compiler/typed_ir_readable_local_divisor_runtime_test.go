package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// First distinct ordinary nonzero local divisor command. The original
// checked local store dominates each read, including branch/loop,
// without running an arbitrary zero divisor or exceptional path.
func TestTypedIRReadableLocalNonzeroDivisorsCurrentCLIParity(t *testing.T){
 const module="example.test/readonly_local_divisor"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
func Quotient(n int)int{var d int=3;return n/d}
func Remainder(n int)int{var d int=-3;return n%d}
func Min(n int64)int64{var d int64=-1;return n/d}
func MinRem(n int64)int64{var d int64=-1;return n%d}
func Unsigned(n uint16)uint16{var d uint16=7;return n%d}
func Loop(n int)int{var d int=3;sum:=0;for i:=0;i<n;i++{sum+=i/d};return sum}
func Writable(n int)int{var d int=3;d=2;return n/d}
func Parameter(n,d int)int{return n/d}
func Branch(n int,flag bool)int{var d int=2;if flag{return n/d};return n%d}
func main(){println(Quotient(-8),Quotient(8),Remainder(-8),Remainder(8),Min(-9223372036854775808),MinRem(-9223372036854775808),Unsigned(65535),Loop(8),Writable(9),Parameter(9,2),Branch(-7,true),Branch(-7,false))}
`,
  },aliases:map[string]string{module:"readonly_local_divisor"},packages:map[string]string{"main.go":module},
  expectedStderr:"-2 2 -2 2 -9223372036854775808 0 1 7 4 4 -3 -1\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   fn:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual original local divisor function",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name,operator string;structured bool}{
    {"Quotient","wrapping_div(",true},{"Remainder","wrapping_rem(",true},{"Min","wrapping_div(",true},{"MinRem","wrapping_rem(",true},
    {"Unsigned","wrapping_rem(",true},{"Loop","wrapping_div(",true},{"Writable","wrapping_div(",false},
    {"Parameter","wrapping_div(",false},{"Branch","wrapping_div(",true},
   }{
    a,old:=fn(oldRaw,row.name);b,now:=fn(newRaw,row.name)
    if a!=b||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     strings.Count(now,row.operator)!=1||readableLocalRawControl(now){t.Fatal("different actual local divisor presentation",row.name,now)}
    if row.name=="Loop"&&!strings.Contains(now,"loop {"){t.Fatal("missing actual dominated loop")}
    if row.name=="Branch"&&(!strings.Contains(now,"if t_")||strings.Count(now,"wrapping_rem(")!=1){t.Fatal("missing actual dominated branch")}
   }
  },
 })
}
