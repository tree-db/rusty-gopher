package main
type Datum struct{tag uint32;offset uint64;size uint32}
type Stop uint32
func(s Stop) Error()string{return "stop"}
type Walker struct{rows []Datum}
func(r *Walker) Each(fn func(Datum)error,reverse bool)error{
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
 batches:=[][]Datum{{{0,100,1},{2,200,3},{3,300,4}},{{4,400,5},{9,900,6},{8,800,7}}}
 var tags []uint32
 var prior []uint32
 var saved [2][]Datum
 for pass,values:=range batches{
  r:=&Walker{rows:values}
  var local []Datum
  err:=r.Each(func(d Datum)error{
   if d.tag==0{return nil}
   local=append(local,d)
   tags=append(tags,d.tag)
   if d.tag==9{return Stop(d.tag)}
   return nil
  },pass!=0)
  saved[pass]=local
  if pass==0{prior=tags}
  last:=local[len(local)-1]
  println(len(local),local[0].tag,local[0].offset,local[0].size,last.tag,last.offset,last.size,len(tags),err!=nil)
 }
 println(saved[0][0].tag,saved[0][1].tag,saved[1][0].tag,saved[1][1].tag,len(prior),prior[0],prior[1],len(tags),tags[0],tags[1],tags[2],tags[3])
}
