package main
type Stop int
func(s Stop) Error()string{return "stop"}
type Runner struct{rows []int}
func(r *Runner) Each(fn func(int)error,reverse bool)error{
 if reverse{
  for i:=len(r.rows)-1;i>=0;i--{
   if err:=fn(r.rows[i]);err!=nil{return err}
  }
  return nil
 }
 for _,v:=range r.rows{
  if err:=fn(v);err!=nil{return err}
 }
 return nil
}
func main(){
 batches:=[][]int{{2,8},{2,5,8}}
 total:=0
 for pass,values:=range batches{
  r:=&Runner{rows:values}
  leaf:=[]int{pass}
  initial:=leaf
  err:=r.Each(func(v int)error{
   total+=v
   leaf[0]+=v
   leaf=[]int{leaf[0]+1}
   if v==5{return Stop(v)}
   return nil
  },pass!=0)
  println(initial[0],leaf[0],total,err!=nil)
 }
 println(total)
}
