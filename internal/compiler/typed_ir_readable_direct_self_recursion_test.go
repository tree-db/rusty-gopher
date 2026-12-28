package compiler

import (
 "regexp"
 "strings"
 "testing"
)

// A fresh neutral ordinary command proves the identical self-return
// transformation survives the actual readable local template. The
// original source parameter that collides with a generated step-loop
// identifier must be renamed by the existing checked naming planner.
func TestTypedIRReadableDirectSelfRecursionContinuationActual(t *testing.T){
 const module="example.test/readable_recursive_steps"
 const source=`package main
type Chain *Chain
var trace int
func mark(v int) int {trace=trace*10+v;return v}
func sampled(n,a,b int) int {
 if n==0{return a+b}
 return sampled(n-1,mark(3),mark(4))
}
func tail(n,acc int) int{
 if n==0{return acc}
 return tail(n-1,acc+2)
}
func plus(n int)int{
 if n==0{return 0}
 return plus(n-1)+5
}
func collide(n,go_recursive_args int)int{
 if n==0{return go_recursive_args}
 return collide(n-1,go_recursive_args+1)
}
func link(p *Chain)*Chain{x:=new(Chain);*x=p;return x}
func prev(p *Chain)*Chain{return *p}
func walk(p *Chain,n int)*Chain{
 if n==0{return p}
 return walk(prev(p),n-1)
}
func depth(p *Chain)int{
 if p==nil{return 0}
 return depth(prev(p))+1
}
func main(){
 println(sampled(2,0,0),trace)
 println(tail(140000,0),plus(140000),collide(2,9))
 var p *Chain
 for i:=0;i<140000;i++{p=link(p)}
 println(depth(p),walk(p,140000)==nil)
}
`
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":source},
  aliases:map[string]string{module:"readable_recursive_steps"},packages:map[string]string{"main.go":module},
  expectedStderr:"7 3434\n280000 700000 11\n140000 true\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    leaf:=string(readFile(dir,"src/go/main.rs"))
    for _,row:=range []struct{name string;post bool}{{"sampled",false},{"tail",false},{"plus",true},{"collide",false},{"walk",false},{"depth",true}}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(row.name)+"\\(")
     marks:=pattern.FindAllStringIndex(leaf,-1)
     if len(marks)!=1{t.Fatalf("%s different exact recursive source function %s",dir,row.name)}
     body:=leaf[marks[0][0]:]
     if next:=strings.Index(body[len(pattern.FindString(body)):],"\npub fn ");next>=0{body=body[:len(pattern.FindString(body))+next]}
     if strings.Count(body,"enum GoRecursiveStep")!=1||strings.Count(body,"fn go_recursive_step(")!=1||
       !strings.Contains(body,"GoRecursiveStep::Next(")||!strings.Contains(body,"GoRecursiveStep::Done(")||
       strings.Contains(body,"stack_size(")||strings.Contains(body,"unsafe {")||
       row.post!=strings.Contains(body,"go_recursive_pending.pop()"){
      t.Fatalf("%s missing actual exact continuation representation %s",dir,row.name)
     }
     if dir==readable{
      if row.name=="tail"||row.name=="plus"||row.name=="collide"{
       if strings.Count(body,"mut n: i64")!=2{t.Fatalf("readable wrapper/step lost the same original checked parameter name %s",row.name)}
      }
      if row.name=="collide"&&strings.Count(body,"mut go_recursive_args_2: i64")!=2{t.Fatal("readable generated step identifier captured original Go parameter")}
     }
    }
   }
  },
 })
}
