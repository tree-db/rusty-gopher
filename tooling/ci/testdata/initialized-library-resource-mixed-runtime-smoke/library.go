package library

import "errors"
var Missing=errors.New("shared")
var Other=errors.New("shared")
var saved=[]byte{4,9}

type Reader struct { n int; closed bool }
func Open(mode int)(*Reader,error){
    if mode==0{return nil,Missing}
    if mode==1{return &Reader{n:11},Other}
    return &Reader{n:17},nil
}
func(r *Reader) Read()int{return r.n}
func(r *Reader) Divide(d int)int{if d==0{println("receiver division body")};return r.n/d}
func(r *Reader) Close()bool{
    if r.closed{return false}
    r.closed=true
    return true
}
func Direct(n int)([]byte,error){
    for i:=0;i<n;i++{saved[0]++}
    if n<0{return nil,Missing}
    return saved,Missing
}
func classify(flag bool)error{
    if flag{return Other}
    return nil
}
func Via(n int)([]byte,error){
    e:=classify(n!=0)
    if n<0{return []byte{},e}
    saved[1]++
    return saved,e
}
