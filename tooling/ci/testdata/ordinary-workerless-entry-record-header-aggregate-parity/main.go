package main
type Datum struct{tag uint32;offset uint64;size uint32}
type Entry struct{sub uint8;ptrs []Datum}
type Walker struct{rows []Datum}
func(r *Walker) Each(fn func(Datum)error)error{
 for _,v:=range r.rows{if err:=fn(v);err!=nil{return err}}
 return nil
}
func main(){
 batches:=[][]Datum{{{0,100,1},{2,200,3},{3,300,4}},{{0,500,2}},{{4,400,5},{8,800,7}}}
 var tags []uint32
 var entries []Entry
 var initial []Datum
 total:=0
 for i,values:=range batches{
  var local []Datum
  r:=&Walker{rows:values}
  if err:=r.Each(func(d Datum)error{
   if d.tag==0{return nil}
   local=append(local,d);tags=append(tags,d.tag);return nil
  });err!=nil{return}
  if len(local)==0{continue}
  entries=append(entries,Entry{sub:uint8(i),ptrs:local})
  total+=len(local)
  if i==0{initial=local}
 }
 // A copied record retains its slice header while replacing another
 // entry's whole header leaves the retained alias intact.
 first:=entries[0]
 entries[0].ptrs=append(entries[0].ptrs,Datum{9,900,6})
 entries[0].ptrs[0].size=99
 first.ptrs[1].size=77
 println(len(entries),total,len(tags),entries[0].sub,entries[1].sub,len(first.ptrs),len(entries[0].ptrs),
  initial[0].size,initial[1].size,entries[0].ptrs[0].size,entries[0].ptrs[1].size)
 for _,e:=range entries{for _,d:=range e.ptrs{println(e.sub,d.tag,d.offset,d.size)}}
}
