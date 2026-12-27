package compiler

import "testing"

// Fresh maintained comparator-effect witness. The trace is base100
// with unique nonzero two-digit record marks and an independent count.
// Every sequence (including a repeated final compare) is reconstructible;
// no expected output is passed to either compiler or executable.
const typedIRSlicesHeterogeneousEffectParityProgram=`package main
import "slices"

type Key int16
type Entry struct{Key int16; Mark int64}
type Entries []Entry
var count int
var trace int64

func reset(){count=0;trace=0}
func note(mark int64){count++;trace=trace*100+mark}

func namedCompare(e Entry,target Key)int{
    note(e.Mark)
    if e.Key<int16(target){return -1}
    if e.Key>int16(target){return 1}
    return 0
}
func genericNamed[S ~[]Entry](data S,target Key)(int,bool){
    var cmp = ((namedCompare))
    return slices.BinarySearchFunc(data,target,((cmp)))
}
func genericLocal[S ~[]Entry](data S,target int64)(int,bool){
    var cmp = ((func(e Entry,target int64)int{
        note(e.Mark)
        if int64(e.Key)<target{return -1}
        if int64(e.Key)>target{return 1}
        return 0
    }))
    return slices.BinarySearchFunc(data,target,((cmp)))
}

func runNamed(tag int,data Entries,target Key){
    reset()
    i,found:=slices.BinarySearchFunc(data,target,((namedCompare)))
    dc,ds:=count,trace
    reset()
    j,genericFound:=genericNamed(data,target)
    gc,gs:=count,trace
    reset()
    slices.BinarySearchFunc(data,target,namedCompare)
    println(tag,len(data),data==nil,i,found,dc,ds,j,genericFound,gc,gs,count,trace)
}
func runLocal(tag int,data []Entry,target int64){
    cmp:=((func(e Entry,target int64)int{
        note(e.Mark)
        if int64(e.Key)<target{return -1}
        if int64(e.Key)>target{return 1}
        return 0
    }))
    reset()
    i,found:=slices.BinarySearchFunc(data,target,((cmp)))
    dc,ds:=count,trace
    reset()
    j,genericFound:=genericLocal(data,target)
    gc,gs:=count,trace
    reset()
    slices.BinarySearchFunc(data,target,cmp)
    println(tag,len(data),data==nil,i,found,dc,ds,j,genericFound,gc,gs,count,trace)
}

func main(){
    named:=Entries{{-5,11},{2,12},{2,13},{2,14},{9,15}}
    runNamed(1,named,-6)
    runNamed(2,named,-5)
    runNamed(3,named,2)
    runNamed(4,named,4)
    runNamed(5,named,9)
    runNamed(6,named,10)
    var absent Entries
    runNamed(7,absent,2)
    runNamed(8,Entries{},2)
    namedBacking:=Entries{{-30,16},{-5,17},{2,18},{2,19},{9,20},{50,21}}
    namedView:=namedBacking[1:5]
    runNamed(9,namedView,2)
    runNamed(10,namedView,50)

    local:=[]Entry{{-7,31},{4,32},{4,33},{4,34},{20,35}}
    runLocal(11,local,-9)
    runLocal(12,local,-7)
    runLocal(13,local,4)
    runLocal(14,local,5)
    runLocal(15,local,20)
    runLocal(16,local,9223372036854775807)
    var empty []Entry
    runLocal(17,empty,4)
    runLocal(18,[]Entry{},4)
    localBacking:=[]Entry{{-80,36},{-7,37},{4,38},{4,39},{20,40},{80,41}}
    localView:=localBacking[1:5]
    runLocal(19,localView,4)
    runLocal(20,localView,-9223372036854775808)
}
`

func TestTypedIRHeterogeneousBinarySearchFuncEffectParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-heterogeneous-search-effect-native",typedIRSlicesHeterogeneousEffectParityProgram,20)
}
