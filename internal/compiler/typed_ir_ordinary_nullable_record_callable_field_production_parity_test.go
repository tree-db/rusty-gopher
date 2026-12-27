package compiler

import "testing"

// A distinct first fresh ordinary callable-field parity witness. Six
// guarded observations independently require the source nil guards,
// tuple/error forwarding, skipped optional effect and separated captures.
func TestTypedIROrdinaryNullableRecordCallableFieldProductionParity(t *testing.T){
    const fixture=`package main
type Rejected int
func (Rejected) Error() string{return "rejected"}
type Actions struct {
    transform func(int)(int,error)
    record func(int)
}
func perform(a *Actions,n int)(int,error){
    if a==nil{return 101,nil}
    if a.transform==nil{return 102,nil}
    value,err:=a.transform(n)
    if err!=nil{return value,err}
    if a.record!=nil{a.record(value)}
    return value,nil
}
func main(){
    leftReads,leftMarks:=0,0
    rightReads,rightMarks:=0,0
    left:=Actions{
        transform:func(n int)(int,error){
            leftReads++
            if n==0{return 41,Rejected(7)}
            return n+leftReads,nil
        },
        record:func(v int){leftMarks+=v},
    }
    right:=Actions{
        transform:func(n int)(int,error){rightReads++;return n+10+rightReads,nil},
        record:func(v int){rightMarks+=v},
    }
    v,e:=perform(&left,5)
    if v==6&&e==nil&&leftReads==1&&leftMarks==6&&rightReads==0&&rightMarks==0{
        println("left",v,leftReads,leftMarks)
    }
    v,e=perform(&right,5)
    if v==16&&e==nil&&rightReads==1&&rightMarks==16&&leftReads==1&&leftMarks==6{
        println("right",v,rightReads,rightMarks)
    }
    v,e=perform(&left,0)
    if v==41&&e!=nil&&leftReads==2&&leftMarks==6&&rightReads==1&&rightMarks==16{
        println("error forward",v,leftReads,leftMarks)
    }
    quietReads:=0
    quiet:=Actions{transform:func(n int)(int,error){quietReads++;return n+4,nil}}
    v,e=perform(&quiet,9)
    if v==13&&e==nil&&quietReads==1&&leftReads==2&&leftMarks==6&&rightReads==1&&rightMarks==16{
        println("nil record",v,quietReads)
    }
    neverMarked:=0
    noRead:=Actions{record:func(v int){neverMarked++}}
    v,e=perform(&noRead,9)
    if v==102&&e==nil&&neverMarked==0&&quietReads==1{
        println("nil transform",v,neverMarked)
    }
    v,e=perform(nil,9)
    if v==101&&e==nil&&neverMarked==0&&quietReads==1&&
        leftReads==2&&leftMarks==6&&rightReads==1&&rightMarks==16{
        println("nil owner",v,neverMarked)
    }
}
`
    typedIRNumericProductionParity(t,"example.test/nullablecallablefieldparity",fixture,6)
}
