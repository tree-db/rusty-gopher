package compiler

import(
 "regexp"
 "strings"
 "testing"
)

// Distinct first normal command for exact fresh local scalar-record
// pointer fields, original new zero state and both branch paths.
// Adjacent alias/rebind retain ordinary dispatcher; no new authority.
func TestTypedIRReadableFreshScalarRecordPointerCurrentCLIParity(t *testing.T){
 const module="example.test/fresh_scalar_record_pointer"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{
   "go.mod":"module "+module+"\n\ngo 1.26.0\n",
   "main.go":`package main
type record struct{left int;right int;flag bool}
func Record(n int,flag bool)int{var x *record;x=new(record);x.left=n+1;x.right=x.left+2;x.flag=flag;if x.flag{x.left=x.left+x.right};return x.left}
func Zero(n int)int{var x *record;x=new(record);x.right=x.left+n;if x.flag{return 99};return x.right}
func Alias(n int)int{var x *record;x=new(record);y:=x;y.left=n;return x.left}
func Rebind(n int)int{var x *record;x=new(record);x.left=n;x=new(record);return x.left}
func main(){println(Record(3,true),Record(-2,false),Record(0,true),Record(-10,true),Zero(7),Zero(-3),Alias(5),Rebind(8))}
`,
  },aliases:map[string]string{module:"fresh_scalar_record_pointer"},packages:map[string]string{"main.go":module},
  expectedStderr:"10 -1 4 -16 7 -3 5 0\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   function:=func(raw []byte,name string)(string,string){
    marker:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_g_"+regexp.QuoteMeta(name)+")\\(")
    matches:=marker.FindAllSubmatchIndex(raw,-1)
    if len(matches)!=1{t.Fatal("different actual fresh pointer declaration",name)}
    m:=matches[0];body:=string(raw[m[0]:])
    if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
    return string(raw[m[2]:m[3]]),body
   }
   const path="src/go/main.rs"
   oldRaw,newRaw:=readFile(plain,path),readFile(readable,path)
   for _,row:=range []struct{name string;structured bool}{{"Record",true},{"Zero",true},{"Alias",false},{"Rebind",false}}{
    oldABI,old:=function(oldRaw,row.name)
    newABI,now:=function(newRaw,row.name)
    if oldABI!=newABI||!strings.Contains(old,"match pc {")||strings.Contains(now,"match pc {")==row.structured||
     readableLocalRawControl(now){t.Fatal("different actual fresh pointer presentation",row.name,now)}
    if row.structured&&strings.Count(now,"if t_")!=1{t.Fatal("different actual pointer conditional marker",row.name,now)}
   }
  },
 })
}
