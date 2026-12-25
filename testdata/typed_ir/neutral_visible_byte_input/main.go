package main

// The retained descriptor keeps its sampled length/offset and shares the
// original Go backing. Reassigning the caller's descriptor must not alter
// this retained window; a backing write remains observable.
type Bookmark struct { visible []byte }
func capture(v []byte) Bookmark { return Bookmark{visible:v} }
func sample(tag string,v []byte){
	total:=0
	for _,b:=range v { total+=int(b) }
	println(tag,v==nil,len(v),total)
}
func (b Bookmark) observe(tag string){sample(tag,b.visible)}

func main(){
	var nilBytes []byte
	empty:=make([]byte,0,4)
	sample("nil",nilBytes)
	sample("empty",empty)
	base:=[]byte{9,10,11,12,13}
	window:=base[1:3:4]
	b:=capture(window)
	frozen:=append([]byte{},window...)
	b.observe("captured")
	base[1]=77
	window=window[1:2]
	sample("rebound",window)
	b.observe("live-alias")
	base[2]=99
	b.observe("later-alias")
	sample("frozen",frozen)
	capture(nilBytes).observe("captured-nil")
	capture(empty).observe("captured-empty")
}
